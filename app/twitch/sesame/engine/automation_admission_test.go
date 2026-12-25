// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/lifecycle"
	livekey "ItsBagelBot/internal/domain/live"
	"ItsBagelBot/internal/domain/rpc"
	automationsrpc "ItsBagelBot/internal/domain/rpc/automations"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/watchtime"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type lifecycleChannel struct {
	id       uint64
	revision int64
	store    *projection.Store
	runtime  *channelruntime.Client
}

func engagedState(runtime string, generation int64) lifecycle.State {
	state := lifecycleTestState(runtime, generation)
	state.LastEngagedAt = time.Now()
	return state
}

func newLifecycleChannel(t *testing.T, id uint64, state lifecycle.State) *lifecycleChannel {
	t.Helper()
	client := newHotPathTestClient(t)
	t.Cleanup(func() {
		client.Do(context.Background(), client.B().Del().Key(livekey.SettingsKey(id), watchtime.AdmissionKey(id)).Build())
	})
	store := projection.NewStore(client)
	return &lifecycleChannel{id: id, revision: 1, store: store, runtime: bindLifecycleRuntime(t, store, id, state)}
}

func (c *lifecycleChannel) move(t *testing.T, states ...lifecycle.State) {
	t.Helper()
	for _, state := range states {
		c.revision++
		require.NoError(t, c.store.SetLifecycle(context.Background(), c.id, projection.LifecycleProjection{State: state, AccountCreatedAt: 101, StateRevision: c.revision}))
	}
}

func (c *lifecycleChannel) fire(t *testing.T, p *Pipeline, a automation.Automation) {
	t.Helper()
	bid := strconv.FormatUint(c.id, 10)
	if a.Definition.Trigger.Type == automation.TriggerReward {
		env := eventEnv(eventsub.RewardRedemption, recipeRedemption)
		env.BroadcasterUserID = bid
		process(t, p, env)
		return
	}
	reply := p.RunNamed(context.Background(), automationsrpc.RunRequest{BroadcasterID: bid, Name: a.Name, RequestID: "req-lifecycle"})
	require.True(t, reply.Accepted, reply.Refusal)
}

func stampedOutputs(t *testing.T, pub *fakePublisher) []string {
	t.Helper()
	var out []string
	for _, c := range pub.snapshot() {
		for _, m := range flattenMessage(t, c.msg) {
			what := m.Status
			if what == "" {
				what = chatMessageText(t, m)
			}
			out = append(out, fmt.Sprintf("%s@%d/%d", what, c.msg.AccountCreatedAt, c.msg.AdmissionGeneration))
		}
	}
	return out
}

func TestDetachedRunsFollowTheChannelLifecycle(t *testing.T) {
	reward := withActions(queuedReward("m"), []automation.Action{chat("hi")})
	wait := manual("wait", chat("before"), delayMS(300), chat("after"))
	named := manual("named", chat("now"))
	active := engagedState(lifecycle.Active, 2)
	stopped := engagedState(lifecycle.Disabled, 3)
	recovered := engagedState(lifecycle.Active, 4)
	for _, tc := range []struct {
		name    string
		recipe  automation.Automation
		start   lifecycle.State
		moves   []lifecycle.State
		full    bool
		want    []string
		outcome string
	}{
		{"queued run is sent", reward, active, nil, false, []string{"FULFILLED@101/2", "hi@101/2"}, "m:ok"},
		{"queued refund is sent", reward, active, nil, true, []string{"CANCELED@101/2"}, "m:limited:queue_full"},
		{"step after a wait is sent", wait, active, nil, false, []string{"before@101/2", "after@101/2"}, "wait:ok"},
		{"run by name is sent", named, active, nil, false, []string{"now@101/2"}, "named:ok"},
		{"wait goes on when the channel wakes", wait, engagedState(lifecycle.Dormant, 2), []lifecycle.State{engagedState(lifecycle.Active, 3)}, false, []string{"before@101/2", "after@101/3"}, "wait:ok"},
		{"run by name on a stopped channel sends nothing", named, stopped, nil, false, nil, "named:ok"},
		{"queued run on a stopped channel sends nothing", reward, active, []lifecycle.State{stopped}, false, nil, "m:failed:canceled"},
		{"wait on a stopped channel sends nothing more", wait, active, []lifecycle.State{stopped}, false, []string{"before@101/2"}, "wait:failed:canceled"},
		{"queued run from before a stop is refunded", reward, active, []lifecycle.State{stopped, recovered}, false, []string{"CANCELED@101/4"}, "m:failed:canceled"},
		{"wait from before a stop does not go on", wait, active, []lifecycle.State{stopped, recovered}, false, []string{"before@101/2"}, "wait:failed:canceled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pub := &fakePublisher{}
			p, runs := autoRig{automations: []automation.Automation{tc.recipe}, pub: pub}.pipeline()
			channel := newLifecycleChannel(t, uniqueBroadcaster(), tc.start)
			t.Cleanup(p.Close)
			p.runtime = channel.runtime
			permit := make(chan struct{})
			p.automations.Queue = rewardTestQueue{permit: permit, full: tc.full}
			p.queueTiming = queueTestTiming

			channel.fire(t, p, tc.recipe)
			channel.move(t, tc.moves...)
			close(permit)

			require.Eventually(t, func() bool { return slices.Contains(runs.summary(), tc.outcome) }, queueSettle, time.Millisecond, "want %s", tc.outcome)
			assert.Equal(t, tc.want, stampedOutputs(t, pub))
		})
	}
}

func TestNamedRunIsRefusedWhileTheChannelStateIsUnknown(t *testing.T) {
	pub := &fakePublisher{}
	p, _ := autoRig{automations: []automation.Automation{manual("named", chat("now"))}, pub: pub}.pipeline()
	p.runtime = channelruntime.NewClient(projection.NewStore(newHotPathTestClient(t)), nil, "")
	t.Cleanup(p.Close)

	reply := p.RunNamed(context.Background(), automationsrpc.RunRequest{BroadcasterID: strconv.FormatUint(uniqueBroadcaster(), 10), Name: "named", RequestID: "req-unknown"})

	assert.False(t, reply.Accepted)
	assert.Equal(t, rpc.CodeUnavailable, reply.Refusal.Code)
	assert.Empty(t, pub.snapshot())
}

func TestDurableWaitKeepsItsStartingGenerationAfterTakeover(t *testing.T) {
	runtime := channelruntime.NewClient(projection.NewStore(newHotPathTestClient(t)), nil, "")
	rig := newDurableRig(t, queueRigOptions{runtime: runtime}, manual("a", chat("before"), delayMS(400), chat("after")))
	channel := newLifecycleChannel(t, rig.bid, engagedState(lifecycle.Active, 2))

	runID := rig.fire(t, 0, "a", "")
	channel.move(t, engagedState(lifecycle.Disabled, 3), engagedState(lifecycle.Active, 4))
	rig.kill(0)

	assert.Equal(t, queueReasonCanceled, rig.awaitRecord(t, runID).Reason)
	assert.Equal(t, []string{"before@101/2"}, stampedOutputs(t, rig.pub))
}
