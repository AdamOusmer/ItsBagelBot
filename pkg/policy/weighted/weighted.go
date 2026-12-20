// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package weighted

import (
	"context"
	"slices"
	"sync"
	"time"

	"go.uber.org/zap"
)

type ScalePolicy struct {
	MinRoutines    int
	MaxRoutines    int
	MinConsumers   int
	MaxConsumers   int
	ScaleUpAfter   time.Duration
	ScaleDownAfter time.Duration
}

type Lane[T any] struct {
	Subscribe func(context.Context) (<-chan T, error)
	Process   func(T)
	Nack      func(T)
	Reserve   int
}

type Consumer struct {
	done <-chan struct{}
}

func (c *Consumer) Drain(ctx context.Context) error {
	select {
	case <-c.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Handlers must be safe for concurrent use.
func Start[T any](ctx context.Context, lanes []Lane[T], policy ScalePolicy, log *zap.Logger) (*Consumer, error) {
	if log == nil {
		log = zap.NewNop()
	}
	ctx, cancel := context.WithCancel(ctx)
	s := &supervisor[T]{
		ctx:      ctx,
		lanes:    slices.Clone(lanes),
		policy:   policy.normalized(),
		log:      log,
		finished: make(chan *consumerUnit),
	}
	for len(s.units) < s.policy.MinConsumers {
		if err := s.startUnit(); err != nil {
			cancel()
			return nil, err
		}
	}
	done := make(chan struct{})
	go func() {
		s.run()
		cancel()
		s.draining.Wait()
		close(done)
	}()
	return &Consumer{done: done}, nil
}

type supervisor[T any] struct {
	ctx    context.Context
	lanes  []Lane[T]
	policy ScalePolicy
	log    *zap.Logger

	draining sync.WaitGroup
	finished chan *consumerUnit

	units                []*consumerUnit
	busySince, idleSince time.Time
}

func (s *supervisor[T]) run() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for len(s.units) > 0 {
		select {
		case <-s.ctx.Done():
			return
		case unit := <-s.finished:
			s.units = slices.DeleteFunc(s.units, func(current *consumerUnit) bool { return current == unit })
		case now := <-ticker.C:
			s.adjust(now)
		}
	}
}

func (s *supervisor[T]) adjust(now time.Time) {
	blocked, idle := s.activity()
	if blocked != nil {
		s.idleSince = time.Time{}
		if scaleElapsed(&s.busySince, now, s.policy.ScaleUpAfter) {
			s.grow(blocked)
		}
		return
	}
	s.busySince = time.Time{}
	if !idle {
		s.idleSince = time.Time{}
		return
	}
	if scaleElapsed(&s.idleSince, now, s.policy.ScaleDownAfter) {
		s.shrink()
	}
}

func (s *supervisor[T]) activity() (*consumerUnit, bool) {
	var blocked *consumerUnit
	smallest := s.policy.MaxRoutines
	idle := true
	for _, unit := range s.units {
		waiting, empty, capacity := unit.pool.activity()
		idle = idle && empty
		if waiting && capacity <= smallest {
			blocked, smallest = unit, capacity
		}
	}
	return blocked, idle
}

func scaleElapsed(since *time.Time, now time.Time, delay time.Duration) bool {
	if since.IsZero() {
		*since = now
	}
	if now.Sub(*since) < delay {
		return false
	}
	*since = now
	return true
}

func (s *supervisor[T]) grow(unit *consumerUnit) {
	if unit.pool.resize(1, s.policy) {
		return
	}
	if len(s.units) >= s.policy.MaxConsumers {
		return
	}
	if err := s.startUnit(); err != nil {
		s.log.Error("failed to start consumer unit", zap.Error(err))
	}
}

func (s *supervisor[T]) shrink() {
	if len(s.units) > s.policy.MinConsumers {
		last := len(s.units) - 1
		s.units[last].cancel()
		s.units = slices.Delete(s.units, last, last+1)
		return
	}
	for _, unit := range s.units {
		unit.pool.resize(-1, s.policy)
	}
}

type consumerUnit struct {
	pool     *routinePool
	cancel   context.CancelFunc
	handlers sync.WaitGroup
}

func (s *supervisor[T]) startUnit() error {
	ctx, cancel := context.WithCancel(s.ctx)
	channels, err := subscribeLanes(ctx, s.lanes)
	if err != nil {
		cancel()
		return err
	}
	reserves := make([]int, len(s.lanes))
	for i, lane := range s.lanes {
		reserves[i] = lane.Reserve
	}
	unit := &consumerUnit{pool: newRoutinePool(reserves, s.policy.MinRoutines), cancel: cancel}
	s.units = append(s.units, unit)
	context.AfterFunc(ctx, unit.pool.close)
	var readers sync.WaitGroup
	for i, messages := range channels {
		lane := s.lanes[i]
		readers.Go(func() { readLane(ctx, unit, i, messages, lane.Process, lane.Nack) })
	}
	s.draining.Go(func() {
		readers.Wait()
		select {
		case s.finished <- unit:
		case <-ctx.Done():
		}
		cancel()
		unit.handlers.Wait()
	})
	return nil
}

func readLane[T any](ctx context.Context, unit *consumerUnit, index int, messages <-chan T, process func(T), nack func(T)) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-messages:
			if !ok {
				return
			}
			if !unit.pool.acquire(index) {
				if nack != nil {
					nack(msg)
				}
				return
			}
			unit.handlers.Go(func() {
				defer unit.pool.release(index)
				process(msg)
			})
		}
	}
}

