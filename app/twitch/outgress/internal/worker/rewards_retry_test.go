// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/ratelimit"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

const twoRewardBatch = `{"id":"rewards-1","items":[` +
	`{"type":"reward_update","reward_id":"rw-1","payload":{"cost":50,"reset_on_stream_end":true}},` +
	`{"type":"reward_update","reward_id":"rw-2","payload":{"cost":60}}]}`

func stretch() apiReward {
	return apiReward{ID: "rw-2", Title: "Stretch", Cost: 200, IsEnabled: true}
}

func (a *rewardsAPI) hook(onPatch, onGet func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.onPatch, a.onGet = onPatch, onGet
}

func (a *rewardsAPI) streamerEdits(id string, edit func(*apiReward)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	edit(a.rewards[id])
}

func repriced(cost int) func(*apiReward) {
	return func(r *apiReward) { r.Cost = cost }
}

func TestBatchedRewardUpdateRetriesAfterATransientFailure(t *testing.T) {
	api, vc := newRewardsAPI(hydrate(), stretch()), valkeytest.Spawn(t)
	w := rewardsWorker(t, api, vc, withBatchStore(NewValkeyBatchStore(vc)))
	batch := testMessage{Type: "batch", Payload: twoRewardBatch}

	api.setStatus("rw-1", http.StatusBadGateway)
	require.Error(t, batch.send(w))
	api.setStatus("rw-1", 0)
	require.NoError(t, batch.send(w))

	assert.Equal(t, 50, api.state("rw-1").Cost, "the failed change reaches Twitch on redelivery")
	assert.Equal(t, 60, api.state("rw-2").Cost)

	require.NoError(t, sendRewardRestore(w))
	assert.Equal(t, 100, api.state("rw-1").Cost)
}

func TestFailedPatchSnapshotNeverOverwritesALaterEdit(t *testing.T) {
	api, vc := newRewardsAPI(hydrate()), valkeytest.Spawn(t)
	w := rewardsWorker(t, api, vc)

	api.setStatus("rw-1", http.StatusBadGateway)
	require.Error(t, sendRewardUpdate(w, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))

	api.setStatus("rw-1", 0)
	api.streamerEdits("rw-1", repriced(777))
	api.resetCalls()
	require.NoError(t, sendRewardRestore(w))

	patches, _ := api.calls()
	assert.Empty(t, patches)
	assert.Equal(t, 777, api.state("rw-1").Cost)
}

func TestPatchThatAppliedButAnsweredFiveHundredKeepsTheFirstValue(t *testing.T) {
	api, vc := newRewardsAPI(hydrate()), valkeytest.Spawn(t)
	w := rewardsWorker(t, api, vc)
	api.failApplied = http.StatusBadGateway

	require.Error(t, sendRewardUpdate(w, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))
	assert.Equal(t, 50, api.state("rw-1").Cost)
	require.NoError(t, sendRewardUpdate(w, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))

	require.NoError(t, sendRewardRestore(w))
	assert.Equal(t, 100, api.state("rw-1").Cost)
}

