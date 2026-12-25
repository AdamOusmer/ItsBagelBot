// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"
)

const watchEvery = 4 * time.Second

type deployRunID string

type RunFeed struct {
	runs chan *DeployRun
}

func (f *RunFeed) Runs() <-chan *DeployRun { return f.runs }

func (f *RunFeed) offer(run *DeployRun) {
	for {
		select {
		case f.runs <- run:
			return
		default:
			select {
			case <-f.runs:
			default:
			}
		}
	}
}

type runWatch struct {
	feeds  map[*RunFeed]struct{}
	cancel context.CancelFunc
}

type runWatches struct {
	mu    sync.Mutex
	byRun map[deployRunID]*runWatch
}

var watchedRuns = runWatches{byRun: map[deployRunID]*runWatch{}}

func (w *runWatches) leave(runID deployRunID, feed *RunFeed) {
	w.mu.Lock()
	defer w.mu.Unlock()
	watch, running := w.byRun[runID]
	if !running {
		return
	}
	delete(watch.feeds, feed)
	if len(watch.feeds) == 0 {
		watch.cancel()
		delete(w.byRun, runID)
	}
}

func (w *runWatches) feedsOf(runID deployRunID) []*RunFeed {
	w.mu.Lock()
	defer w.mu.Unlock()
	watch, running := w.byRun[runID]
	if !running {
		return nil
	}
	return slices.Collect(maps.Keys(watch.feeds))
}

func (s *Services) WatchDeployRun(ctx context.Context, id string) (*RunFeed, func()) {
	runID := deployRunID(id)
	feed := &RunFeed{runs: make(chan *DeployRun, 1)}
	watchedRuns.mu.Lock()
	defer watchedRuns.mu.Unlock()
	watch, running := watchedRuns.byRun[runID]
	if !running {
		loop, cancel := context.WithCancel(context.WithoutCancel(ctx))
		watch = &runWatch{feeds: map[*RunFeed]struct{}{}, cancel: cancel}
		watchedRuns.byRun[runID] = watch
		go s.pollRun(loop, runID)
	}
	watch.feeds[feed] = struct{}{}
	return feed, func() { watchedRuns.leave(runID, feed) }
}

func (s *Services) pollRun(ctx context.Context, runID deployRunID) {
	ticker := time.NewTicker(watchEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.pollOnce(ctx, runID)
		}
	}
}

func (s *Services) pollOnce(ctx context.Context, runID deployRunID) {
	run, err := s.DeployRun(ctx, string(runID))
	for _, feed := range watchedRuns.feedsOf(runID) {
		if err == nil {
			feed.offer(run)
			continue
		}
		go s.refetchInto(ctx, runID, feed)
	}
}

func (s *Services) refetchInto(ctx context.Context, runID deployRunID, feed *RunFeed) {
	if run, err := s.DeployRun(ctx, string(runID)); err == nil {
		feed.offer(run)
	}
}
