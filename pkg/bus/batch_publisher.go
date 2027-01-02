// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/env"

	"github.com/nats-io/nats.go"
	jsapi "github.com/nats-io/nats.go/jetstream"
	"go.uber.org/zap"
)

const (
	defaultPublishBatchSize = 128
	defaultPublishBatchWait = time.Millisecond
	defaultPublishAckWait   = 2 * time.Second
	minPublishAckWait       = time.Second
	maxPublishAckWait       = 30 * time.Second
	defaultPublishQueueSize = 16_384
	maxInflightCohorts      = 4
	maxInflightCohortSlots  = 64

	messageIDHeader = "Event-Message-Id"
)

func publishInflightCohorts() int {
	n := env.GetInt("NATS_PUBLISH_INFLIGHT_COHORTS", maxInflightCohorts)
	return min(max(n, 1), maxInflightCohortSlots)
}

var errPublisherClosed = errors.New("bus: publisher is closed")

type batchPublisher struct {
	nc  *nats.Conn
	js  nats.JetStreamContext
	log *zap.Logger

	ackWait time.Duration
	wire    wireMode
	modern  jsapi.JetStream

	mu         sync.RWMutex
	closed     bool
	closing    chan struct{}
	admissions sync.WaitGroup
	workers    map[publishLane]*publishBatchWorker

	stateMu       sync.Mutex
	accepted      atomic.Uint64
	completed     uint64
	resolved      []publishResolution
	errors        []publishError
	activeFlushes map[uint64]flushState
	nextFlush     uint64

	signal *sync.Cond
}

func publishAckWait() time.Duration {
	return min(max(env.GetDuration("NATS_PUBLISH_ACK_WAIT", defaultPublishAckWait), minPublishAckWait), maxPublishAckWait)
}

func publishQueueSize() int {
	return min(max(env.GetInt("NATS_PUBLISH_QUEUE_SIZE", defaultPublishQueueSize), 64), 65_536)
}

func newBatchPublisherConnection(url string, index int, wire wireMode, log *zap.Logger) (*batchPublisher, error) {
	opts := busOptions(clientName(fmt.Sprintf("batch-publisher-%d", index)))
	// A second queue in nats.go could replay expired publications after their callers saw failure.
	opts = append(opts, nats.ReconnectBufSize(-1))
	nc, err := nats.Connect(busPublishURL(endpoint(url)), opts...)
	if err != nil {
		return nil, fmt.Errorf("bus: connect batch publisher: %w", err)
	}
	ackWait := publishAckWait()
	js, err := nc.JetStream(append(jsDomainOption(), nats.PublishAsyncTimeout(ackWait))...)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("bus: jetstream batch publisher: %w", err)
	}
	modern, err := jsapi.NewWithDomain(nc, JSDomain())
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("bus: modern jetstream batch publisher: %w", err)
	}
	publisher := &batchPublisher{
		nc: nc, js: js, modern: modern, log: log, wire: wire, ackWait: ackWait,
		workers: make(map[publishLane]*publishBatchWorker), closing: make(chan struct{}),
	}
	publisher.signal = sync.NewCond(&publisher.stateMu)
	return publisher, nil
}

func (p *batchPublisher) publish(command publishCommand) error {
	request := newPublishRequest(command, publishMessage(command))
	if err := p.admit(command.ctx, command.stream, request); err != nil {
		releaseUnadmittedRequest(request)
		return err
	}
	return awaitPublishConfirmation(command.ctx, request)
}

func (p *batchPublisher) admit(ctx context.Context, stream string, request publishRequest) error {
	lane := request.lane(ctx, stream, p.wire)
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return errPublisherClosed
	}
	p.admissions.Add(1)
	worker := p.workers[lane]
	p.mu.RUnlock()
	defer p.admissions.Done()
	if worker == nil {
		var err error
		worker, err = p.startWorker(lane)
		if err != nil {
			return err
		}
	}
	request.setDispatchDeadline(ctx, p.ackWait)
	request.sequence = p.markAccepted()
	var err error
	select {
	case worker.requests <- request:
		return nil
	case <-ctx.Done():
		err = ctx.Err()
	case <-p.closing:
		err = errPublisherClosed
	}
	// A cancelled send must resolve its reservation, or ordered Flush waits forever.
	p.completeBatch([]publishRequest{request}, nil)
	return err
}

func (p *batchPublisher) startWorker(lane publishLane) (*publishBatchWorker, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, errPublisherClosed
	}
	if worker := p.workers[lane]; worker != nil {
		return worker, nil
	}
	slots := publishInflightCohorts()
	worker := &publishBatchWorker{
		js:       p.js,
		wire:     lane.wire,
		requests: make(chan publishRequest, publishQueueSize()),
		stop:     make(chan struct{}), done: make(chan struct{}), owner: p,
		slots:    make(chan struct{}, slots),
		spare:    make(chan []publishRequest, slots+1),
		futures:  make(chan []nats.PubAckFuture, slots),
		ackFirst: env.GetBool("NATS_ATOMIC_ACK_FIRST", true),

		batchSize:     publishBatchSize(lane.wire),
		batchWait:     publishBatchWait(lane.wire),
		overlapCommit: atomicPublishOverlap(),
	}
	p.workers[lane] = worker
	go worker.run()
	return worker, nil
}

func (p *batchPublisher) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	close(p.closing)
	p.mu.Unlock()
	p.admissions.Wait()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	flushErr := p.Flush(ctx)
	cancel()

	for _, worker := range p.workers {
		close(worker.stop)
	}
	for _, worker := range p.workers {
		<-worker.done
		worker.rejectQueued()
	}
	if err := p.nc.Drain(); err != nil {
		p.nc.Close()
		if flushErr != nil {
			return fmt.Errorf("bus: flush publisher: %v; drain: %w", flushErr, err)
		}
		return err
	}
	return flushErr
}
