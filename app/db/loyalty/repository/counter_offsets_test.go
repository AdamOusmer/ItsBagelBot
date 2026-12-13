// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/app/db/loyalty/ent/counterentry"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/testdb"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const counterTestSubject = "data.loyalty.counters.test"

func counterTestRepo(t *testing.T) (*Loyalty, *ent.Client) {
	t.Helper()
	raw, err := sql.Open(testdb.Driver, testdb.MemDSN(testdb.Name(t.Name())))
	require.NoError(t, err)
	raw.SetMaxOpenConns(1)
	drv := entsql.OpenDB("sqlite3", raw)
	client := ent.NewClient(ent.Driver(drv))
	require.NoError(t, MigrateSchema(context.Background(), client, "sqlite3"))
	repo := NewLoyalty(client, drv, nil, zap.NewNop())
	t.Cleanup(func() { _ = raw.Close() })
	return repo, client
}

func counterTestEvent(delta int64) data.CounterBumpedDTO {
	return data.CounterBumpedDTO{UserID: 1, Bumps: []data.CounterBumpEntry{{Name: "deaths", Delta: delta}}}
}

func counterTestValue(t *testing.T, c *ent.Client, name string) int64 {
	t.Helper()
	row, err := c.Counter.Query().Where(counter.UserID(1), counter.Name(name)).Only(t.Context())
	if ent.IsNotFound(err) {
		return 0
	}
	require.NoError(t, err)
	return row.Value
}

func counterTestOffset(t *testing.T, c *ent.Client, subject string) uint64 {
	t.Helper()
	row, err := c.CounterOffset.Get(t.Context(), subject)
	if ent.IsNotFound(err) {
		return 0
	}
	require.NoError(t, err)
	return row.LastSeq
}

func sequencedCounters(from uint64, events ...data.CounterBumpedDTO) []CounterDelivery {
	deliveries := make([]CounterDelivery, len(events))
	for i, event := range events {
		deliveries[i] = CounterDelivery{Sequence: from + uint64(i), Event: event}
	}
	return deliveries
}

func unitCounters(count int) []data.CounterBumpedDTO {
	events := make([]data.CounterBumpedDTO, count)
	for i := range events {
		events[i] = counterTestEvent(1)
	}
	return events
}

func applyCounterRanges(t *testing.T, repo *Loyalty, ranges ...[2]uint64) {
	t.Helper()
	for _, span := range ranges {
		batch := sequencedCounters(span[0], unitCounters(int(span[1]-span[0]+1))...)
		require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, batch))
	}
}

func TestApplyCountersCountsEachSequenceOnce(t *testing.T) {
	for _, tc := range []struct {
		name       string
		ranges     [][2]uint64
		wantValue  int64
		wantOffset uint64
	}{
		{"overlapping redelivery", [][2]uint64{{1, 5}, {3, 8}}, 8, 8},
		{"full redelivery", [][2]uint64{{1, 5}, {1, 5}}, 5, 5},
		{"older batch after newer", [][2]uint64{{4, 6}, {1, 5}}, 3, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, raw := counterTestRepo(t)
			applyCounterRanges(t, repo, tc.ranges...)
			assert.Equal(t, [2]int64{tc.wantValue, int64(tc.wantOffset)},
				[2]int64{counterTestValue(t, raw, "deaths"), int64(counterTestOffset(t, raw, counterTestSubject))})
		})
	}
}

func TestApplyCountersKeepsOffsetsPerSubject(t *testing.T) {
	repo, raw := counterTestRepo(t)
	for _, subject := range []string{"data.loyalty.counters.a", "data.loyalty.counters.b"} {
		require.NoError(t, repo.ApplyCounters(t.Context(), subject, sequencedCounters(7, unitCounters(2)...)))
	}
	assert.EqualValues(t, 4, counterTestValue(t, raw, "deaths"))
}

func TestApplyCountersSkipsInvalidAndMalformedButAdvancesOffset(t *testing.T) {
	repo, raw := counterTestRepo(t)
	invalid := data.CounterBumpedDTO{UserID: 1, Bumps: []data.CounterBumpEntry{{Name: "", Delta: 1}}}
	batch := sequencedCounters(1, counterTestEvent(1), invalid, counterTestEvent(1), counterTestEvent(1), counterTestEvent(1))
	batch[3].Malformed = true
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, batch))
	assert.Equal(t, [2]int64{3, 5}, [2]int64{counterTestValue(t, raw, "deaths"), int64(counterTestOffset(t, raw, counterTestSubject))})

	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, batch))
	assert.EqualValues(t, 3, counterTestValue(t, raw, "deaths"))
}

