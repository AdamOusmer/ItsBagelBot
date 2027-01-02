// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/playqueue"

	"github.com/stretchr/testify/require"
)

var start = time.UnixMilli(1_800_000_000_000)

type rig struct {
	*testing.T
	store   *playqueue.Store
	channel uint64
	order   playqueue.Order
	now     time.Time
}

func newRig(t *testing.T) *rig {
	client := valkeytest.Real(t)
	channel := uint64(time.Now().UnixNano())
	t.Cleanup(func() {
		for _, key := range []string{"state", "line", "entries", "playing", "plays", "boosts", "names"} {
			client.Do(t.Context(), client.B().Del().Key(fmt.Sprintf("playqueue:{%d}:%s", channel, key)).Build())
		}
	})
	return &rig{T: t, store: playqueue.NewStore(client), channel: channel, now: start}
}

func (r *rig) open() *rig {
	r.Helper()
	require.NoError(r, r.store.Open(r.Context(), r.channel, playqueue.Opening{}))
	return r
}

func (r *rig) join(id string, seat playqueue.Seat, limits playqueue.Limits) playqueue.JoinResult {
	r.Helper()
	r.now = r.now.Add(time.Second)
	result, err := r.store.Join(r.Context(), r.channel, playqueue.JoinRequest{
		Entry: playqueue.Entry{ID: playqueue.ViewerID(id), Login: id, Name: id}, Seat: seat, Limits: limits, Now: r.now,
	})
	require.NoError(r, err)
	return result
}

func (r *rig) fill(ids ...string) *rig {
	r.Helper()
	for _, id := range ids {
		require.Equal(r, playqueue.Joined, r.join(id, playqueue.Seat{Tier: 4}, playqueue.Limits{}).Outcome, id)
	}
	return r
}

func (r *rig) next(c playqueue.Call) playqueue.Called {
	r.Helper()
	r.now = r.now.Add(time.Minute)
	c.Now = r.now
	called, err := r.store.Next(r.Context(), r.channel, c)
	require.NoError(r, err)
	return called
}

func (r *rig) boost(id string) playqueue.BoostResult {
	r.Helper()
	r.now = r.now.Add(time.Second)
	result, err := r.store.Boost(r.Context(), r.channel, playqueue.BoostRequest{Viewer: playqueue.ViewerID(id), Order: r.order, Now: r.now})
	require.NoError(r, err)
	return result
}

func (r *rig) snapshot() playqueue.Snapshot {
	r.Helper()
	snapshot, err := r.store.Snapshot(r.Context(), r.channel, 0)
	require.NoError(r, err)
	return snapshot
}

func names(entries []playqueue.Entry) []string {
	out := make([]string, len(entries))
	for i, entry := range entries {
		out[i] = string(entry.ID)
	}
	return out
}

func (r *rig) line(want ...string) {
	r.Helper()
	require.Equal(r, want, names(r.snapshot().Waiting))
}

func TestJoinGate(t *testing.T) {
	r := newRig(t)
	require.Equal(t, playqueue.QueueClosed, r.join("a", playqueue.Seat{}, playqueue.Limits{}).Outcome)
	r.open()
	require.Equal(t, playqueue.JoinResult{Position: 1, Total: 1}, r.join("a", playqueue.Seat{}, playqueue.Limits{Size: 2}))
	require.Equal(t, playqueue.JoinResult{Outcome: playqueue.AlreadyWaiting, Position: 1, Total: 1}, r.join("a", playqueue.Seat{}, playqueue.Limits{Size: 1}))
	r.join("b", playqueue.Seat{}, playqueue.Limits{Size: 2})
	require.Equal(t, playqueue.JoinResult{Outcome: playqueue.QueueFull, Total: 2}, r.join("c", playqueue.Seat{}, playqueue.Limits{Size: 2}))

	forced, err := r.store.Join(t.Context(), r.channel, playqueue.JoinRequest{Entry: playqueue.GuestEntry("Sam"), Limits: playqueue.Limits{Size: 2}, Force: true, Now: r.now.Add(time.Second)})
	require.NoError(t, err)
	require.Equal(t, playqueue.JoinResult{Position: 3, Total: 3}, forced)
	r.line("a", "b", "guest:sam")
}

