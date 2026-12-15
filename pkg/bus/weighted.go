// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/newrelic/go-agent/v3/newrelic"

	"go.uber.org/zap"
)

type WeightedLane struct {
	Sub     Subscriber
	Subject string
	Handle  func(*Message) error
	Reserve int
}

type ScalePolicy struct {
	MinRoutines    int
	MaxRoutines    int
	MinConsumers   int
	MaxConsumers   int
	ScaleUpAfter   time.Duration
	ScaleDownAfter time.Duration
}

// Handlers must be safe for concurrent use.
func ConsumeWeighted(ctx context.Context, app *newrelic.Application, lanes []WeightedLane, policy ScalePolicy, log *zap.Logger) (*Weighted, error) {

	policy = policy.normalized()

	reserves := make([]int, len(lanes))
	for i, lane := range lanes {
		reserves[i] = lane.Reserve
	}

	s := &supervisor{
		ctx:      ctx,
		finished: make(chan *consumerUnit),
		app:      app,
		lanes:    lanes,
		reserves: reserves,
		policy:   policy,
		log:      log,
	}

	for len(s.units) < policy.MinConsumers {
		unit, err := s.startUnit()
		if err != nil {
			for _, started := range s.units {
				started.cancel()
			}
			return nil, err
		}
		s.units = append(s.units, unit)
	}

	done := make(chan struct{})
	go func() {
		s.run()
		s.draining.Wait()
		close(done)
	}()
	return &Weighted{done: done}, nil
}

type Weighted struct{ done <-chan struct{} }

func (w *Weighted) Drain(ctx context.Context) error {
	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type supervisor struct {
	ctx      context.Context
	app      *newrelic.Application
	lanes    []WeightedLane
	reserves []int
	policy   ScalePolicy
	log      *zap.Logger

	draining sync.WaitGroup
	finished chan *consumerUnit

	units []*consumerUnit
}

func (s *supervisor) run() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	var window scaleWindow

	for {
		select {
		case <-s.ctx.Done():
			return
		case unit := <-s.finished:
			s.units = slices.DeleteFunc(s.units, func(current *consumerUnit) bool { return current == unit })
			if len(s.units) == 0 {
				return
			}
		case now := <-ticker.C:
			switch window.change(now, s.pressure(), s.policy) {
			case scaleUp:
				s.addUnit()
			case scaleDown:
				s.retireUnit()
			}
		}
	}
}

func (s *supervisor) pressure() scaleDirection {
	grow := len(s.units) < s.policy.MaxConsumers
	shrink := len(s.units) > s.policy.MinConsumers
	for _, u := range s.units {
		load := u.pool.stats()
		grow = grow && load.capacity >= s.policy.MaxRoutines && load.saturated()
		shrink = shrink && load.calm()
	}
	return direction(grow, shrink)
}

type scaleDirection int

const (
	scaleDown scaleDirection = -1
	steady    scaleDirection = 0
	scaleUp   scaleDirection = 1
)

func direction(grow, shrink bool) scaleDirection {
	if grow {
		return scaleUp
	}
	if shrink {
		return scaleDown
	}
	return steady
}

type scaleWindow struct {
	since time.Time
	trend scaleDirection
}

func (w *scaleWindow) change(now time.Time, trend scaleDirection, policy ScalePolicy) scaleDirection {
	if trend != w.trend {
		w.trend, w.since = trend, now
		return steady
	}
	delay := policy.ScaleUpAfter
	if trend == scaleDown {
		delay = policy.ScaleDownAfter
	}
	if trend == steady || now.Sub(w.since) < delay {
		return steady
	}
	w.since = now
	return trend
}

func (s *supervisor) addUnit() {
	u, err := s.startUnit()
	if err != nil {
		s.log.Error("failed to start consumer unit", zap.Error(err))
		return
	}
	s.units = append(s.units, u)
	s.log.Info("weighted consumer added", zap.Int("consumers", len(s.units)))
}

func (s *supervisor) retireUnit() {
	last := len(s.units) - 1
	u := s.units[last]
	s.units = s.units[:last]
	u.cancel()
	s.log.Info("weighted consumer retired", zap.Int("consumers", len(s.units)))
}