func TestFirstValuesGoBackAfterChangesWithoutAnAnswer(t *testing.T) {
	const half, quarter, off = `"cost":50`, `"cost":25`, `"enabled":false`
	pricedByHand := personEdits(repriced(800))
	offRefused := whileTwitchAnswers(http.StatusForbidden, recipeSets(off))
	priceGoesBack := []string{`rw-1 {"cost":100}`}
	handPriceGoesBack := []string{`rw-1 {"cost":800}`}
	bothGoBack := []string{`rw-1 {"is_enabled":true,"cost":100}`}
	cases := map[string]rewardRestoreCase{
		"only change never redelivered": {
			steps: []rewardStep{recipeSetsWithoutAnAnswer(half)}, patches: priceGoesBack,
		},
		"redelivered after a refused change": {
			steps: []rewardStep{recipeSetsWithoutAnAnswer(half), offRefused, recipeSets(half)}, patches: priceGoesBack,
		},
		"price set by a person before the redelivery goes back": {
			steps: []rewardStep{recipeSetsWithoutAnAnswer(half), pricedByHand, recipeSets(half)}, patches: handPriceGoesBack,
		},
		"refused when redelivered": {
			steps: []rewardStep{recipeSetsWithoutAnAnswer(half), whileTwitchAnswers(http.StatusForbidden, recipeSets(half))}, patches: priceGoesBack,
		},
		"redelivered after another change": {
			steps: []rewardStep{recipeSetsWithoutAnAnswer(half), recipeSets(off), recipeSets(half)}, patches: bothGoBack,
		},
		"never redelivered": {
			steps: []rewardStep{recipeSetsWithoutAnAnswer(half), recipeSets(off)}, patches: bothGoBack,
		},
		"two changes redelivered in turn": {
			steps:   []rewardStep{recipeSetsWithoutAnAnswer(half), recipeSetsWithoutAnAnswer(off), recipeSets(half), recipeSets(off)},
			patches: bothGoBack,
		},
		"pause and cooldown never redelivered": {
			steps:   []rewardStep{recipeSetsWithoutAnAnswer(`"paused":true,"global_cooldown_seconds":60`), recipeSets(off)},
			patches: []string{`rw-1 {"is_enabled":true,"is_paused":false,"is_global_cooldown_enabled":false}`},
		},
		"second price never redelivered": {
			steps: []rewardStep{recipeSets(half), recipeSetsWithoutAnAnswer(quarter)}, patches: priceGoesBack,
		},
		"price set by a person before a change never redelivered goes back": {
			steps: []rewardStep{recipeSets(half), pricedByHand, recipeSetsWithoutAnAnswer(quarter)}, patches: handPriceGoesBack,
		},
		"price set by a person after a change never redelivered stays": {
			steps: []rewardStep{recipeSetsWithoutAnAnswer(half), recipeSets(off), pricedByHand}, patches: []string{`rw-1 {"is_enabled":true}`},
		},
	}
	for name, tc := range cases {
		t.Run(name, tc.run)
	}
}

func TestFirstValuesGoBackAfterAChangeLandsLate(t *testing.T) {
	const half, quarter, off, pauseAndCooldown = `"cost":50`, `"cost":25`, `"enabled":false`, `"paused":true,"global_cooldown_seconds":60`
	halfTimesOut := whileTwitchAnswers(http.StatusBadGateway, recipeFailsToSet(half))
	quarterTimesOut := whileTwitchAnswers(http.StatusBadGateway, recipeFailsToSet(quarter))
	halfLands, quarterLands := personEdits(repriced(50)), personEdits(repriced(25))
	pauseAndCooldownLand := personEdits(func(r *apiReward) {
		r.IsPaused, r.GlobalCooldown = true, apiCooldown{Enabled: true, Seconds: 60}
	})
	bothGoBack := []string{`rw-1 {"is_enabled":true,"cost":100}`}
	cases := map[string]rewardRestoreCase{
		"redelivered after another change": {
			steps: []rewardStep{halfTimesOut, recipeSets(off), halfLands, recipeSets(half)}, patches: bothGoBack,
		},
		"never redelivered": {
			steps: []rewardStep{halfTimesOut, recipeSets(off), halfLands}, patches: bothGoBack,
		},
		"second price redelivered after another change": {
			steps: []rewardStep{recipeSets(half), quarterTimesOut, recipeSets(off), quarterLands, recipeSets(quarter)}, patches: bothGoBack,
		},
		"second price never redelivered": {
			steps: []rewardStep{recipeSets(half), quarterTimesOut, recipeSets(off), quarterLands}, patches: bothGoBack,
		},
		"redelivered after a second price": {
			steps: []rewardStep{halfTimesOut, recipeSets(quarter), halfLands, recipeSets(half)}, patches: []string{`rw-1 {"cost":100}`},
		},
		"only the first of two prices lands": {
			steps: []rewardStep{halfTimesOut, quarterTimesOut, recipeSets(off), halfLands}, patches: bothGoBack,
		},
		"price set by a person before it lands goes back": {
			steps:   []rewardStep{halfTimesOut, personEdits(repriced(800)), recipeSets(off), halfLands, recipeSets(half)},
			patches: []string{`rw-1 {"is_enabled":true,"cost":800}`},
		},
		"pause and cooldown never redelivered": {
			steps:   []rewardStep{whileTwitchAnswers(http.StatusBadGateway, recipeFailsToSet(pauseAndCooldown)), recipeSets(off), pauseAndCooldownLand},
			patches: []string{`rw-1 {"is_enabled":true,"is_paused":false,"is_global_cooldown_enabled":false}`},
		},
	}
	for name, tc := range cases {
		t.Run(name, tc.run)
	}
}