func TestCountdownClosesTheQueue(t *testing.T) {
	r := newRig(t).open()
	require.NoError(t, r.store.Close(t.Context(), r.channel, r.now.Add(2500*time.Millisecond)))
	r.fill("a", "b")
	require.Equal(t, playqueue.QueueClosed, r.join("c", playqueue.Seat{}, playqueue.Limits{}).Outcome)
	require.False(t, r.snapshot().Accepting(r.now))
	r.open().fill("c")
	require.NoError(t, r.store.Close(t.Context(), r.channel, time.Time{}))
	require.Equal(t, playqueue.QueueClosed, r.join("d", playqueue.Seat{}, playqueue.Limits{}).Outcome)
	r.line("a", "b", "c")
}

func TestGamesAndRestLimitReturningPlayers(t *testing.T) {
	r := newRig(t).open().fill("a")
	require.Equal(t, []string{"a"}, names(r.next(playqueue.Call{Count: 1}).Players))
	require.Equal(t, playqueue.AlreadyPlaying, r.join("a", playqueue.Seat{}, playqueue.Limits{}).Outcome)
	r.next(playqueue.Call{Count: 1})

	resting := r.join("a", playqueue.Seat{}, playqueue.Limits{Rest: 10 * time.Minute})
	require.Equal(t, playqueue.Resting, resting.Outcome)
	require.Equal(t, 10*time.Minute-time.Second, resting.RestLeft)
	require.Equal(t, playqueue.GamesUsed, r.join("a", playqueue.Seat{}, playqueue.Limits{Games: 1}).Outcome)
	require.Equal(t, playqueue.Joined, r.join("a", playqueue.Seat{}, playqueue.Limits{Games: 2}).Outcome)
	require.EqualValues(t, 1, r.snapshot().Waiting[0].Games)

	require.NoError(t, r.store.StartStream(t.Context(), r.channel))
	require.Zero(t, r.snapshot().Waiting[0].Games)
}

func TestTheBreakStartsWhenAPlayerLeavesTheGame(t *testing.T) {
	r := newRig(t).open().fill("player", "waiting")
	r.next(playqueue.Call{Count: 1})
	r.now = r.now.Add(20 * time.Minute)
	_, err := r.store.Remove(t.Context(), r.channel, r.now, "player", "waiting")
	require.NoError(t, err)

	limits := playqueue.Limits{Rest: 15 * time.Minute}
	require.Equal(t, playqueue.JoinResult{Outcome: playqueue.Resting, RestLeft: 15*time.Minute - time.Second}, r.join("player", playqueue.Seat{}, limits))
	require.Equal(t, playqueue.Joined, r.join("waiting", playqueue.Seat{}, limits).Outcome)
}

func TestGoingLiveFreesTheSeatsAndKeepsTheLine(t *testing.T) {
	r := newRig(t).open().fill("player", "waiting")
	r.next(playqueue.Call{Count: 1})
	require.NoError(t, r.store.StartStream(t.Context(), r.channel))

	snapshot := r.snapshot()
	require.Empty(t, snapshot.Playing)
	require.True(t, snapshot.CalledAt.IsZero())

	limits := playqueue.Limits{Games: 1, Rest: 10 * time.Minute}
	require.Equal(t, playqueue.JoinResult{Position: 2, Total: 2}, r.join("player", playqueue.Seat{Tier: 4}, limits))
	r.line("waiting", "player")
}

func TestPriorityAndFairSeats(t *testing.T) {
	r := newRig(t).open().fill("viewer")
	r.join("sub", playqueue.Seat{Tier: 2}, playqueue.Limits{})
	r.join("vip", playqueue.Seat{Tier: 1}, playqueue.Limits{})
	r.join("sub2", playqueue.Seat{Tier: 2}, playqueue.Limits{})
	r.line("vip", "sub", "sub2", "viewer")

	r.next(playqueue.Call{Count: 1})
	r.next(playqueue.Call{Count: 1})
	fair := func(tier int) playqueue.Seat { return playqueue.Seat{Tier: tier, Fair: true} }
	r.join("vip", fair(1), playqueue.Limits{})
	r.join("newcomer", fair(4), playqueue.Limits{})
	r.line("sub2", "viewer", "newcomer", "vip")
}

func TestBoosts(t *testing.T) {
	r := newRig(t).open().fill("a", "b", "c", "d")
	require.Equal(t, playqueue.BoostResult{Outcome: playqueue.BoostMoved, Position: 1, Total: 4, Boost: 1}, r.boost("c"))
	require.EqualValues(t, 2, r.boost("d").Position)
	r.line("c", "d", "a", "b")
	require.Equal(t, playqueue.BoostResult{Outcome: playqueue.BoostMoved, Position: 1, Total: 4, Boost: 2}, r.boost("d"))
	r.line("d", "c", "a", "b")

	require.Equal(t, playqueue.BoostFirst, r.boost("d").Outcome)
	require.Equal(t, playqueue.BoostAbsent, r.boost("ghost").Outcome)

	_, err := r.store.Remove(t.Context(), r.channel, r.now, "d")
	require.NoError(t, err)
	require.EqualValues(t, 1, r.join("d", playqueue.Seat{Tier: 4}, playqueue.Limits{}).Position)

	r.next(playqueue.Call{Count: 1})
	r.next(playqueue.Call{Count: 1})
	r.fill("d")
	r.line("a", "b", "d")
}

