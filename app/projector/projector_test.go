// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/app/projector/hydration"
	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/internal/watchtime"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

func TestCommandChangedProjectsValidCommandsAndDropsInvalid(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	p := NewProjector(Deps{Store: store, Log: zap.NewNop()})

	for i, tc := range []struct {
		name         string
		cooldown     uint
		userCooldown uint
		projected    bool
	}{
		{name: "projects a command with both cooldowns at the limit", cooldown: 5, userCooldown: 86400, projected: true},
		{name: "drops a user cooldown over one day", cooldown: 5, userCooldown: 86401},
		{name: "drops a cooldown over one day", cooldown: 86401, userCooldown: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			userID := uint64(1000 + i)

			err := p.HandleCommandChanged(message(t, "m", data.CommandChangedDTO{
				UserID: userID, Name: "lurk", Response: "hi", Perm: "everyone", IsActive: true,
				Cooldown: tc.cooldown, UserCooldown: tc.userCooldown,
			}))

			require.NoError(t, err, "an invalid event is dropped, never redelivered")
			view, found, _, err := store.GetCommand(t.Context(), userID, "lurk")
			require.NoError(t, err)
			assert.Equal(t, tc.projected, found)
			if tc.projected {
				assert.Equal(t, [2]uint{tc.cooldown, tc.userCooldown}, [2]uint{view.Cooldown, view.UserCooldown})
			}
		})
	}
}

func TestStreamEventsBaselineCountersOnlyOnTheGoLiveEdge(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	nc := testnats.Connect(t)
	hydrator := hydration.New(store, nc, projection.Subjects{
		Users: "test.projection.users", Modules: "test.projection.modules", Commands: "test.projection.commands",
	}, time.Hour, time.Hour, 1, zap.NewNop())
	counters := map[string]int64{
		data.CounterMessagesProcessed: 900, data.CounterEventsProcessed: 1500,
		data.CounterCommandsAnswered: 30, data.CounterRewardsRedeemed: 4,
	}

	for i, tc := range []struct {
		name       string
		wasLive    bool
		live       bool
		mode       loyaltyMode
		noLoyalty  bool
		seeded     map[projection.CounterName]int64
		want       *projection.StreamCounters
		wantReads  int32
		wantSeeded bool
	}{
		{
			name: "a cold key going live snapshots the loyalty totals", live: true, mode: loyaltyServes,
			want: &projection.StreamCounters{Messages: 900, Answered: 30, Redemptions: 4}, wantReads: 4,
		},
		{
			name: "live totals already seeded are used without reading loyalty", live: true, mode: loyaltyServes,
			seeded:    map[projection.CounterName]int64{data.CounterMessagesProcessed: 11, data.CounterCommandsAnswered: 2, data.CounterRewardsRedeemed: 1},
			want:      &projection.StreamCounters{Messages: 11, Answered: 2, Redemptions: 1},
			wantReads: 0,
		},
		{name: "an already live re-delivery writes no baseline", wasLive: true, live: true, mode: loyaltyServes},
		{name: "going offline writes no baseline", wasLive: true, mode: loyaltyServes},
		{name: "an already offline re-delivery writes no baseline", mode: loyaltyServes},
		{name: "a refusing loyalty service skips the baseline", live: true, mode: loyaltyRefuses, wantReads: 1},
		{name: "an unreachable loyalty service skips the baseline", live: true, mode: loyaltyAbsent},
		{name: "a missing loyalty client skips the baseline", live: true, noLoyalty: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			broadcasterID := uint64(5000 + i)
			live := newFakeLiveStore()
			if tc.seeded != nil {
				live.totals[broadcasterID] = tc.seeded
			}
			deps := Deps{Store: store, Hydrator: hydrator, Live: live, Log: zap.NewNop()}
			service := &loyaltyService{}
			if !tc.noLoyalty {
				var loyalty *loyaltyCounters
				service, loyalty = newLoyalty(t, tc.mode, counters, nil)
				deps.Loyalty = loyalty
			}
			_, err := store.SetStreamLive(ctx, broadcasterID, projection.StreamLive{Live: tc.wasLive, Version: 1})
			require.NoError(t, err)
			if tc.wasLive {
				require.NoError(t, store.DiscardStreamBaseline(ctx, broadcasterID, 1))
			}
			eventType := map[bool]string{true: "stream.online", false: "stream.offline"}[tc.live]

			err = NewProjector(deps).HandleStreamEvent(message(t, "evt", map[string]any{
				"subscription": map[string]string{"type": eventType},
				"event":        map[string]string{"broadcaster_user_id": strconv.FormatUint(broadcasterID, 10)},
			}))

			require.NoError(t, err)
			state, err := store.GetStreamLive(ctx, broadcasterID)
			require.NoError(t, err)
			assert.Equal(t, tc.live, state.Live)
			baseline, found, err := store.GetStreamCounterBaseline(ctx, strconv.FormatUint(broadcasterID, 10))
			require.NoError(t, err)
			var got *projection.StreamCounters
			if found {
				got = &baseline
			}
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.wantReads, service.reads.Load())
		})
	}
}