func TestApplyCountersIsolatesBatchLevelOverflow(t *testing.T) {
	repo, raw := counterTestRepo(t)
	batch := sequencedCounters(1, counterTestEvent(data.MaxCounter), counterTestEvent(1))
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, batch))
	assert.Equal(t, [2]int64{data.MaxCounter, 2}, [2]int64{counterTestValue(t, raw, "deaths"), int64(counterTestOffset(t, raw, counterTestSubject))})
}

func TestApplyCountersFailureLeavesOffsetForRedelivery(t *testing.T) {
	repo, raw := counterTestRepo(t)
	failed := false
	raw.CounterEntry.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if !failed {
				failed = true
				return nil, errors.New("transient failure")
			}
			return next.Mutate(ctx, m)
		})
	})
	event := counterTestEvent(3)
	event.Bumps = append(event.Bumps, data.CounterBumpEntry{Name: "hugs", Scope: data.CounterScopeViewer, ViewerID: 7, Delta: 2})
	batch := sequencedCounters(1, event)

	require.ErrorContains(t, repo.ApplyCounters(t.Context(), counterTestSubject, batch), "transient failure")
	assert.Equal(t, [2]int64{0, 0}, [2]int64{counterTestValue(t, raw, "deaths"), int64(counterTestOffset(t, raw, counterTestSubject))})

	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, batch))
	assert.Equal(t, [2]int64{3, 1}, [2]int64{counterTestValue(t, raw, "deaths"), int64(counterTestOffset(t, raw, counterTestSubject))})
}

func TestApplyCountersRejectsNegativeSystemAndTrialCounters(t *testing.T) {
	repo, raw := counterTestRepo(t)
	names := []string{data.CounterMessagesProcessed, data.CounterTrialDecoded, data.CounterTrialAnswered, data.CounterTrialPromoted, "trial_blocked"}
	events := make([]data.CounterBumpedDTO, len(names))
	for i, name := range names {
		events[i] = counterTestEvent(-1)
		events[i].Bumps[0].Name = name
	}
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(1, events...)))
	rows := raw.Counter.Query().CountX(t.Context())
	assert.Equal(t, [2]int{0, len(names)}, [2]int{rows, int(counterTestOffset(t, raw, counterTestSubject))})
}

func TestApplyCountersSaturatesWithoutFailingTheBatch(t *testing.T) {
	repo, raw := counterTestRepo(t)
	seed := counterTestEvent(data.MaxCounter - 1)
	seed.Bumps = append(seed.Bumps, data.CounterBumpEntry{Name: "hugs", Scope: data.CounterScopeViewer, ViewerID: 7, ViewerLogin: "viewer", ViewerName: "Viewer", Delta: data.MaxCounter - 1})
	boundary := counterTestEvent(1)
	boundary.Bumps = append(boundary.Bumps, data.CounterBumpEntry{Name: "hugs", Scope: data.CounterScopeViewer, ViewerID: 7, Delta: 1})
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(1, seed, boundary)))

	saturated := counterTestEvent(1)
	saturated.Bumps = append(saturated.Bumps,
		data.CounterBumpEntry{Name: "hugs", Scope: data.CounterScopeViewer, ViewerID: 7, ViewerLogin: "changed", ViewerName: "Changed", Delta: 1},
		data.CounterBumpEntry{Name: "hugs", Scope: data.CounterScopeViewer, ViewerID: 8, Delta: 5})
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(3, saturated)))

	entry := raw.CounterEntry.Query().Where(counterentry.Name("hugs"))
	first := entry.Clone().Where(counterentry.ViewerID(7)).OnlyX(t.Context())
	healthy := entry.Where(counterentry.ViewerID(8)).OnlyX(t.Context()).Value
	full, login := first.Value, first.ViewerLogin
	type snapshot struct {
		deaths, entry, other int64
		login                string
	}
	assert.Equal(t, snapshot{data.MaxCounter, data.MaxCounter, 5, "viewer"}, snapshot{counterTestValue(t, raw, "deaths"), full, healthy, login})
}

