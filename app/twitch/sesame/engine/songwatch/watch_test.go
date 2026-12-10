// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songwatch_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/songwatch"
	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

const dueKey = "songwatch:due"

type lookResult struct {
	obs songwatch.Observation
	err error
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

func lookSettled(t *testing.T, client valkey.Client, channel uint64, removed bool) bool {
	left, found := dueIn(t, client, channel)
	if removed {
		return !found
	}
	return left > time.Second
}

func TestWatchSchedulesTheNextLook(t *testing.T) {
	for i, tc := range []struct {
		name    string
		look    lookResult
		want    time.Duration
		removed bool
	}{
		{"looks again in ten seconds", lookResult{}, 10 * time.Second, false},
		{"looks just after the playing track ends", lookResult{obs: songwatch.Observation{Remaining: 3 * time.Second}}, 4 * time.Second, false},
		{"a track ending after the next look changes nothing", lookResult{obs: songwatch.Observation{Remaining: time.Minute}}, 10 * time.Second, false},
		{"waits out a Spotify hold", lookResult{obs: songwatch.Observation{Hold: 15 * time.Hour}}, 15 * time.Hour, false},
		{"backs off after a failed look", lookResult{err: errors.New("could not reach Spotify")}, 30 * time.Second, false},
		{"stops watching an offline channel", lookResult{obs: songwatch.Observation{Stop: true}}, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := valkeytest.Real(t)
			channel := uint64(900_000 + i)
			looked := make(chan struct{}, 1)
			observe := func(_ context.Context, got uint64) (songwatch.Observation, error) {
				assert.Equal(t, channel, got)
				select {
				case looked <- struct{}{}:
				default:
				}
				return tc.look.obs, tc.look.err
			}
			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			watch := songwatch.New(client, observe, nil)
			go watch.Run(ctx)
			require.NoError(t, watch.Wake(ctx, channel))

			select {
			case <-looked:
			case <-time.After(10 * time.Second):
				t.Fatal("the woken channel was never looked at")
			}
			require.Eventually(t, func() bool { return lookSettled(t, client, channel, tc.removed) }, 5*time.Second, 20*time.Millisecond)
			cancel()

			left, _ := dueIn(t, client, channel)
			if !tc.removed {
				assert.InDelta(t, float64(tc.want), float64(left), float64(1500*time.Millisecond))
			}
			client.Do(context.Background(), client.B().Zrem().Key(dueKey).Member(strconv.FormatUint(channel, 10)).Build())
		})
	}
}