func (s *supervisor) startUnit() (*consumerUnit, error) {
	uctx, cancel := context.WithCancel(s.ctx)

	channels, err := subscribeLanes(uctx, s.lanes)
	if err != nil {
		cancel()
		return nil, err
	}

	pool := newRoutinePool(s.reserves, s.policy.MinRoutines)
	context.AfterFunc(uctx, pool.close)
	workers := newWorkerPool(newConsumeLanes(s.app, s.lanes, s.log), pool, s.policy.MaxRoutines)
	workers.resize(s.policy.MinRoutines)
	u := &consumerUnit{pool: pool, workers: workers, cancel: cancel}
	readers := u.startReaders(uctx, channels)
	if s.policy.MinRoutines != s.policy.MaxRoutines {
		u.scaler.Go(func() { u.autoscaleRoutines(uctx, s.policy, s.log) })
	}
	s.draining.Go(func() {
		readers.Wait()
		select {
		case s.finished <- u:
			cancel()
		case <-uctx.Done():
		}
		u.scaler.Wait()
		workers.stop()
	})

	return u, nil
}

func newConsumeLanes(app *newrelic.Application, lanes []WeightedLane, log *zap.Logger) []consumeLane {
	procs := make([]consumeLane, len(lanes))
	for i, lane := range lanes {
		procs[i] = newConsumeLane(app, lane.Subject, lane.Handle, log)
	}
	return procs
}

type consumerUnit struct {
	scaler  sync.WaitGroup
	pool    *routinePool
	workers *workerPool
	cancel  context.CancelFunc
}

// Spawn before widening the gate and narrow it before retiring, so workers never drop below capacity.
func (u *consumerUnit) setRoutines(n int) {
	capacity := u.pool.stats().capacity
	if n > capacity {
		u.workers.resize(n)
		u.pool.setCapacity(n)
		return
	}
	u.pool.setCapacity(n)
	u.workers.resize(n)
}

func (u *consumerUnit) autoscaleRoutines(ctx context.Context, policy ScalePolicy, log *zap.Logger) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	var window scaleWindow

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			load := u.pool.stats()
			trend := direction(load.capacity < policy.MaxRoutines && load.saturated(), load.capacity > policy.MinRoutines && load.calm())
			if delta := window.change(now, trend, policy); delta != steady {
				target := load.capacity + int(delta)
				u.setRoutines(target)
				log.Debug("consumer routines scaled", zap.Int("routines", target), zap.Int("workers", u.workers.liveWorkers()))
			}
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

func subscribeLanes(ctx context.Context, lanes []WeightedLane) ([]<-chan *Message, error) {
	channels := make([]<-chan *Message, len(lanes))
	for i, lane := range lanes {
		messages, err := lane.Sub.Subscribe(ctx, lane.Subject)
		if err != nil {
			return nil, err
		}
		channels[i] = messages
	}
	return channels, nil
}

type dispatch struct {
	msg  *Message
	lane int
}

func (u *consumerUnit) startReaders(ctx context.Context, channels []<-chan *Message) *sync.WaitGroup {
	var wg sync.WaitGroup
	for lane, messages := range channels {
		wg.Go(func() { u.readLane(ctx, lane, messages) })
	}
	return &wg
}

func (u *consumerUnit) readLane(ctx context.Context, lane int, messages <-chan *Message) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-messages:
			if !ok {
				return
			}
			if !u.pool.acquire(lane) {
				msg.Nack()
				return
			}
			u.workers.work <- dispatch{msg: msg, lane: lane}
		}
	}
}

type workerPool struct {
	work   chan dispatch
	retire chan struct{}

	procs []consumeLane
	gate  *routinePool

	alive sync.WaitGroup
	live  atomic.Int64

	mu      sync.Mutex
	desired int
}

func newWorkerPool(procs []consumeLane, gate *routinePool, max int) *workerPool {
	return &workerPool{
		work:   make(chan dispatch, max),
		retire: make(chan struct{}, max),
		procs:  procs,
		gate:   gate,
	}
}

