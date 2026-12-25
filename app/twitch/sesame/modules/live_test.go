// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/engine/draw"
	"ItsBagelBot/app/twitch/sesame/module"
	lane "ItsBagelBot/internal/domain/event/lane"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type versionedLive struct {
	mu      sync.Mutex
	applied int64
	isLive  bool

	setCalls   []int64
	clearCalls []int64

	log *lifecycleLog
}

func (f *versionedLive) IsLive(context.Context, uint64) (bool, error) { return f.isLive, nil }

func (f *versionedLive) IsLiveAdmitted(context.Context, uint64) (bool, error) { return f.isLive, nil }

func (f *versionedLive) claim(calls *[]int64, version int64, name string, liveAfter bool) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	*calls = append(*calls, version)
	if version < f.applied {
		return false, nil
	}
	f.applied = version
	f.isLive = liveAfter
	f.log.add(name + ":" + strconv.FormatInt(version, 10))
	return true, nil
}

func (f *versionedLive) SetLive(_ context.Context, _ uint64, version int64) (bool, error) {
	return f.claim(&f.setCalls, version, "set", true)
}

func (f *versionedLive) ClearLive(_ context.Context, _ uint64, version int64) (bool, error) {
	return f.claim(&f.clearCalls, version, "clear", false)
}

type orderedTimers struct{ log *lifecycleLog }

func (t orderedTimers) ArmOnline(context.Context, uint64) { t.log.add("arm") }
func (t orderedTimers) DisarmAll(context.Context, uint64) { t.log.add("disarm") }

type orderedGreets struct{ log *lifecycleLog }

func (g orderedGreets) FirstGreet(context.Context, uint64, string) (bool, error) { return false, nil }
func (g orderedGreets) ResetGreets(context.Context, uint64) error {
	g.log.add("greets")
	return nil
}

type orderedDrawWake struct {
	engine.DrawStore
	log *lifecycleLog
}

func (w orderedDrawWake) Wake(_ context.Context, channel draw.ChannelID) error {
	w.log.add("wake:" + strconv.FormatUint(uint64(channel), 10))
	return nil
}

type orderedQueue struct {
	engine.QueueStore
	log *lifecycleLog
}

func (q orderedQueue) StartStream(_ context.Context, channel uint64) error {
	q.log.add("games:" + strconv.FormatUint(channel, 10))
	return nil
}

type lifecycleLog struct {
	mu    sync.Mutex
	items []string
}

func (l *lifecycleLog) add(item string) {
	l.mu.Lock()
	l.items = append(l.items, item)
	l.mu.Unlock()
}

func (l *lifecycleLog) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.items...)
}

func (l *lifecycleLog) reset() {
	l.mu.Lock()
	l.items = nil
	l.mu.Unlock()
}

func waitForLog(t *testing.T, l *lifecycleLog, n int) []string {
	t.Helper()
	assert.Eventually(t, func() bool { return len(l.snapshot()) >= n }, time.Second, time.Millisecond,
		"expected %d lifecycle entries, got %v", n, l.snapshot())
	return l.snapshot()
}

func millis(ts string) string {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		panic(err)
	}
	return strconv.FormatInt(t.UnixMilli(), 10)
}

func liveCtx(eventType, receivedAt string) *module.Context {
	return &module.Context{
		Env: lane.Envelope{
			Type:              eventType,
			BroadcasterUserID: "2",
			ReceivedAt:        receivedAt,
		},
		BroadcasterID: 2,
		Log:           zap.NewNop(),
	}
}

func runLifecycle(t *testing.T, m module.Module, eventType, ts string) {
	t.Helper()
	h := m.Events[eventType]
	require.NotNil(t, h, "module must handle %s", eventType)
	require.NoError(t, h(context.Background(), liveCtx(eventType, ts), func(*module.Output) {}))
}

func liveTestDeps(live engine.LiveStore, log *lifecycleLog) engine.Deps {
	return engine.Deps{
		Live:   live,
		Greet:  orderedGreets{log: log},
		Timers: orderedTimers{log: log},
		Seq:    engine.NewSequencer(),
		Log:    zap.NewNop(),
	}
}

func greetsAndArms(items []string) []string {
	var out []string
	for _, it := range items {
		if it == "greets" || it == "arm" {
			out = append(out, it)
		}
	}
	return out
}

type liveFixture struct {
	m    module.Module
	live *versionedLive
	log  *lifecycleLog
}

func newLiveFixture() liveFixture {
	fx := liveFixture{log: &lifecycleLog{}}
	fx.live = &versionedLive{log: fx.log}
	fx.m = Live(liveTestDeps(fx.live, fx.log))
	return fx
}

func TestRapidOnlineThenOfflineLeavesChannelOffline(t *testing.T) {
	const on = "2026-08-23T12:00:00Z"
	const off = "2026-08-23T12:00:01Z"

	fx := newLiveFixture()
	deps := liveTestDeps(fx.live, fx.log)
	deps.Draw = orderedDrawWake{log: fx.log}
	fx.m = Live(deps)

	runLifecycle(t, fx.m, "stream.online", on)
	runLifecycle(t, fx.m, "stream.offline", off)

	got := waitForLog(t, fx.log, 7)
	assert.Equal(t, []string{
		"set:" + millis(on),
		"wake:2",
		"greets",
		"arm",
		"clear:" + millis(off),
		"disarm",
		"wake:2",
	}, got, "offline effects must follow the online's, never interleave")
	assert.False(t, fx.live.isLive, "channel must end offline")
}

