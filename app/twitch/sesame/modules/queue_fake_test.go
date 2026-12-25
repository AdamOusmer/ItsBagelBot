// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/pkg/playqueue"

	"go.uber.org/zap"
)

type fakeQueue struct {
	open     bool
	closesAt time.Time
	access   playqueue.Access
	line     []playqueue.Entry
	playing  []playqueue.Entry
	calledAt time.Time
	refuse   playqueue.JoinResult
	boosted  playqueue.BoostResult
	err      error

	joins  []playqueue.JoinRequest
	boosts []playqueue.BoostRequest
	calls  []playqueue.Call
}

func waiting(names ...string) []playqueue.Entry {
	entries := make([]playqueue.Entry, len(names))
	for i, name := range names {
		entries[i] = playqueue.Entry{ID: playqueue.ViewerID(name), Login: name, Name: name}
	}
	return entries
}

func queueDeps(q engine.QueueStore) engine.Deps {
	return engine.Deps{Queue: q, Log: zap.NewNop()}
}

func (f *fakeQueue) state() playqueue.State {
	return playqueue.State{Open: f.open, ClosesAt: f.closesAt, Access: f.access, CalledAt: f.calledAt}
}

func spotOf(entries []playqueue.Entry, viewer playqueue.ViewerID) int {
	return slices.IndexFunc(entries, func(e playqueue.Entry) bool { return e.ID == viewer })
}

func (f *fakeQueue) Open(_ context.Context, _ uint64, o playqueue.Opening) error {
	f.open, f.access, f.closesAt = true, o.Access, o.ClosesAt
	return f.err
}

func (f *fakeQueue) Close(_ context.Context, _ uint64, at time.Time) error {
	f.open, f.closesAt = !at.IsZero(), at
	return f.err
}

func (f *fakeQueue) StartStream(context.Context, uint64) error { return f.err }

func (f *fakeQueue) State(context.Context, uint64) (playqueue.State, error) { return f.state(), f.err }

func (f *fakeQueue) Spot(_ context.Context, _ uint64, viewer playqueue.ViewerID) (playqueue.Spot, error) {
	return playqueue.Spot{
		State: f.state(), Position: int64(spotOf(f.line, viewer) + 1), Total: int64(len(f.line)), Playing: spotOf(f.playing, viewer) >= 0,
	}, f.err
}

func (f *fakeQueue) Snapshot(_ context.Context, _ uint64, limit int) (playqueue.Snapshot, error) {
	shown := f.line
	if limit > 0 {
		shown = shown[:min(limit, len(shown))]
	}
	return playqueue.Snapshot{State: f.state(), Total: int64(len(f.line)), Playing: slices.Clone(f.playing), Waiting: slices.Clone(shown)}, f.err
}

func (f *fakeQueue) Find(_ context.Context, _ uint64, target string) (playqueue.Entry, bool, error) {
	if spot, _ := strconv.Atoi(target); spot > 0 && spot <= len(f.line) {
		return f.line[spot-1], true, f.err
	}
	name := strings.TrimPrefix(target, "@")
	for _, entry := range slices.Concat(f.line, f.playing) {
		if strings.EqualFold(entry.Login, name) || strings.EqualFold(entry.Name, name) {
			return entry, true, f.err
		}
	}
	return playqueue.Entry{}, false, f.err
}

func (f *fakeQueue) Join(_ context.Context, _ uint64, r playqueue.JoinRequest) (playqueue.JoinResult, error) {
	f.joins = append(f.joins, r)
	if f.err != nil || f.refuse.Outcome != playqueue.Joined {
		return f.refuse, f.err
	}
	if i := spotOf(f.line, r.Entry.ID); i >= 0 {
		return playqueue.JoinResult{Outcome: playqueue.AlreadyWaiting, Position: int64(i + 1), Total: int64(len(f.line))}, nil
	}
	f.line = append(f.line, r.Entry)
	return playqueue.JoinResult{Position: int64(len(f.line)), Total: int64(len(f.line))}, nil
}

func (f *fakeQueue) Boost(_ context.Context, _ uint64, r playqueue.BoostRequest) (playqueue.BoostResult, error) {
	f.boosts = append(f.boosts, r)
	return f.boosted, f.err
}

func (f *fakeQueue) Next(_ context.Context, _ uint64, c playqueue.Call) (playqueue.Called, error) {
	f.calls = append(f.calls, c)
	if f.err != nil {
		return playqueue.Called{}, f.err
	}
	count := min(c.Count, len(f.line))
	f.playing, f.line = f.line[:count:count], f.line[count:]
	return playqueue.Called{Players: f.playing, Remaining: int64(len(f.line))}, nil
}

func (f *fakeQueue) take(viewers []playqueue.ViewerID) []playqueue.Entry {
	var taken []playqueue.Entry
	for _, viewer := range viewers {
		if i := spotOf(f.line, viewer); i >= 0 {
			taken = append(taken, f.line[i])
			f.line = slices.Delete(f.line, i, i+1)
		}
	}
	return taken
}

func (f *fakeQueue) Pick(_ context.Context, _ uint64, _ time.Time, viewers ...playqueue.ViewerID) (playqueue.Called, error) {
	if f.err != nil {
		return playqueue.Called{}, f.err
	}
	picked := f.take(viewers)
	f.playing = append(f.playing, picked...)
	return playqueue.Called{Players: picked, Remaining: int64(len(f.line))}, nil
}

func (f *fakeQueue) Remove(_ context.Context, _ uint64, _ time.Time, viewers ...playqueue.ViewerID) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return len(f.take(viewers)) > 0, nil
}

func (f *fakeQueue) Move(_ context.Context, _ uint64, viewer playqueue.ViewerID, spot int64) (int64, error) {
	i := spotOf(f.line, viewer)
	if f.err != nil || i < 0 {
		return 0, f.err
	}
	entry := f.line[i]
	f.line = slices.Delete(f.line, i, i+1)
	to := min(int(spot)-1, len(f.line))
	f.line = slices.Insert(f.line, to, entry)
	return int64(to + 1), nil
}

func (f *fakeQueue) Shuffle(context.Context, uint64) (int64, error) {
	slices.Reverse(f.line)
	return int64(len(f.line)), f.err
}

func (f *fakeQueue) Clear(context.Context, uint64) error {
	f.line = nil
	return f.err
}

type unansweredQueue struct {
	*fakeQueue
}

func (q unansweredQueue) Next(ctx context.Context, channel uint64, c playqueue.Call) (playqueue.Called, error) {
	_, _ = q.fakeQueue.Next(ctx, channel, c)
	return playqueue.Called{}, context.DeadlineExceeded
}

func (q unansweredQueue) Pick(ctx context.Context, channel uint64, now time.Time, viewers ...playqueue.ViewerID) (playqueue.Called, error) {
	_, _ = q.fakeQueue.Pick(ctx, channel, now, viewers...)
	return playqueue.Called{}, context.DeadlineExceeded
}

func (q unansweredQueue) Remove(ctx context.Context, channel uint64, now time.Time, viewers ...playqueue.ViewerID) (bool, error) {
	_, _ = q.fakeQueue.Remove(ctx, channel, now, viewers...)
	return false, context.DeadlineExceeded
}

func (q unansweredQueue) Move(ctx context.Context, channel uint64, viewer playqueue.ViewerID, spot int64) (int64, error) {
	_, _ = q.fakeQueue.Move(ctx, channel, viewer, spot)
	return 0, context.DeadlineExceeded
}
