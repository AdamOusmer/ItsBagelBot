// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

type publishResolution struct {
	sequence uint64
	err      error
}

type publishError struct {
	first uint64
	last  uint64
	cause error
	count uint64
}

type flushState struct {
	target uint64
	err    error
}

const maxPendingPublishErrors = 128

func (p *batchPublisher) markAccepted() uint64 {
	return p.accepted.Add(1)
}

func (p *batchPublisher) completeBatch(batch []publishRequest, err error) {
	p.stateMu.Lock()
	p.ensureResolutionCapacityLocked()
	for i := range batch {
		sequence := batch[i].sequence
		p.resolved[sequence%uint64(len(p.resolved))] = publishResolution{sequence: sequence, err: flushVisibleError(batch[i], err)}
	}
	p.advanceCompletedLocked()
	p.signal.Broadcast()
	p.stateMu.Unlock()
	if err != nil {
		p.log.Error("asynchronous NATS publish failed", zap.Int("count", len(batch)), zap.Error(err))
	}
}

// A confirmed request reports its failure to its own caller; recording it too fails the next unrelated Flush.
func flushVisibleError(request publishRequest, err error) error {
	if request.confirmed != nil {
		return nil
	}
	return err
}

func (p *batchPublisher) advanceCompletedLocked() {
	for p.completed < p.accepted.Load() {
		next := p.completed + 1
		resolved := p.resolved[next%uint64(len(p.resolved))]
		if resolved.sequence != next {
			break
		}
		p.resolved[next%uint64(len(p.resolved))] = publishResolution{}
		p.completed = next
		if resolved.err != nil {
			p.recordErrorLocked(next, resolved.err)
		}
	}
}

func (p *batchPublisher) recordErrorLocked(sequence uint64, err error) {
	if len(p.errors) < maxPendingPublishErrors {
		p.errors = append(p.errors, publishError{first: sequence, last: sequence, cause: err, count: 1})
		return
	}
	tail := &p.errors[len(p.errors)-1]
	tail.last = sequence
	tail.count++
}

func (p *batchPublisher) ensureResolutionCapacityLocked() {
	needed := p.accepted.Load() - p.completed + 1
	if uint64(len(p.resolved)) >= needed {
		return
	}
	size := 1024
	for uint64(size) < needed {
		size *= 2
	}
	resized := make([]publishResolution, size)
	for _, resolved := range p.resolved {
		if resolved.sequence > p.completed {
			resized[resolved.sequence%uint64(size)] = resolved
		}
	}
	p.resolved = resized
}

func (p *batchPublisher) Flush(ctx context.Context) error {
	target, flushID := p.snapshotFlush()
	return p.waitFlush(ctx, target, flushID)
}

func (p *batchPublisher) snapshotFlush() (target, flushID uint64) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	target = p.accepted.Load()
	return target, p.registerFlushLocked(target)
}

func (p *batchPublisher) registerFlush(target uint64) uint64 {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	return p.registerFlushLocked(target)
}

func (p *batchPublisher) registerFlushLocked(target uint64) uint64 {
	p.nextFlush++
	flushID := p.nextFlush
	if p.activeFlushes == nil {
		p.activeFlushes = make(map[uint64]flushState)
	}
	p.activeFlushes[flushID] = flushState{target: target}
	return flushID
}

func (p *batchPublisher) waitFlush(ctx context.Context, target, flushID uint64) error {
	p.stateMu.Lock()
	if p.completed < target && ctx.Done() != nil {
		stop := context.AfterFunc(ctx, p.wakeFlushes)
		defer stop()
	}
	var err error
	for p.completed < target {
		if ctx.Err() != nil {
			err = ctx.Err()
			break
		}
		p.signal.Wait()
	}
	resolved := err == nil
	if err == nil {
		p.captureFlushErrorsLocked()
		err = p.activeFlushes[flushID].err
	}
	p.finishFlushLocked(flushID, target, resolved)
	p.stateMu.Unlock()
	return err
}

func (p *batchPublisher) wakeFlushes() {
	p.stateMu.Lock()
	p.signal.Broadcast()
	p.stateMu.Unlock()
}

func (p *batchPublisher) captureFlushErrorsLocked() {
	for id, state := range p.activeFlushes {
		captured, ok := captureFlushError(state, p.errors)
		if !ok {
			continue
		}
		state = captured
		p.activeFlushes[id] = state
	}
}

func captureFlushError(state flushState, failures []publishError) (flushState, bool) {
	if state.err != nil {
		return state, false
	}
	err := flushErrorForTarget(state.target, failures)
	if err == nil {
		return state, false
	}
	state.err = err
	return state, true
}

func flushErrorForTarget(target uint64, failures []publishError) error {
	for _, failure := range failures {
		if failure.first > target {
			break
		}
		if failure.count > 1 {
			return fmt.Errorf("bus: %d asynchronous publish messages failed (first: %w)", failure.count, failure.cause)
		}
		return failure.cause
	}
	return nil
}

func (p *batchPublisher) finishFlushLocked(flushID, target uint64, resolved bool) {
	delete(p.activeFlushes, flushID)
	if !resolved {
		return
	}
	p.dropReportedErrorsLocked(target)
}

func (p *batchPublisher) dropReportedErrorsLocked(target uint64) {
	for len(p.errors) > 0 {
		failure := &p.errors[0]
		if failure.first > target {
			return
		}
		if failure.last > target {
			failure.first = target + 1
			return
		}
		p.errors = p.errors[1:]
	}
}