func TestQueueStartsAFreshCountEachStream(t *testing.T) {
	log := &lifecycleLog{}
	deps := liveTestDeps(&versionedLive{log: log}, log)
	deps.Queue = orderedQueue{log: log}

	runLifecycle(t, Live(deps), "stream.online", "1970-01-01T00:00:01Z")

	assert.Equal(t, []string{"set:1000", "games:2", "greets", "arm"}, waitForLog(t, log, 4))
}

type orderedHistory struct {
	log     *lifecycleLog
	changes chan engine.StreamChange
}

func (h orderedHistory) RecordStream(_ context.Context, change engine.StreamChange) error {
	h.log.add("history")
	h.changes <- change
	return nil
}

func TestStreamHistoryFollowsTheAcceptedLiveState(t *testing.T) {
	const on, off = "2026-08-23T12:00:00Z", "2026-08-23T14:00:00Z"
	fx := newLiveFixture()
	history := orderedHistory{log: fx.log, changes: make(chan engine.StreamChange, 4)}
	deps := liveTestDeps(fx.live, fx.log)
	deps.StreamHistory = history
	fx.m = Live(deps)
	run := func(eventType, at string, account int64) {
		c := liveCtx(eventType, at)
		c.AccountCreatedAt = account
		require.NoError(t, fx.m.Events[eventType](context.Background(), c, func(*module.Output) {}))
	}

	run("stream.online", on, 9)
	run("stream.offline", off, 9)
	run("stream.online", on, 9)
	run("stream.online", "2026-08-23T15:00:00Z", 0)

	got := waitForLog(t, fx.log, 10)
	assert.Equal(t, []string{"greets", "arm", "history", "clear:" + millis(off), "disarm", "history"}, got[1:7])
	assert.NotContains(t, got[7:], "history", "a stale start and an unregistered account must not be recorded")
	assert.Equal(t, engine.StreamChange{BroadcasterID: 2, AccountCreatedAt: 9, Live: true, AtMs: 1787486400000}, <-history.changes)
	assert.Equal(t, engine.StreamChange{BroadcasterID: 2, AccountCreatedAt: 9, AtMs: 1787493600000}, <-history.changes)
}

func TestStaleOnlineLosingToNewerOfflineIsIgnored(t *testing.T) {
	fx := newLiveFixture()

	runLifecycle(t, fx.m, "stream.offline", "1970-01-01T00:00:02Z")
	waitForLog(t, fx.log, 2)
	fx.log.reset()
	fx.live.mu.Lock()
	fx.live.setCalls, fx.live.clearCalls = nil, nil
	fx.live.mu.Unlock()

	runLifecycle(t, fx.m, "stream.online", "1970-01-01T00:00:01Z")

	assert.Eventually(t, func() bool {
		fx.live.mu.Lock()
		defer fx.live.mu.Unlock()
		return len(fx.live.setCalls) == 1
	}, time.Second, time.Millisecond, "stale online never reached the store")

	assert.Empty(t, fx.log.snapshot(), "superseded online must apply no state")
	assert.Empty(t, greetsAndArms(fx.log.snapshot()))
	assert.False(t, fx.live.isLive)
	assert.Equal(t, []int64{1000}, fx.live.setCalls, "the stale SET must have reached the store and lost")
}

func TestNewerOnlineAfterOfflineStartsCleanSession(t *testing.T) {
	fx := newLiveFixture()

	runLifecycle(t, fx.m, "stream.offline", "1970-01-01T00:00:01Z")
	runLifecycle(t, fx.m, "stream.online", "1970-01-01T00:00:05Z")

	got := waitForLog(t, fx.log, 5)
	assert.Equal(t, []string{"clear:1000", "disarm", "set:5000", "greets", "arm"}, got)
	assert.True(t, fx.live.isLive)
}

func TestLiveAndWatchTimeShareFallbackVersion(t *testing.T) {
	tick := &versionedWatchTicker{completed: make(chan bool, 1)}
	fx := newLiveFixture()
	c := liveCtx("stream.online", "")
	require.NoError(t, fx.m.Events["stream.online"](context.Background(), c, func(*module.Output) {}))
	time.Sleep(2 * time.Millisecond)
	m := Loyalty(engine.Deps{LoyaltyTick: tick, Log: zap.NewNop()})
	require.NoError(t, m.Events["stream.online"](context.Background(), c, func(*module.Output) {}))
	select {
	case <-tick.completed:
	case <-time.After(time.Second):
		t.Fatal("lifecycle task did not finish")
	}
	waitForLog(t, fx.log, 1)
	fx.live.mu.Lock()
	defer fx.live.mu.Unlock()
	require.Len(t, fx.live.setCalls, 1)
	assert.Equal(t, fx.live.setCalls[0], tick.version)
}

func TestStaleOfflineLosingToNewerOnlineIsIgnored(t *testing.T) {
	fx := newLiveFixture()

	runLifecycle(t, fx.m, "stream.online", "1970-01-01T00:00:02Z")
	waitForLog(t, fx.log, 3)
	fx.log.reset()

	runLifecycle(t, fx.m, "stream.offline", "1970-01-01T00:00:01Z")

	assert.Eventually(t, func() bool {
		fx.live.mu.Lock()
		defer fx.live.mu.Unlock()
		return len(fx.live.clearCalls) == 1
	}, time.Second, time.Millisecond, "stale offline never reached the store")

	assert.Never(t, func() bool { return len(fx.log.snapshot()) > 0 }, 200*time.Millisecond, 5*time.Millisecond,
		"a superseded offline must not disarm a live stream's timers")
	assert.True(t, fx.live.isLive)
}