func TestWatchIgnoredDeletionPreservesLiveCounters(t *testing.T) {
	addr := os.Getenv("VALKEY_TEST_ADDR")
	if addr == "" {
		t.Skip("VALKEY_TEST_ADDR requires isolated real Valkey")
	}
	client, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{addr}, DisableCache: true})
	require.NoError(t, err)
	defer client.Close()
	ctx := t.Context()
	id := uint64(time.Now().UnixNano()%100000000 + 8600000000)
	sid := strconv.FormatUint(id, 10)
	t.Cleanup(func() {
		client.Do(context.Background(), client.B().Del().Key("settings:"+sid, watchtime.AdmissionKey(id)).Build())
	})
	store := projection.NewStore(client)
	require.NoError(t, store.SetUser(ctx, id, projection.UserProjection{AccountCreatedAt: 101, StateRevision: 1, IsActive: true, Status: "paid"}))
	live := newFakeLiveStore()
	projector := NewProjector(Deps{Store: store, Live: live, Log: zap.NewNop()})
	for _, epoch := range []int64{0, 100} {
		require.NoError(t, projector.HandleUserDeleted(message(t, "deleted", data.UserDeletedDTO{UserID: id, AccountCreatedAt: epoch})))
		require.Zero(t, live.deleted, "ignored deletion must not touch the recreated account's live totals")
		_, active, _, _, _, err := store.GetUser(ctx, id)
		require.NoError(t, err)
		require.True(t, active)
	}
}

func TestStreamBaselineSurvivesLifecycleFailureAndSameVersionRedelivery(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	nc := testnats.Connect(t)
	ctx := t.Context()
	id := uint64(time.Now().UnixNano())
	hydrator := hydration.New(store, nc, projection.Subjects{Users: "test.baseline.owner", Modules: "test.baseline.modules", Commands: "test.baseline.commands"}, time.Hour, time.Hour, 1, zap.NewNop())
	live := newFakeLiveStore()
	live.totals[id] = map[projection.CounterName]int64{data.CounterMessagesProcessed: 77, data.CounterCommandsAnswered: 8, data.CounterRewardsRedeemed: 2}
	runtime := channelruntime.NewClient(store, nc, "test.baseline.unavailable")
	p := NewProjector(Deps{Runtime: runtime, Store: store, Hydrator: hydrator, Live: live, Log: zap.NewNop()})
	at := time.Now().UTC().Truncate(time.Millisecond)
	event := message(t, "online", map[string]any{"type": "stream.online", "event": map[string]string{"broadcaster_user_id": strconv.FormatUint(id, 10)}, "received_at": at.Format(time.RFC3339Nano)})
	require.Error(t, p.HandleStreamEvent(event))
	facts, err := store.GetStreamLive(ctx, id)
	require.NoError(t, err)
	require.True(t, facts.Live)
	pending, err := store.StreamBaselinePending(ctx, id, at.UnixMilli())
	require.NoError(t, err)
	require.True(t, pending)
	state := lifecycle.State{Version: 1, DesiredEnabled: true, RuntimeState: lifecycle.Active, AdmissionGeneration: 1, ChatRestriction: lifecycle.RestrictionNone, GrantHealth: lifecycle.GrantHealthy, LastEngagedAt: time.Now()}
	require.NoError(t, store.SetUser(ctx, id, projection.UserProjection{AccountCreatedAt: 101, StateRevision: 1, Status: "free", IsActive: true, Lifecycle: &state}))
	require.NoError(t, p.HandleStreamEvent(event))
	baseline, found, err := store.GetStreamCounterBaseline(ctx, strconv.FormatUint(id, 10))
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, int64(77), baseline.Messages)
	live.totals[id][data.CounterMessagesProcessed] = 99
	require.NoError(t, p.HandleStreamEvent(event))
	baseline, _, err = store.GetStreamCounterBaseline(ctx, strconv.FormatUint(id, 10))
	require.NoError(t, err)
	require.Equal(t, int64(77), baseline.Messages, "same-version replay must not reset the baseline")
	// An offline accepted after a pending online cancels that baseline work.
	later := at.Add(time.Second)
	_, err = store.SetStreamLive(ctx, id, projection.StreamLive{Live: false, Version: later.UnixMilli()})
	require.NoError(t, err)
	require.NoError(t, p.HandleStreamEvent(event))
	facts, err = store.GetStreamLive(ctx, id)
	require.NoError(t, err)
	require.False(t, facts.Live)
	require.Equal(t, later.UnixMilli(), facts.Version)
}

func TestActiveUserWarmsMissingProjectionsBeforeFirstMessage(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	nc := testnats.Connect(t)
	topics := projection.Subjects{Modules: "test.cold.modules", Commands: "test.cold.commands", Users: "test.cold.users"}
	for _, subject := range []string{topics.Modules, topics.Commands} {
		_, err := nc.Subscribe(subject, func(m *nats.Msg) { _ = m.Respond([]byte(`{"user_id":"42"}`)) })
		require.NoError(t, err)
	}
	require.NoError(t, nc.Flush())
	h := hydration.New(store, nc, topics, time.Hour, time.Hour, 1, zap.NewNop())
	p := NewProjector(Deps{Store: store, Hydrator: h, Log: zap.NewNop()})
	active := lifecycle.State{Version: 1, DesiredEnabled: true, RuntimeState: lifecycle.Active, GrantHealth: lifecycle.GrantHealthy, ChatRestriction: lifecycle.RestrictionNone}
	user := data.UserChangedDTO{UserID: 42, IsActive: true, Status: "free", StateRevision: 1, AccountCreatedAt: 100, Lifecycle: &active}
	require.NoError(t, p.HandleUserChanged(message(t, "activated", user)))
	require.Eventually(t, func() bool {
		state, err := store.GetHydrationState(t.Context(), 42)
		return err == nil && state.Complete()
	}, 3*time.Second, 5*time.Millisecond)
	result, err := store.WriteUserProjection(t.Context(), 42, projection.UserFromChanged(user), projection.DefaultTTL)
	require.NoError(t, err)
	require.Equal(t, projection.UserWriteResult{Applied: true}, result)
}