type secondRequestRefused struct {
	allowAll
	requests int
}

func (l *secondRequestRefused) Allow(context.Context, ratelimit.Request) (bool, error) {
	l.requests++
	return l.requests != 2, nil
}

func channelStateUnread(failAt int, failure error) *dispatchRuntime {
	serving := servingSnapshot()
	serving.State.AdmissionGeneration = 1
	return &dispatchRuntime{fakeRuntime: fakeRuntime{serving}, failAt: failAt, failure: failure}
}

func TestSwitchedOffByAPersonStaysOffAfterARefusedChange(t *testing.T) {
	const off = `"enabled":false`
	refusals := map[string]rewardStep{
		"by Twitch":            whileTwitchAnswers(http.StatusForbidden, recipeSets(off)),
		"by Twitch rate limit": whileTwitchAnswers(http.StatusTooManyRequests, recipeFailsToSet(off)),
		"by our rate limit": func(t *testing.T, api *rewardsAPI, w *Worker) {
			w.limiter = &secondRequestRefused{}
			recipeFailsToSet(off)(t, api, w)
			w.limiter = allowAll{}
		},
		"by an unread channel state": func(t *testing.T, api *rewardsAPI, w *Worker) {
			w.runtime = channelStateUnread(4, errors.New("lifecycle authority unavailable"))
			recipeFailsToSet(off)(t, api, w)
			w.runtime = nil
		},
	}
	switchedOff := personEdits(func(r *apiReward) { r.IsEnabled = false })
	for name, refused := range refusals {
		tc := rewardRestoreCase{steps: []rewardStep{recipeSets(`"cost":50`), refused, switchedOff}, patches: []string{`rw-1 {"cost":100}`}}
		t.Run(name, tc.run)
	}
}

func TestRefusedPatchForgetsTheStagedValue(t *testing.T) {
	api, vc := newRewardsAPI(hydrate()), valkeytest.Spawn(t)
	w := rewardsWorker(t, api, vc)

	api.setStatus("rw-1", http.StatusBadGateway)
	require.Error(t, sendRewardUpdate(w, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))
	api.setStatus("rw-1", http.StatusForbidden)
	require.NoError(t, sendRewardUpdate(w, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))

	api.setStatus("rw-1", 0)
	api.streamerEdits("rw-1", repriced(777))
	require.NoError(t, sendRewardUpdate(w, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))
	require.NoError(t, sendRewardRestore(w))

	assert.Equal(t, 777, api.state("rw-1").Cost, "the restore puts back the value read for the change that worked")
}

func TestRestoreWaitsForARewardUpdateInFlight(t *testing.T) {
	api, vc := newRewardsAPI(hydrate()), valkeytest.Spawn(t)
	first, second := rewardsWorker(t, api, vc), rewardsWorker(t, api, vc)
	require.NoError(t, sendRewardUpdate(first, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))

	inPatch, release := make(chan struct{}), make(chan struct{})
	var entered atomic.Bool
	api.hook(func() {
		if entered.CompareAndSwap(false, true) {
			close(inPatch)
			<-release
		}
	}, nil)

	updated := make(chan error, 1)
	go func() { updated <- sendRewardUpdate(first, "rw-1", `{"cost":25,"reset_on_stream_end":true}`) }()
	<-inPatch
	restored := make(chan error, 1)
	go func() { restored <- sendRewardRestore(second) }()
	time.Sleep(150 * time.Millisecond)
	close(release)

	require.NoError(t, <-updated)
	require.NoError(t, <-restored)
	assert.Equal(t, hydrate(), api.state("rw-1"), "a change landing after the restore could never be put back")
	assert.Empty(t, snapshotFields(t, vc))
}

