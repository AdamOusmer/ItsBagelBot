// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package live_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/handlers/overview/live"
)

const tick = 30 * time.Millisecond

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out: %s", what)
}

func texts(s *live.Subscriber) []string {
	var out []string
	for _, event := range s.Queued() {
		out = append(out, event.Data.(string))
	}
	return out
}

func counting(label string) (live.Frame, *atomic.Int32) {
	var calls atomic.Int32
	return func(_ context.Context, key string) (string, error) {
		return label + ":" + key + ":" + strconv.Itoa(int(calls.Add(1))), nil
	}, &calls
}

func broadcast(interval time.Duration, unchanged string, frames ...live.Frame) *live.Broadcast {
	return live.NewBroadcast(live.Config{Name: "live", Interval: interval, Unchanged: unchanged}, frames...)
}

func TestFirstSubscriberGetsAFrameWithoutWaitingATick(t *testing.T) {
	f, _ := counting("f")
	b := broadcast(time.Hour, "", f)
	sink := live.NewSubscriber()
	defer b.Subscribe("k", sink)()
	eventually(t, "first frame", func() bool { return slices.Equal(texts(sink), []string{"f:k:1"}) })
	if name := sink.Queued()[0].Name; name != "live" {
		t.Errorf("event name = %q", name)
	}
}

func TestSubscribersShareOneProducePerTick(t *testing.T) {
	f, calls := counting("f")
	b := broadcast(tick, "", f)
	sinks := []*live.Subscriber{live.NewSubscriber(), live.NewSubscriber(), live.NewSubscriber()}
	for _, sink := range sinks {
		defer b.Subscribe("k", sink)()
	}
	eventually(t, "three frames", func() bool { return calls.Load() >= 3 })
	if !slices.Equal(texts(sinks[0])[:1], texts(sinks[2])[:1]) {
		t.Errorf("sinks diverge: %v vs %v", texts(sinks[0]), texts(sinks[2]))
	}
}

func TestLateJoinerReplaysEveryFrameKind(t *testing.T) {
	b := broadcast(time.Hour, "", func(context.Context, string) (string, error) { return "a", nil }, func(context.Context, string) (string, error) { return "b", nil })
	first := live.NewSubscriber()
	defer b.Subscribe("k", first)()
	eventually(t, "both kinds", func() bool { return len(texts(first)) == 2 })
	late := live.NewSubscriber()
	defer b.Subscribe("k", late)()
	got := texts(late)
	slices.Sort(got)
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("late = %v", got)
	}
}

func TestLastUnsubscribeStopsTheTicker(t *testing.T) {
	f, calls := counting("f")
	b := broadcast(tick, "", f)
	off := b.Subscribe("k", live.NewSubscriber())
	eventually(t, "two frames", func() bool { return calls.Load() >= 2 })
	off()
	off()
	time.Sleep(tick)
	settled := calls.Load()
	time.Sleep(4 * tick)
	if calls.Load() != settled {
		t.Errorf("calls kept rising: %d -> %d", settled, calls.Load())
	}
}

func TestResubscribingAfterEmptyStartsFresh(t *testing.T) {
	f, _ := counting("f")
	b := broadcast(time.Hour, "", f)
	b.Subscribe("k", live.NewSubscriber())()
	time.Sleep(20 * time.Millisecond)
	again := live.NewSubscriber()
	defer b.Subscribe("k", again)()
	if got := texts(again); len(got) != 0 {
		t.Errorf("stale replay %v", got)
	}
	eventually(t, "fresh frame", func() bool { return len(texts(again)) == 1 })
}

func TestKeysAreIsolated(t *testing.T) {
	f, _ := counting("f")
	b := broadcast(time.Hour, "", f)
	x, y := live.NewSubscriber(), live.NewSubscriber()
	defer b.Subscribe("x", x)()
	defer b.Subscribe("y", y)()
	eventually(t, "both keys", func() bool { return len(texts(x)) == 1 && len(texts(y)) == 1 })
	if texts(x)[0][:3] != "f:x" || texts(y)[0][:3] != "f:y" {
		t.Errorf("x=%v y=%v", texts(x), texts(y))
	}
}

func TestSlowFrameIsNotStackedAndDoesNotHoldBackOthers(t *testing.T) {
	var slowCalls atomic.Int32
	release := make(chan struct{})
	b := broadcast(tick, "",
		func(context.Context, string) (string, error) { return "fast", nil },
		func(context.Context, string) (string, error) { slowCalls.Add(1); <-release; return "slow", nil })
	sink := live.NewSubscriber()
	defer b.Subscribe("k", sink)()
	eventually(t, "fast frame", func() bool { return slices.Contains(texts(sink), "fast") })
	time.Sleep(5 * tick)
	if slowCalls.Load() != 1 {
		t.Errorf("slow stacked: %d", slowCalls.Load())
	}
	close(release)
	eventually(t, "slow frame", func() bool { return slices.Contains(texts(sink), "slow") })
}

func TestFailingFrameIsSkippedAndRetried(t *testing.T) {
	var n atomic.Int32
	b := broadcast(tick, "", func(context.Context, string) (string, error) {
		if n.Add(1) == 1 {
			return "", errors.New("boom")
		}
		return "ok", nil
	})
	sink := live.NewSubscriber()
	defer b.Subscribe("k", sink)()
	eventually(t, "retry", func() bool { return slices.Contains(texts(sink), "ok") })
	if slices.Contains(texts(sink), "") {
		t.Errorf("failed frame delivered: %v", texts(sink))
	}
}

func TestUnchangedFrameReplacesRepeats(t *testing.T) {
	var n atomic.Int32
	frames := []string{"a", "a", "b"}
	b := broadcast(tick, "same", func(context.Context, string) (string, error) {
		return frames[min(int(n.Add(1))-1, len(frames)-1)], nil
	})
	sink := live.NewSubscriber()
	defer b.Subscribe("k", sink)()
	eventually(t, "three frames", func() bool { return len(texts(sink)) >= 3 })
	if got := texts(sink)[:3]; !slices.Equal(got, []string{"a", "same", "b"}) {
		t.Errorf("frames = %v", got)
	}
	late := live.NewSubscriber()
	defer b.Subscribe("k", late)()
	if got := texts(late); !slices.Equal(got, []string{"b"}) {
		t.Errorf("late replay = %v", got)
	}
}

func TestHubPublishesToTheBoardOnly(t *testing.T) {
	h := live.NewHub()
	mine, other := live.NewSubscriber(), live.NewSubscriber()
	off := h.Subscribe("1", mine)
	defer h.Subscribe("2", other)()
	h.Publish("1")
	off()
	h.Publish("1")
	if got := names(mine.Queued()); !slices.Equal(got, []string{"invalidate"}) {
		t.Errorf("mine=%v", got)
	}
	if got := other.Queued(); len(got) != 0 {
		t.Errorf("other=%v", got)
	}
}

func names(events []web.Event) []string {
	out := make([]string, 0, len(events))
	for _, event := range events {
		out = append(out, event.Name)
	}
	return out
}

func TestSubscriberServesQueuedEventsUntilTheRequestEnds(t *testing.T) {
	sink := live.NewSubscriber()
	sink.Push(web.Event{Name: "ready", Data: "1"})
	ctx, cancel := context.WithTimeout(context.Background(), 3*tick)
	defer cancel()
	var sent []string
	err := sink.Serve(ctx, func(event web.Event) error {
		sent = append(sent, event.Name)
		return nil
	})
	if err != nil || !slices.Equal(sent, []string{"ready"}) {
		t.Errorf("err=%v sent=%v", err, sent)
	}
}