func TestNextCallsAWholeParty(t *testing.T) {
	r := newRig(t).open().fill("a", "b", "c")
	called := r.next(playqueue.Call{Count: 2})
	require.Equal(t, []string{"a", "b"}, names(called.Players))
	require.EqualValues(t, 1, called.Remaining)
	require.EqualValues(t, 1, called.Players[0].Games)

	snapshot := r.snapshot()
	require.Equal(t, []string{"a", "b"}, names(snapshot.Playing))
	require.Equal(t, r.now, snapshot.CalledAt)

	require.Equal(t, []string{"c"}, names(r.next(playqueue.Call{Count: 2}).Players))
	require.Empty(t, r.next(playqueue.Call{Count: 2}).Players)
	snapshot = r.snapshot()
	require.Empty(t, snapshot.Playing)
	require.True(t, snapshot.CalledAt.IsZero())
}

func TestRotateSendsPlayersToTheBack(t *testing.T) {
	r := newRig(t).open().fill("a", "b", "c")
	r.next(playqueue.Call{Count: 2})
	called := r.next(playqueue.Call{Count: 2, Rotate: true})
	require.Equal(t, []string{"c", "a"}, names(called.Players))
	require.EqualValues(t, 1, called.Remaining)
	r.fill("d")
	r.line("b", "d")
	require.EqualValues(t, 2, r.snapshot().Playing[1].Games)
}

func TestRandomDrawsFromTheTopGroup(t *testing.T) {
	r := newRig(t).open()
	want := map[string]bool{}
	for i := range 8 {
		id := fmt.Sprintf("viewer%d", i)
		r.fill(id)
		want[id] = true
	}
	r.join("sub", playqueue.Seat{Tier: 2}, playqueue.Limits{})
	r.boost("viewer7")

	draw := playqueue.Call{Count: 1, Order: playqueue.OrderRandom}
	require.Equal(t, []string{"viewer7"}, names(r.next(draw).Players))
	require.Equal(t, []string{"sub"}, names(r.next(draw).Players))
	delete(want, "viewer7")
	first := map[string]bool{}
	for range 7 {
		for _, id := range names(r.next(draw).Players) {
			require.True(t, want[id], id)
			require.False(t, first[id], id)
			first[id] = true
		}
	}
	require.Len(t, first, 7)
}

func TestBoostingTheFirstViewerOfARandomDraw(t *testing.T) {
	for name, tc := range map[string]struct {
		tiers []int
		want  playqueue.BoostOutcome
	}{
		"among viewers with the same chance": {[]int{4, 4, 4, 4, 4, 4, 4, 4}, playqueue.BoostMoved},
		"alone in line":                      {[]int{4}, playqueue.BoostFirst},
		"alone in the top group":             {[]int{2, 4, 4}, playqueue.BoostFirst},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t).open()
			r.order = playqueue.OrderRandom
			for i, tier := range tc.tiers {
				r.join(fmt.Sprintf("viewer%d", i), playqueue.Seat{Tier: tier}, playqueue.Limits{})
			}
			require.Equal(t, tc.want, r.boost("viewer0").Outcome)
			require.Equal(t, playqueue.BoostFirst, r.boost("viewer0").Outcome)
			require.Equal(t, []string{"viewer0"}, names(r.next(playqueue.Call{Count: 1, Order: r.order}).Players))
		})
	}
}

func TestPickAddsToTheRunningGame(t *testing.T) {
	r := newRig(t).open().fill("a", "b", "c", "d")
	r.next(playqueue.Call{Count: 1})
	for _, tc := range []struct {
		picked    []playqueue.ViewerID
		called    []string
		playing   []string
		remaining int64
	}{
		{picked: []playqueue.ViewerID{"d", "ghost", "b"}, called: []string{"d", "b"}, playing: []string{"a", "d", "b"}, remaining: 1},
		{picked: []playqueue.ViewerID{"ghost"}, called: []string{}, playing: []string{"a", "d", "b"}, remaining: 1},
	} {
		called, err := r.store.Pick(t.Context(), r.channel, r.now, tc.picked...)
		require.NoError(t, err)
		require.Equal(t, tc.called, names(called.Players))
		require.Equal(t, tc.playing, names(r.snapshot().Playing))
		require.Equal(t, tc.remaining, called.Remaining)
	}
}