func (w *workerPool) resize(n int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for w.desired < n {
		w.desired++
		w.growLocked()
	}
	for w.desired > n {
		w.desired--
		w.shrinkLocked()
	}
}

func (w *workerPool) growLocked() {
	select {
	case <-w.retire:
	default:
		w.live.Add(1)
		w.alive.Add(1)
		go w.run()
	}
}

func (w *workerPool) shrinkLocked() {
	select {
	case w.retire <- struct{}{}:
	default:
	}
}

func (w *workerPool) run() {
	defer w.alive.Done()
	defer w.live.Add(-1)

	for {
		select {
		case <-w.retire:
			return
		case d, ok := <-w.work:
			if !ok {
				return
			}
			w.handle(d)
		}
	}
}

func (w *workerPool) handle(d dispatch) {
	defer w.gate.release(d.lane)
	w.procs[d.lane].process(d.msg)
}

// Call only after every reader exited.
func (w *workerPool) stop() {
	close(w.work)
	w.alive.Wait()
}

func (w *workerPool) liveWorkers() int {
	return int(w.live.Load())
}

type routinePool struct {
	mu sync.Mutex

	conds   []*sync.Cond
	waiters []int

	capacity     int
	totalReserve int
	inflight     int
	laneInflight []int
	laneReserve  []int
	closed       bool
}

func newRoutinePool(laneReserve []int, capacity int) *routinePool {
	total := 0
	for _, r := range laneReserve {
		total += r
	}
	p := &routinePool{
		capacity:     capacity,
		totalReserve: total,
		laneInflight: make([]int, len(laneReserve)),
		laneReserve:  laneReserve,
		waiters:      make([]int, len(laneReserve)),
	}
	for range laneReserve {
		p.conds = append(p.conds, sync.NewCond(&p.mu))
	}
	return p
}

func (p *routinePool) laneLimit(lane int) int {
	otherReserve := p.totalReserve - p.laneReserve[lane]
	limit := p.capacity - ceilDiv(p.capacity*otherReserve, 100)
	if limit < 1 {
		limit = 1
	}
	return limit
}

func ceilDiv(a, b int) int {
	return (a + b - 1) / b
}

func (p *routinePool) acquire(lane int) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.waiters[lane]++
	for !p.closed && (p.inflight >= p.capacity || p.laneInflight[lane] >= p.laneLimit(lane)) {
		p.conds[lane].Wait()
	}
	p.waiters[lane]--
	if p.closed {
		return false
	}
	p.inflight++
	p.laneInflight[lane]++
	return true
}

func (p *routinePool) release(lane int) {
	p.mu.Lock()
	saturated := p.inflight >= p.capacity
	p.inflight--
	p.laneInflight[lane]--
	wake := p.waiters[lane] > 0
	p.mu.Unlock()
	if saturated {
		for _, c := range p.conds {
			c.Broadcast()
		}
	} else if wake {
		p.conds[lane].Signal()
	}
}

// Scaling callers must go through consumerUnit.setRoutines, which orders this against the workers.
func (p *routinePool) setCapacity(n int) {
	p.mu.Lock()
	p.capacity = n
	for _, c := range p.conds {
		c.Broadcast()
	}
	p.mu.Unlock()
}

type poolLoad struct {
	inflight, capacity int
	blocked            bool
}

func (l poolLoad) saturated() bool { return l.inflight >= l.capacity || l.blocked }
func (l poolLoad) calm() bool      { return !l.blocked && l.inflight*2 <= l.capacity }

func (p *routinePool) stats() poolLoad {
	p.mu.Lock()
	defer p.mu.Unlock()
	load := poolLoad{inflight: p.inflight, capacity: p.capacity}
	for lane, waiting := range p.waiters {
		if waiting > 0 && p.laneInflight[lane] >= p.laneLimit(lane) {
			load.blocked = true
			break
		}
	}
	return load
}

func (p *routinePool) close() {
	p.mu.Lock()
	p.closed = true
	for _, c := range p.conds {
		c.Broadcast()
	}
	p.mu.Unlock()
}
