// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
package engine

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/automation"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/projection"
	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCountdownFixture(t *testing.T, modules map[string]projection.ModuleView, autos ...automation.Automation) *rpcFixture {
	fx := newRPCFixture(t, modules, autos...)
	fx.p.proj = fakeReader{user: projection.User{IsActive: true}, modules: modules}
	return fx
}

type fakeCountdown struct {
	result      CountdownResult
	channel     uint64
	name        string
	operations  []string
	seconds     int64
	calls       int
	acks        int
	progress    map[string]string
	progressErr error
	writeErr    error
}

func (s *fakeCountdown) StartCountdown(_ context.Context, mutation CountdownMutation) (CountdownResult, error) {
	s.channel, s.name, s.seconds = mutation.Ref.BroadcasterID, mutation.Ref.Name, mutation.Seconds
	s.operations = append(s.operations, mutation.OperationID)
	s.calls++
	return s.result, s.writeErr
}
func (s *fakeCountdown) AddCountdown(ctx context.Context, mutation CountdownMutation) (CountdownResult, error) {
	return s.StartCountdown(ctx, mutation)
}
func (s *fakeCountdown) StopCountdown(ctx context.Context, mutation CountdownMutation) (CountdownResult, error) {
	return s.StartCountdown(ctx, mutation)
}
func (s *fakeCountdown) PeekCountdown(context.Context, CountdownRef) (CountdownResult, error) {
	return s.result, nil
}
func (s *fakeCountdown) ClaimCountdown(context.Context) (CountdownDue, bool, error) {
	return CountdownDue{}, false, nil
}
func (s *fakeCountdown) AckCountdown(context.Context, CountdownDue) error {
	s.acks++
	return nil
}
func (s *fakeCountdown) ProgressCountdown(_ context.Context, _ CountdownDue, checkpoint CountdownCheckpoint) error {
	if s.progressErr != nil {
		return s.progressErr
	}
	if s.progress == nil {
		s.progress = map[string]string{}
	}
	s.progress[checkpoint.Key] = checkpoint.Status
	return nil
}

func TestCountdownActionsUseStableOperationAndRate(t *testing.T) {
	fx := newAutoFixture()
	store := &fakeCountdown{result: CountdownResult{Found: true, ExpiresAtMS: time.Now().Add(time.Minute).UnixMilli()}}
	fx.p.automations.Countdowns = store
	auto := manual("a", act("countdown_add", obj{"name": "Subathon", "seconds": 30, "per": 5}))
	rec := fx.runWithEvent(t, eventRun{runID: "one", identity: "event", auto: auto, event: map[string]string{"amount": "12"}})
	assert.Equal(t, []string{"0:countdown_add:ok:60s"}, statuses(rec))
	assert.Equal(t, []any{uint64(1), "subathon", int64(60)}, []any{store.channel, store.name, store.seconds})
	fx.runWithEvent(t, eventRun{runID: "two", identity: "event", auto: auto, event: map[string]string{"amount": "12"}})
	checkSentTwiceWithOneID(t, store.operations)
}

func checkSentTwiceWithOneID(t *testing.T, ids []string) {
	t.Helper()
	require.Len(t, ids, 2)
	assert.NotEmpty(t, ids[0])
	assert.Equal(t, ids[0], ids[1])
}

func TestCountdownAddBelowRateAndStopped(t *testing.T) {
	fx := newAutoFixture()
	store := &fakeCountdown{}
	fx.p.automations.Countdowns = store
	auto := manual("a", act("countdown_add", obj{"name": "subathon", "seconds": 30, "per": 5}))
	rec := fx.runWithEvent(t, eventRun{runID: "one", identity: "one", auto: auto, event: map[string]string{"amount": "4"}})
	require.Len(t, rec.Actions, 1)
	assert.Equal(t, "below_rate", rec.Actions[0].Detail)
	assert.Zero(t, store.calls)
	rec = fx.runWithEvent(t, eventRun{runID: "two", identity: "two", auto: auto, event: map[string]string{"amount": "5"}})
	require.Len(t, rec.Actions, 1)
	assert.Equal(t, "not_running", rec.Actions[0].Detail)
}