func TestRestoreBusyBehindARewardUpdateIsRedelivered(t *testing.T) {
	api, vc := newRewardsAPI(hydrate()), valkeytest.Spawn(t)
	w := rewardsWorker(t, api, vc)
	require.NoError(t, sendRewardUpdate(w, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))

	held := NewRewardSnapshots(vc).changeLock(testBroadcaster, "another-replica")
	won, err := held.Acquire(context.Background(), time.Minute)
	require.NoError(t, err)
	require.True(t, won)

	require.ErrorIs(t, sendRewardRestore(w), errRewardsBusy, "losing this delivery would leave the reward changed until the next stream")
	assert.Equal(t, 50, api.state("rw-1").Cost)

	require.NoError(t, held.Release(context.Background()))
	require.NoError(t, sendRewardRestore(w))
	assert.Equal(t, 100, api.state("rw-1").Cost)
}

func TestRestoreIsRedeliveredWhenTheChannelStateCannotBeRead(t *testing.T) {
	for name, failAt := range map[string]int{"before the reward read": 2, "before the reward change": 4} {
		t.Run(name, func(t *testing.T) {
			api, vc := newRewardsAPI(hydrate()), valkeytest.Spawn(t)
			w := rewardsWorker(t, api, vc)
			require.NoError(t, sendRewardUpdate(w, "rw-1", `{"cost":50,"reset_on_stream_end":true}`))

			unread := errors.New("lifecycle authority unavailable")
			w.runtime = channelStateUnread(failAt, unread)
			require.ErrorIs(t, sendRewardRestore(w), unread, "losing this delivery would leave the reward changed until the next stream")
			assert.Equal(t, 50, api.state("rw-1").Cost)

			require.NoError(t, sendRewardRestore(w))
			assert.Equal(t, 100, api.state("rw-1").Cost)
		})
	}
}

func retryUntilAccepted(t *testing.T, send func() error) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		err := send()
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Errorf("never accepted: %v", err)
			return
		}
		time.Sleep(time.Millisecond)
	}
}

func stressRewards(t *testing.T, api *rewardsAPI, vc valkey.Client) {
	t.Helper()
	replicas := []*Worker{rewardsWorker(t, api, vc), rewardsWorker(t, api, vc)}
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			w := replicas[i%len(replicas)]
			retryUntilAccepted(t, func() error {
				return sendRewardUpdate(w, "rw-1", `{"cost":`+strconv.Itoa(10+i)+`,"reset_on_stream_end":true}`)
			})
		})
	}
	for i := range 3 {
		wg.Go(func() {
			time.Sleep(time.Duration(rand.IntN(8)) * time.Millisecond)
			retryUntilAccepted(t, func() error { return sendRewardRestore(replicas[i%len(replicas)]) })
		})
	}
	wg.Wait()
	retryUntilAccepted(t, func() error { return sendRewardRestore(replicas[0]) })
}

func TestConcurrentChangesAndRestoresAlwaysReturnToTheOriginal(t *testing.T) {
	jitter := func() { time.Sleep(time.Duration(rand.IntN(4)) * time.Millisecond) }
	vc := valkeytest.Spawn(t)
	for round := range 25 {
		api := newRewardsAPI(hydrate())
		api.hook(jitter, jitter)
		stressRewards(t, api, vc)
		require.Equal(t, 100, api.state("rw-1").Cost, "round %d left a change no snapshot can put back", round)
		require.Empty(t, snapshotFields(t, vc), "round %d", round)
	}
}