func TestRemoveTakesWaitingAndPlayingViewers(t *testing.T) {
	r := newRig(t).open().fill("a", "b", "c")
	r.next(playqueue.Call{Count: 1})
	removed, err := r.store.Remove(t.Context(), r.channel, r.now, "a", "ghost", "c")
	require.NoError(t, err)
	require.True(t, removed)
	require.Empty(t, r.snapshot().Playing)
	require.Equal(t, []string{"b"}, names(r.snapshot().Waiting))
}

func TestMoveAndShuffleKeepEveryone(t *testing.T) {
	r := newRig(t).open().fill("a", "b", "c", "d")
	move := func(id string, spot, landed int64) {
		t.Helper()
		got, err := r.store.Move(t.Context(), r.channel, playqueue.ViewerID(id), spot)
		require.NoError(t, err)
		require.Equal(t, landed, got)
	}
	move("d", 2, 2)
	r.line("a", "d", "b", "c")
	move("a", 99, 4)
	r.line("d", "b", "c", "a")
	for range 200 {
		move("a", 2, 2)
		move("a", 3, 3)
	}
	r.line("d", "b", "a", "c")
	move("ghost", 1, 0)

	r.boost("c")
	n, err := r.store.Shuffle(t.Context(), r.channel)
	require.NoError(t, err)
	require.EqualValues(t, 3, n)
	waiting := names(r.snapshot().Waiting)
	require.Equal(t, "c", waiting[0])
	require.ElementsMatch(t, []string{"a", "b", "c", "d"}, waiting)
}

func TestCuratingTheLineKeepsEveryoneElsesPriority(t *testing.T) {
	const mod, sub, viewer = 0, 2, 4
	for _, tc := range []struct {
		name  string
		edit  func(r *rig) error
		joins int
		want  []string
	}{
		{"a viewer moved to the front", func(r *rig) error {
			_, err := r.store.Move(r.Context(), r.channel, "v1", 1)
			return err
		}, sub, []string{"v1", "m1", "s1", "s2", "new", "v2"}},
		{"a mod moved to the back", func(r *rig) error {
			_, err := r.store.Move(r.Context(), r.channel, "m1", 99)
			return err
		}, sub, []string{"s1", "s2", "new", "v1", "v2", "m1"}},
		{"a viewer placed between two subs", func(r *rig) error {
			_, err := r.store.Move(r.Context(), r.channel, "v1", 3)
			return err
		}, mod, []string{"m1", "new", "s1", "v1", "s2", "v2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t).open()
			for id, tier := range map[string]int{"m1": mod, "s1": sub, "v1": viewer} {
				r.join(id, playqueue.Seat{Tier: tier}, playqueue.Limits{})
			}
			r.join("s2", playqueue.Seat{Tier: sub}, playqueue.Limits{})
			r.join("v2", playqueue.Seat{Tier: viewer}, playqueue.Limits{})
			require.NoError(t, tc.edit(r))
			r.join("new", playqueue.Seat{Tier: tc.joins}, playqueue.Limits{})
			r.line(tc.want...)
		})
	}
}

func TestShuffleStaysInsideEachPriorityGroup(t *testing.T) {
	r := newRig(t).open()
	subs, viewers := []string{"s1", "s2", "s3", "s4"}, []string{"v1", "v2", "v3", "v4"}
	for i := range subs {
		r.join(viewers[i], playqueue.Seat{Tier: 4}, playqueue.Limits{})
		r.join(subs[i], playqueue.Seat{Tier: 2}, playqueue.Limits{})
	}
	orders := map[string]bool{}
	for range 20 {
		_, err := r.store.Shuffle(t.Context(), r.channel)
		require.NoError(t, err)
		line := names(r.snapshot().Waiting)
		require.ElementsMatch(t, subs, line[:4])
		require.ElementsMatch(t, viewers, line[4:])
		orders[fmt.Sprint(line)] = true
	}
	require.Greater(t, len(orders), 1)
	r.join("s5", playqueue.Seat{Tier: 2}, playqueue.Limits{})
	require.Equal(t, "s5", names(r.snapshot().Waiting)[4])
}

func TestALongLineReadsWhole(t *testing.T) {
	r := newRig(t).open()
	ids := make([]string, 2500)
	for i := range ids {
		ids[i] = fmt.Sprintf("viewer-%d", i)
	}
	r.fill(ids...)
	r.line(ids...)
}