func TestCountdownCompletionMatchesNameAndModule(t *testing.T) {
	ctx := context.Background()
	fx := newCountdownFixture(t, automationOn(), chatAutomation("a", "finish", "countdown", `{"name":"Subathon"}`), chatAutomation("b", "other", "countdown", `{"name":"other"}`))
	fx.p.automations.Countdowns = &fakeCountdown{}
	require.NoError(t, fx.p.fireCountdown(ctx, CountdownDue{BroadcasterID: fx.bid, Name: "subathon", Generation: "g1"}))
	require.Equal(t, 1, fx.chatCount())
	assert.Contains(t, string(fx.pub.snapshot()[0].msg.Payload), "hello from finish")
	off := newCountdownFixture(t, nil, chatAutomation("a", "finish", "countdown", `{"name":"subathon"}`))
	require.NoError(t, off.p.fireCountdown(ctx, CountdownDue{BroadcasterID: off.bid, Name: "subathon", Generation: "g1"}))
	assert.Zero(t, off.chatCount())
}

func TestCountdownDeliveryAcknowledgesActionRefusals(t *testing.T) {
	for _, tc := range []struct {
		action string
		params obj
		detail string
	}{
		{"points_add", obj{"amount": 5}, "no_viewer"},
		{"points_spend", obj{"amount": 5}, "no_viewer"},
		{"countdown_stop", obj{"name": "subathon"}, "not_running"},
		{"http_get", obj{"url": "https://example.com/"}, "timeout"},
		{"run", obj{"automation_id": "gone"}, "not_found"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			fx, store := countdownDeliveryFixture(onSubathonEnd("finish", act(tc.action, tc.params)))

			err := fx.p.deliverCountdown(t.Context(), CountdownDue{BroadcasterID: 1, Name: "subathon", Generation: "g1"})
			require.NoError(t, err)
			records := fx.runs.records()
			require.Len(t, records, 1)
			assert.Equal(t, []string{"0:" + tc.action + ":failed:" + tc.detail}, statuses(records[0]))
			assert.Equal(t, [2]int{1, 0}, [2]int{store.acks, fx.loyalty.adjustCount()})
		})
	}
}

func onSubathonEnd(name string, action automation.Action) automation.Automation {
	a := testAutomation(name, "countdown", obj{"name": "subathon"})
	a.Definition.Actions = []automation.Action{action}
	return a
}

func countdownDeliveryFixture(autos ...automation.Automation) (*autoFixture, *fakeCountdown) {
	fx := newAutoFixture(autos...)
	fx.p.proj = fakeReader{user: projection.User{IsActive: true}, modules: automationOn()}
	fx.gossip.status = gossiprpc.FetchTimeout
	store := &fakeCountdown{}
	fx.p.automations.Countdowns = store
	return fx, store
}

func TestCountdownDeliveryRunsTheNextRecipeAfterOneFails(t *testing.T) {
	fx, store := countdownDeliveryFixture(
		onSubathonEnd("first", act("http_get", obj{"url": "https://example.com/"})),
		onSubathonEnd("second", act("chat", obj{"text": "done"})),
	)

	require.NoError(t, fx.p.deliverCountdown(t.Context(), CountdownDue{BroadcasterID: 1, Name: "subathon", Generation: "g1"}))
	assert.Equal(t, [3]int{2, 1, 1}, [3]int{len(fx.runs.records()), len(fx.messages(t)), store.acks})
}

func TestCountdownRetryPicksTheSameBranch(t *testing.T) {
	start := func(name string) obj {
		return obj{"weight": 1, "actions": []automation.Action{act("countdown_start", obj{"name": name, "seconds": 10})}}
	}
	fx, store := countdownDeliveryFixture(onSubathonEnd("finish", act("random_pick", obj{"branches": []obj{start("first"), start("second")}})))
	due := CountdownDue{BroadcasterID: 1, Name: "subathon", Generation: "g1"}
	store.writeErr, fx.p.automations.intN = assert.AnError, lowestRoll
	require.Error(t, fx.p.deliverCountdown(t.Context(), due))
	store.writeErr, fx.p.automations.intN = nil, highestRoll
	require.NoError(t, fx.p.deliverCountdown(t.Context(), due))
	checkSentTwiceWithOneID(t, store.operations)
}

func TestCountdownAndCooldownTemplateStateAreIndependent(t *testing.T) {
	scope := autocore.AutomationScope{Locale: "en", CountdownEndMS: time.Now().Add(time.Hour).UnixMilli()}
	countdown := tmpl.Token{Kind: tmpl.KindVar, Name: "countdown", Payload: "left"}
	cooldown := tmpl.Token{Kind: tmpl.KindVar, Name: "cooldown", Payload: "left"}
	assert.True(t, scope.Owns(countdown))
	a, _ := scope.Get(countdown)
	b, _ := scope.Get(cooldown)
	assert.NotEmpty(t, a)
	assert.Empty(t, b)
	date := tmpl.Token{Kind: tmpl.KindVar, Name: "countdown", Payload: "2026-12-01"}
	assert.False(t, scope.Owns(date))
}

