// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songwatch_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/songqueue/songwatch"
	store "ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

const dueKey = "songwatch:v2:due"

type lookResult struct {
	obs     songwatch.Observation
	err     error
	pending bool
}

func dueIn(t *testing.T, client valkey.Client, channel uint64) (time.Duration, bool) {
	t.Helper()
	ctx := context.Background()
	score, err := client.Do(ctx, client.B().Zscore().Key(dueKey).Member(strconv.FormatUint(channel, 10)).Build()).AsFloat64()
	if valkey.IsValkeyNil(err) {
		return 0, false
	}
	require.NoError(t, err)
	now, err := client.Do(ctx, client.B().Time().Build()).AsStrSlice()
	require.NoError(t, err)
	secs, _ := strconv.ParseInt(now[0], 10, 64)
	micros, _ := strconv.ParseInt(now[1], 10, 64)
	return time.Duration(int64(score)-(secs*1000+micros/1000)) * time.Millisecond, true
}

type watchRig struct {
	t       *testing.T
	client  valkey.Client
	channel uint64
	looked  chan struct{}
	watch   *songwatch.Watch
}

func startWatch(t *testing.T, channel uint64, look lookResult) watchRig {
	rig := watchRig{t: t, client: valkeytest.Spawn(t), channel: channel, looked: make(chan struct{}, 8)}
	observe := func(_ context.Context, got uint64, overlay bool) (songwatch.Observation, error) {
		if !overlay && !look.pending {
			return songwatch.Observation{Drained: true}, nil
		}
		assert.Equal(t, channel, got)
		rig.looked <- struct{}{}
		return look.obs, look.err
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	rig.watch = songwatch.New(rig.client, observe, nil)
	go func() { defer close(done); rig.watch.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		<-done
		ctx := context.Background()
		_ = rig.watch.Close(ctx, channel, "page-1")
		rig.client.Do(ctx, rig.client.B().Zrem().Key(dueKey).Member(strconv.FormatUint(channel, 10)).Build())
	})
	return rig
}

func (r watchRig) waitForLook() {
	select {
	case <-r.looked:
	case <-time.After(10 * time.Second):
		r.t.Fatal("the channel was never looked at")
	}
}

func (r watchRig) scheduledAfterLook() time.Duration {
	var left time.Duration
	require.Eventually(r.t, func() bool {
		_, held, err := store.NewKV(r.client).ReadBytes(r.t.Context(), "songwatch:lease:"+strconv.FormatUint(r.channel, 10))
		if err != nil || held {
			return false
		}
		var found bool
		left, found = dueIn(r.t, r.client, r.channel)
		return found && left > time.Second
	}, 5*time.Second, 20*time.Millisecond)
	return left
}

func TestWatchSchedulesTheNextLook(t *testing.T) {
	for i, tc := range []struct {
		name string
		look lookResult
		want time.Duration
	}{
		{"looks again in ten seconds", lookResult{}, 10 * time.Second},
		{"looks just after the playing track ends", lookResult{obs: songwatch.Observation{Remaining: 3 * time.Second}}, 4 * time.Second},
		{"a track ending after the next look changes nothing", lookResult{obs: songwatch.Observation{Remaining: time.Minute}}, 10 * time.Second},
		{"waits out a Spotify hold", lookResult{obs: songwatch.Observation{Hold: 15 * time.Hour}}, 15 * time.Hour},
		{"verifies an ambiguous write before review", lookResult{obs: songwatch.Observation{HandoffIn: 5 * time.Second}, err: context.DeadlineExceeded}, 5 * time.Second},
		{"backs off after a failed look", lookResult{err: errors.New("could not reach Spotify")}, 30 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rig := startWatch(t, uint64(900_000+i), tc.look)
			require.NoError(t, rig.watch.Open(t.Context(), rig.channel, "page-1"))
			rig.waitForLook()
			assert.InDelta(t, float64(tc.want), float64(rig.scheduledAfterLook()), float64(1500*time.Millisecond))
		})
	}
}