func (p ScalePolicy) normalized() ScalePolicy {
	if p.MinRoutines < 1 {
		p.MinRoutines = 1
	}
	if p.MaxRoutines < p.MinRoutines {
		p.MaxRoutines = p.MinRoutines
	}
	if p.MaxConsumers < 1 {
		p.MaxConsumers = 1
	}
	if p.MinConsumers < 1 {
		p.MinConsumers = 1
	}
	if p.MaxConsumers < p.MinConsumers {
		p.MaxConsumers = p.MinConsumers
	}
	if p.ScaleUpAfter <= 0 {
		p.ScaleUpAfter = 5 * time.Second
	}
	if p.ScaleDownAfter <= 0 {
		p.ScaleDownAfter = 30 * time.Second
	}
	return p
}

func subscribeLanes[T any](ctx context.Context, lanes []Lane[T]) ([]<-chan T, error) {
	channels := make([]<-chan T, len(lanes))
	for i, lane := range lanes {
		messages, err := lane.Subscribe(ctx)
		if err != nil {
			return nil, err
		}
		channels[i] = messages
	}
	return channels, nil
}

type routinePool struct {
	changed                   *sync.Cond
	available                 []int
	running                   []int
	capacity, active, waiting int
	closed                    bool
}

func newRoutinePool(reserves []int, capacity int) *routinePool {
	shares := make([]int, len(reserves))
	free := 100
	for _, r := range reserves {
		free -= r
	}
	for i, r := range reserves {
		shares[i] = free + r
	}
	return &routinePool{changed: sync.NewCond(&sync.Mutex{}), available: shares, running: make([]int, len(reserves)), capacity: capacity}
}

func (p *routinePool) laneLimit(lane int) int {
	return max(1, p.capacity*p.available[lane]/100)
}

func (p *routinePool) acquire(lane int) bool {
	p.changed.L.Lock()
	defer p.changed.L.Unlock()
	p.waiting++
	for !p.closed && !p.canRun(lane) {
		p.changed.Wait()
	}
	p.waiting--
	if p.closed {
		return false
	}
	p.running[lane]++
	p.active++
	return true
}

func (p *routinePool) canRun(lane int) bool {
	return p.active < p.capacity && p.running[lane] < p.laneLimit(lane)
}

func (p *routinePool) release(lane int) {
	p.changed.L.Lock()
	p.running[lane]--
	p.active--
	p.changed.Broadcast()
	p.changed.L.Unlock()
}

func (p *routinePool) activity() (waiting, idle bool, capacity int) {
	p.changed.L.Lock()
	defer p.changed.L.Unlock()
	return p.waiting > 0, p.active == 0, p.capacity
}

func (p *routinePool) resize(delta int, policy ScalePolicy) bool {
	p.changed.L.Lock()
	defer p.changed.L.Unlock()
	next := p.capacity + delta
	if next < policy.MinRoutines || next > policy.MaxRoutines {
		return false
	}
	p.capacity = next
	p.changed.Broadcast()
	return true
}

func (p *routinePool) close() {
	p.changed.L.Lock()
	p.closed = true
	p.changed.Broadcast()
	p.changed.L.Unlock()
}