func TestCountdownCompletionRetriesWhenParallelContinuationCannotPersist(t *testing.T) {
	path := func(actions ...automation.Action) obj { return obj{"weight": 1, "actions": actions} }
	fork := act("parallel", obj{"branches": []obj{path(act("delay", obj{"ms": 200}), act("chat", obj{"text": "late"})), path(act("chat", obj{"text": "now"}))}})
	auto := manual("a", fork)
	auto.Definition.Trigger = automation.Trigger{Type: "countdown", Params: codec.RawMessage(`{"name":"subathon"}`)}
	fx := newCountdownFixture(t, automationOn(), auto)
	fx.p.automations.Countdowns = &fakeCountdown{}
	err := fx.p.fireCountdown(context.Background(), CountdownDue{BroadcasterID: fx.bid, Name: "subathon", Generation: "g1"})
	require.ErrorContains(t, err, "not persisted")
}

func TestCountdownRetryKeepsPassedCooldown(t *testing.T) {
	auto := chatAutomation("a", "finish", "countdown", `{"name":"subathon"}`)
	auto.Definition.Conditions = []automation.Condition{{Type: "cooldown", Params: codec.RawMessage(`{"global_s":60}`)}}
	fx := newCountdownFixture(t, automationOn(), auto)
	store := &fakeCountdown{}
	fx.p.automations.Countdowns = store
	cooldown := &recordingCooldown{}
	fx.p.cooldown = cooldown
	fx.pub.failErr = assert.AnError
	due := CountdownDue{BroadcasterID: fx.bid, Name: "subathon", Generation: "g1"}
	require.Error(t, fx.p.fireCountdown(context.Background(), due))
	require.Equal(t, "conditions_passed", store.progress[countdownProgressKey("a", 0)])
	require.Len(t, cooldown.keys, 1)
	cooldown.deny = true
	fx.pub.failErr = nil
	due.Progress = store.progress
	require.NoError(t, fx.p.fireCountdown(context.Background(), due))
	assert.Len(t, cooldown.keys, 1)
	assert.Equal(t, 1, fx.chatCount())
}

func TestCountdownRetrySkipsCompletedRecipe(t *testing.T) {
	first := chatAutomation("a", "first", "countdown", `{"name":"subathon"}`)
	second := manual("b", act("countdown_start", obj{"name": "other", "seconds": 10}))
	second.Name = "z-second"
	second.Definition.Trigger = automation.Trigger{Type: "countdown", Params: codec.RawMessage(`{"name":"subathon"}`)}
	fx := newCountdownFixture(t, automationOn(), first, second)
	store := &fakeCountdown{writeErr: assert.AnError}
	fx.p.automations.Countdowns = store
	due := CountdownDue{BroadcasterID: fx.bid, Name: "subathon", Generation: "g1"}
	require.Error(t, fx.p.fireCountdown(context.Background(), due))
	assert.Equal(t, "completed", store.progress[countdownProgressKey("a", 0)])
	assert.Equal(t, 1, fx.chatCount())
	store.writeErr = nil
	due.Progress = store.progress
	require.NoError(t, fx.p.fireCountdown(context.Background(), due))
	assert.Equal(t, 1, fx.chatCount())
	assert.Equal(t, 2, store.calls)
}

func TestCountdownCheckpointFailureStopsBeforeActions(t *testing.T) {
	auto := chatAutomation("a", "finish", "countdown", `{"name":"subathon"}`)
	fx := newCountdownFixture(t, automationOn(), auto)
	fx.p.automations.Countdowns = &fakeCountdown{progressErr: assert.AnError}
	require.Error(t, fx.p.fireCountdown(context.Background(), CountdownDue{BroadcasterID: fx.bid, Name: "subathon", Generation: "g1"}))
	assert.Zero(t, fx.chatCount())
}

func TestCountdownCompletionRequiresActiveUnbannedChannel(t *testing.T) {
	cases := []struct {
		name string
		user projection.User
		want int
	}{
		{"inactive", projection.User{}, 0},
		{"banned premium", projection.User{IsActive: true, Banned: true, Status: "paid"}, 0},
		{"active", projection.User{IsActive: true}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newCountdownFixture(t, automationOn(), chatAutomation("a", "finish", "countdown", `{"name":"subathon"}`))
			fx.p.proj = fakeReader{user: tc.user, modules: automationOn()}
			fx.p.automations.Countdowns = &fakeCountdown{}
			require.NoError(t, fx.p.fireCountdown(context.Background(), CountdownDue{BroadcasterID: fx.bid, Name: "subathon", Generation: "g1"}))
			assert.Equal(t, tc.want, fx.chatCount())
		})
	}
}