func TestWatchStopsOnceTheLastPageCloses(t *testing.T) {
	rig := startWatch(t, 900_100, lookResult{})
	ctx := t.Context()
	require.NoError(t, rig.watch.Open(ctx, rig.channel, "page-1"))
	rig.waitForLook()
	rig.scheduledAfterLook()

	require.NoError(t, rig.watch.Close(ctx, rig.channel, "page-1"))
	require.NoError(t, rig.watch.Wake(ctx, rig.channel))
	require.Eventually(t, func() bool {
		_, found := dueIn(t, rig.client, rig.channel)
		return !found
	}, 5*time.Second, 20*time.Millisecond)
	assert.Empty(t, rig.looked, "a channel with no open page is not looked at")
}

func TestWatchIgnoresARenewedPage(t *testing.T) {
	rig := startWatch(t, 900_101, lookResult{})
	ctx := t.Context()
	require.NoError(t, rig.watch.Open(ctx, rig.channel, "page-1"))
	rig.waitForLook()
	rig.scheduledAfterLook()

	require.NoError(t, rig.watch.Open(ctx, rig.channel, "page-1"))
	left := rig.scheduledAfterLook()
	assert.Greater(t, left, 8*time.Second, "a page that only renews does not pull the next look forward")
}

func TestRequestScheduleWithoutPages(t *testing.T) {
	for i, tc := range []struct {
		name  string
		obs   songwatch.Observation
		after time.Duration
	}{
		{"early handoff", songwatch.Observation{Remaining: 170 * time.Second, HandoffIn: 155 * time.Second}, 155 * time.Second},
		{"track end", songwatch.Observation{Remaining: 170 * time.Second}, 171 * time.Second},
		{"paused", songwatch.Observation{}, time.Minute},
		{"hold", songwatch.Observation{Hold: time.Hour}, time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rig := startWatch(t, uint64(901000+i), lookResult{obs: tc.obs, pending: true})
			require.NoError(t, rig.watch.Wake(t.Context(), rig.channel))
			rig.waitForLook()
			assert.InDelta(t, float64(tc.after), float64(rig.scheduledAfterLook()), float64(1500*time.Millisecond))
		})
	}
}

func TestWatchSchedulesWhileAnotherChannelIsBlocked(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	first, second := make(chan struct{}, 1), make(chan struct{}, 1)
	w := songwatch.New(valkeytest.Spawn(t), func(ctx context.Context, id uint64, _ bool) (songwatch.Observation, error) {
		if id == 1 {
			first <- struct{}{}
			<-ctx.Done()
		} else {
			second <- struct{}{}
		}
		return songwatch.Observation{Drained: true}, nil
	}, nil)
	done := make(chan struct{})
	go func() { defer close(done); w.Run(ctx) }()
	defer func() { cancel(); <-done }()
	require.NoError(t, w.Wake(ctx, 1))
	for i, observed := range []chan struct{}{first, second} {
		select {
		case <-observed:
		case <-time.After(3 * time.Second):
			t.Fatalf("channel %d did not run", i+1)
		}
		if i == 0 {
			require.NoError(t, w.Wake(ctx, 2))
		}
	}
}

func TestWatchReplaysWakeDuringObservation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	client := valkeytest.Spawn(t)
	entered := make(chan struct{}, 2)
	resume := make(chan struct{})
	w := songwatch.New(client, func(ctx context.Context, _ uint64, _ bool) (songwatch.Observation, error) {
		select {
		case entered <- struct{}{}:
		case <-ctx.Done():
		}
		select {
		case <-resume:
		case <-ctx.Done():
		}
		return songwatch.Observation{Drained: true}, nil
	}, nil)
	done := make(chan struct{})
	go func() { defer close(done); w.Run(ctx) }()
	defer func() { cancel(); <-done }()
	require.NoError(t, w.Wake(ctx, 11))
	waitForObservation(t, entered)
	require.NoError(t, w.Wake(ctx, 11))
	select {
	case <-entered:
		t.Fatal("overlapping observations for one channel")
	case <-time.After(100 * time.Millisecond):
	}
	close(resume)
	waitForObservation(t, entered)
}

func waitForObservation(t *testing.T, entered <-chan struct{}) {
	t.Helper()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("wake was delayed until the recovery sweep")
	}
}