func TestRemoveClearAndSpot(t *testing.T) {
	r := newRig(t).open().fill("a", "b", "c")
	r.next(playqueue.Call{Count: 1})
	spot, err := r.store.Spot(t.Context(), r.channel, "c")
	require.NoError(t, err)
	require.EqualValues(t, 2, spot.Position)
	require.EqualValues(t, 2, spot.Total)
	playing, err := r.store.Spot(t.Context(), r.channel, "a")
	require.NoError(t, err)
	require.True(t, playing.Playing)
	require.Zero(t, playing.Position)

	for id, want := range map[string]bool{"a": true, "b": true, "ghost": false} {
		removed, err := r.store.Remove(t.Context(), r.channel, r.now, playqueue.ViewerID(id))
		require.NoError(t, err)
		require.Equal(t, want, removed, id)
	}
	require.NoError(t, r.store.Clear(t.Context(), r.channel))
	snapshot := r.snapshot()
	require.Empty(t, snapshot.Waiting)
	require.True(t, snapshot.Open)
}

func TestRejoiningUpdatesTheNote(t *testing.T) {
	r := newRig(t).open()
	say := func(note string) {
		r.now = r.now.Add(time.Second)
		_, err := r.store.Join(t.Context(), r.channel, playqueue.JoinRequest{Entry: playqueue.Entry{ID: "a", Login: "a", Name: "Ä", Note: note}, Now: r.now})
		require.NoError(t, err)
	}
	say("gold 1")
	joined := r.now.UnixMilli()
	say("")
	require.Equal(t, "gold 1", r.snapshot().Waiting[0].Note)
	say(`dia "2" é`)
	require.Equal(t, playqueue.Entry{ID: "a", Login: "a", Name: "Ä", Note: `dia "2" é`, At: joined}, r.find("@ä"))
}

func (r *rig) find(target string) playqueue.Entry {
	r.Helper()
	entry, _, err := r.store.Find(r.Context(), r.channel, target)
	require.NoError(r, err)
	return entry
}

func TestFindAnswersToSpotNameAndGuest(t *testing.T) {
	r := newRig(t).open()
	for _, entry := range []playqueue.Entry{
		{ID: "1", Login: "yuki", Name: "ゆき"}, {ID: "2", Login: "sam", Name: "Sam"}, playqueue.GuestEntry("Sam"), {ID: "4", Login: "777", Name: "777"},
	} {
		r.now = r.now.Add(time.Second)
		_, err := r.store.Join(t.Context(), r.channel, playqueue.JoinRequest{Entry: entry, Now: r.now})
		require.NoError(t, err)
	}
	expect := func(when string, want map[string]playqueue.ViewerID) {
		t.Helper()
		for target, id := range want {
			require.Equal(t, id, r.find(target).ID, "%s: %s", when, target)
		}
	}
	expect("waiting", map[string]playqueue.ViewerID{"YUKI": "1", "@ゆき": "1", "2": "2", "sam": "2", "3": "guest:sam", "777": "4", "nobody": "", "9": "", "0": "", "99999999999999999999": ""})

	r.next(playqueue.Call{Count: 1})
	expect("yuki playing", map[string]playqueue.ViewerID{"yuki": "1", "1": "2"})
	_, err := r.store.Remove(t.Context(), r.channel, r.now, "2")
	require.NoError(t, err)
	expect("sam removed", map[string]playqueue.ViewerID{"sam": "guest:sam"})
	require.NoError(t, r.store.Clear(t.Context(), r.channel))
	expect("cleared", map[string]playqueue.ViewerID{"yuki": "1", "777": "", "sam": ""})
	r.next(playqueue.Call{Count: 1})
	expect("finished", map[string]playqueue.ViewerID{"yuki": ""})
}

func TestParallelJoinsNeverPassTheCap(t *testing.T) {
	r := newRig(t).open()
	var joined sync.Map
	var wg sync.WaitGroup
	for i := range 60 {
		wg.Go(func() {
			result, err := r.store.Join(t.Context(), r.channel, playqueue.JoinRequest{
				Entry: playqueue.Entry{ID: playqueue.ViewerID(fmt.Sprint(i)), Name: "v"}, Limits: playqueue.Limits{Size: 25}, Now: r.now,
			})
			if err == nil && result.Outcome == playqueue.Joined {
				joined.Store(i, result.Position)
			}
		})
	}
	wg.Wait()
	n := 0
	joined.Range(func(any, any) bool { n++; return true })
	require.Equal(t, 25, n)
	require.EqualValues(t, 25, r.snapshot().Total)
}