func TestApplyCountersKeepsExistingScopeAndSkipsMissingNegativeEntry(t *testing.T) {
	repo, raw := counterTestRepo(t)
	ref := CounterRef{UserID: 1, Name: "hugs"}
	_, err := repo.CounterCreate(t.Context(), ref, data.CounterScopeViewer)
	require.NoError(t, err)
	event := data.CounterBumpedDTO{UserID: ref.UserID, Bumps: []data.CounterBumpEntry{
		{Name: ref.Name, Delta: 3},
		{Name: ref.Name, Scope: data.CounterScopeViewer, ViewerID: 7, Command: "!Hello", Delta: 4},
		{Name: ref.Name, Scope: data.CounterScopeViewer, ViewerID: 8, Delta: -5},
	}}
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(1, event)))
	def, value, found, err := repo.CounterGet(t.Context(), ref, SetTarget{ViewerID: 7, Command: "!Hello"})
	require.NoError(t, err)
	require.True(t, found)
	entries := raw.CounterEntry.Query().Where(counterentry.UserID(1), counterentry.Name("hugs")).CountX(t.Context())
	type snapshot struct {
		scope         string
		pooled, entry int64
		buckets       int
	}
	assert.Equal(t, snapshot{data.CounterScopeViewer, 3, 4, 1}, snapshot{def.Scope, def.Value, value, entries})
}

func TestApplyCountersFloorsIdentityAndDeletionFence(t *testing.T) {
	repo, raw := counterTestRepo(t)
	event := counterTestEvent(2)
	event.Bumps = append(event.Bumps, data.CounterBumpEntry{Name: "hugs", Scope: data.CounterScopeViewerCommand, ViewerID: 7, Command: "!Hello", ViewerLogin: "viewer", ViewerName: "Viewer", Delta: 3})
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(1, event)))
	for i := range event.Bumps {
		event.Bumps[i].Delta = -5
	}
	event.Bumps[1].ViewerName, event.Bumps[1].ViewerLogin = "Newest", ""
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(2, event)))

	entry := raw.CounterEntry.Query().Where(counterentry.Name("hugs")).OnlyX(t.Context())
	value, login, name, command := entry.Value, entry.ViewerLogin, entry.ViewerName, entry.Command
	assert.Equal(t, []any{int64(0), int64(0), "viewer", "Newest", "hello"}, []any{counterTestValue(t, raw, "deaths"), value, login, name, command})

	require.NoError(t, repo.DeleteAccount(t.Context(), 1, 0))
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(3, counterTestEvent(4))))
	assert.Equal(t, [2]int64{0, 3}, [2]int64{counterTestValue(t, raw, "deaths"), int64(counterTestOffset(t, raw, counterTestSubject))})
}

func TestApplyCountersDiscardedBatchCannotPayRecreatedAccount(t *testing.T) {
	repo, raw := counterTestRepo(t)
	require.NoError(t, repo.RestoreUser(t.Context(), 1, 100))
	require.NoError(t, repo.DeleteAccount(t.Context(), 1, 100))
	retired := sequencedCounters(1, counterTestEvent(4))
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, retired))
	require.NoError(t, repo.RestoreUser(t.Context(), 1, 101))
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, retired))
	before := counterTestValue(t, raw, "deaths")
	assert.Zero(t, before)
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(2, counterTestEvent(4))))
	assert.EqualValues(t, 4, counterTestValue(t, raw, "deaths"))
}

func TestApplyCountersUnicodeAndInvalidDisplayFollowUpstream(t *testing.T) {
	repo, raw := counterTestRepo(t)
	name := strings.Repeat("🥯", maxCounterName)
	command := strings.Repeat("€", maxCounterName+1)
	display := strings.Repeat("é", maxCounterName)
	event := data.CounterBumpedDTO{UserID: 1, Bumps: []data.CounterBumpEntry{{Name: name, Scope: data.CounterScopeViewerCommand, Command: command, ViewerID: 7, ViewerLogin: "viewer", ViewerName: display, Delta: 2}}}
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(1, event)))
	event.Bumps[0].ViewerLogin = strings.Repeat("x", maxCounterName+1)
	event.Bumps[0].ViewerName = "invalid\xff"
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(2, event)))
	row := raw.CounterEntry.Query().Where(counterentry.Name(name)).OnlyX(t.Context())
	gotCommand, login, gotDisplay, value := row.Command, row.ViewerLogin, row.ViewerName, row.Value
	assert.Equal(t, []any{strings.Repeat("€", maxCounterName), "viewer", display, int64(4)}, []any{gotCommand, login, gotDisplay, value})

	normalized := data.CounterBumpedDTO{UserID: 1, Bumps: []data.CounterBumpEntry{{Name: "!!Hug", Scope: data.CounterScopeCommand, Command: "!!Hello", Delta: 1}}}
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(3, normalized)))
	row = raw.CounterEntry.Query().Where(counterentry.Name("!hug")).OnlyX(t.Context())
	gotCommand, value = row.Command, row.Value
	assert.Equal(t, []any{"!hello", int64(1)}, []any{gotCommand, value})
}

func TestApplyCountersCoalescesPromotedAndUnpromotedTrials(t *testing.T) {
	for _, promoted := range []bool{false, true} {
		t.Run(fmt.Sprint(promoted), func(t *testing.T) {
			repo, raw := counterTestRepo(t)
			if promoted {
				err := raw.Counter.Create().SetUserID(1).SetName(data.CounterTrialPromoted).SetValue(1).Exec(t.Context())
				require.NoError(t, err)
			}
			events := []data.CounterBumpedDTO{
				{UserID: 1, Bumps: []data.CounterBumpEntry{{Name: data.CounterTrialDecoded, Delta: 5}, {Name: data.CounterTrialAnswered, Delta: 2}}},
				{UserID: 1, Bumps: []data.CounterBumpEntry{{Name: data.CounterTrialDecoded, Delta: 2}, {Name: data.CounterTrialAnswered, Delta: 1}}},
			}
			require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(1, events...)))
			decoded, answered := int64(0), int64(0)
			if promoted {
				decoded, answered = 7, 3
			}
			got := map[string]int64{}
			for _, name := range []string{data.CounterTrialDecoded, data.CounterTrialAnswered, data.CounterMessagesProcessed, data.CounterEventsProcessed, data.CounterCommandsAnswered} {
				got[name] = counterTestValue(t, raw, name)
			}
			assert.Equal(t, map[string]int64{
				data.CounterTrialDecoded:      7,
				data.CounterTrialAnswered:     3,
				data.CounterMessagesProcessed: decoded,
				data.CounterEventsProcessed:   decoded,
				data.CounterCommandsAnswered:  answered,
			}, got)
		})
	}
}

func TestApplyCountersRerunsTransactionAfterPromotionRace(t *testing.T) {
	repo, raw := counterTestRepo(t)
	require.NoError(t, raw.Counter.Create().SetUserID(42).SetName(data.CounterTrialDecoded).SetValue(100).Exec(t.Context()))
	injectPromotion(t, raw, 42)
	events := []data.CounterBumpedDTO{
		{UserID: 42, Bumps: []data.CounterBumpEntry{{Name: data.CounterTrialDecoded, Delta: 3}}},
		{UserID: 42, Bumps: []data.CounterBumpEntry{{Name: data.CounterTrialDecoded, Delta: 2}}},
	}
	require.NoError(t, repo.ApplyCounters(t.Context(), counterTestSubject, sequencedCounters(1, events...)))

	got := map[string]int64{}
	for _, row := range raw.Counter.Query().Where(counter.UserID(42)).AllX(t.Context()) {
		got[row.Name] = row.Value
	}
	assert.Equal(t, map[string]int64{
		data.CounterTrialDecoded: 105,
	}, got)
}

func trialBatch(bumps ...data.CounterBumpEntry) data.CounterBumpedDTO {
	return data.CounterBumpedDTO{UserID: 42, Bumps: bumps}
}

func injectPromotion(t *testing.T, c *ent.Client, user uint64) {
	t.Helper()
	injected := false
	c.Counter.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if !injected {
				injected = true
				client := m.(*ent.CounterMutation).Client()
				if err := client.Counter.Create().SetUserID(user).SetName(data.CounterTrialPromoted).SetValue(1).Exec(ctx); err != nil {
					return nil, err
				}
			}
			return next.Mutate(ctx, m)
		})
	})
	t.Cleanup(func() { require.True(t, injected) })
}
