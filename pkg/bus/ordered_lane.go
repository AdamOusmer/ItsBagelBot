// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	jsapi "github.com/nats-io/nats.go/jetstream"
	"github.com/newrelic/go-agent/v3/newrelic"
	"go.uber.org/zap"

	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/health"
	"ItsBagelBot/pkg/monitor"
)

const (
	orderedPriorityGroup = "ordered"
	orderedAckWait       = 15 * time.Second
	orderedPinnedTTL     = 10 * time.Second
	orderedFetchWait     = 2 * time.Second
	orderedNakDelay      = time.Second
	orderedRetryMin      = 2 * time.Second
	orderedRetryMax      = 10 * time.Second
	orderedStandbyPause  = time.Second
)

var (
	errOrderedStandby    = errors.New("bus: ordered lane is not pinned to this consumer")
	errOrderedUnresolved = errors.New("bus: ordered lane has earlier unresolved deliveries")
)

type OrderedLaneConfig struct {
	URL      string
	Group    string
	Subjects []string
	MaxBatch int
	App      *newrelic.Application
	Log      *zap.Logger
}

type OrderedBatch struct {
	Subject       string
	StreamCreated int64
	Messages      []*Message
}

type OrderedHandler func(context.Context, OrderedBatch) error

type OrderedConsumer struct {
	nc        *nats.Conn
	js        jsapi.JetStream
	cancel    context.CancelFunc
	lanes     []*orderedLane
	running   sync.WaitGroup
	closeOnce sync.Once
	closeErr  error
}

type orderedLane struct {
	js              jsapi.JetStream
	bound           time.Time
	name            string
	subject         string
	maxBatch        int
	pendingFetch    int
	consumer        jsapi.Consumer
	handle          OrderedHandler
	app             *newrelic.Application
	txnName         string
	log             *zap.Logger
	unresolvedSince atomic.Int64
	pinID           string
	lastPull        time.Time
	uncertainAck    uint64
	streamCreated   int64
}

type orderedDelivery struct {
	wire jsapi.Msg
	msg  *Message
}

func ConsumeOrdered(ctx context.Context, cfg OrderedLaneConfig, handle OrderedHandler) (*OrderedConsumer, error) {
	nc, err := nats.Connect(busURL(endpoint(cfg.URL)), busOptions(clientName(cfg.Group))...)
	if err != nil {
		return nil, err
	}
	js, err := jsapi.NewWithDomain(nc, JSDomain())
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("bus: modern jetstream context: %w", err)
	}
	runCtx, cancel := context.WithCancel(ctx)
	c := &OrderedConsumer{nc: nc, js: js, cancel: cancel}
	if err := c.start(runCtx, cfg, handle); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func (c *OrderedConsumer) start(ctx context.Context, cfg OrderedLaneConfig, handle OrderedHandler) error {
	log := cfg.Log
	if log == nil {
		log = zap.NewNop()
	}
	stream, err := c.js.Stream(ctx, DataStream.Name)
	if err != nil {
		return err
	}
	for _, subject := range cfg.Subjects {
		lane := &orderedLane{
			js:            c.js,
			streamCreated: stream.CachedInfo().Created.UnixNano(),
			name:          durableName(cfg.Group, subject),
			subject:       subject,
			maxBatch:      max(cfg.MaxBatch, 1),
			handle:        handle,
			app:           monitor.Resolve(cfg.App),
			txnName:       "consume " + normalizedDestination(subject),
			log:           log.With(zap.String("subject", subject)),
		}
		if err := lane.attach(ctx); err != nil && !errors.Is(err, errOrderedStandby) {
			return err
		}
		c.lanes = append(c.lanes, lane)
	}
	if err := verifyDataGeneration(ctx, c.js, stream.CachedInfo().Created.UnixNano()); err != nil {
		return err
	}
	for _, lane := range c.lanes {
		c.running.Add(1)
		go lane.run(ctx, &c.running)
	}
	return nil
}

// Close lets the in-flight batch finish, then releases the pin so a peer takes over at once.
func (c *OrderedConsumer) Close() error {
	c.closeOnce.Do(func() {
		c.cancel()
		c.running.Wait()
		c.closeErr = c.unpin()
		c.nc.Close()
	})
	return c.closeErr
}

func (c *OrderedConsumer) unpin() error {
	ctx, cancel := context.WithTimeout(context.Background(), pullProvisionTimeout)
	defer cancel()
	stream, err := c.js.Stream(ctx, DataStream.Name)
	if err != nil {
		return err
	}
	var errs []error
	for _, lane := range c.lanes {
		errs = append(errs, lane.unpin(ctx, stream))
	}
	return errors.Join(errs...)
}

func (l *orderedLane) unpin(ctx context.Context, stream jsapi.Stream) error {
	if l.pinID == "" || time.Since(l.lastPull) >= orderedPinnedTTL {
		return nil
	}
	info, err := l.consumer.Info(ctx)
	if err != nil {
		return err
	}
	if l.ownsPin(info) {
		return stream.UnpinConsumer(ctx, info.Name, orderedPriorityGroup)
	}
	return nil
}

func (l *orderedLane) ownsPin(info *jsapi.ConsumerInfo) bool {
	if !info.Created.Equal(l.bound) || time.Since(l.lastPull) >= orderedPinnedTTL {
		return false
	}
	for _, group := range info.PriorityGroups {
		if group.Group == orderedPriorityGroup && group.PinnedClientID == l.pinID {
			return true
		}
	}
	return false
}

func (c *OrderedConsumer) Healthy() bool {
	if !c.nc.IsConnected() {
		return false
	}
	return !slices.ContainsFunc(c.lanes, (*orderedLane).stuck)
}

func OrderedLaneCheck(name string, c *OrderedConsumer) health.Check {
	return health.Check{
		Name: "lane_" + name,
		Probe: func(context.Context) error {
			if !c.Healthy() {
				return errors.New("ordered consumer disconnected or a partition is failing")
			}
			return nil
		},
	}
}

func (l *orderedLane) consumerConfig() jsapi.ConsumerConfig {
	return jsapi.ConsumerConfig{
		Name:           l.name,
		Durable:        l.name,
		Description:    "ItsBagelBot ordered partition lane consumer",
		DeliverPolicy:  jsapi.DeliverAllPolicy,
		AckPolicy:      jsapi.AckAllPolicy,
		AckWait:        orderedAckWait,
		MaxDeliver:     -1,
		FilterSubject:  l.subject,
		ReplayPolicy:   jsapi.ReplayInstantPolicy,
		MaxAckPending:  l.maxBatch,
		PriorityPolicy: jsapi.PriorityPolicyPinned,
		PriorityGroups: []string{orderedPriorityGroup},
		PinnedTTL:      orderedPinnedTTL,
		Metadata:       map[string]string{managedConsumerMetadata: "true", consumerContractMetadata: "4"},
	}
}

func provisionOrdered(ctx context.Context, js jsapi.JetStream, desired jsapi.ConsumerConfig) (jsapi.Consumer, error) {
	provisionCtx, cancel := context.WithTimeout(ctx, pullProvisionTimeout)
	defer cancel()
	info, err := pullConsumerInfo(provisionCtx, js, DataStream.Name, desired.Name)
	if err != nil {
		return nil, err
	}
	if info != nil && info.Config.AckPolicy != jsapi.AckAllPolicy {
		return migrateOrdered(provisionCtx, js, desired, info)
	}
	if info == nil {
		info, err = pullConsumerInfo(provisionCtx, js, DataStream.Name, desired.Name+orderedSuccessor)
		if err != nil {
			return nil, err
		}
	}
	return bindOrdered(provisionCtx, js, desired, info)
}

const orderedSuccessor = "__ordered_v4"

func migrateOrdered(ctx context.Context, js jsapi.JetStream, desired jsapi.ConsumerConfig, legacy *jsapi.ConsumerInfo) (jsapi.Consumer, error) {
	if legacy.Config.DeliverSubject == "" {
		return nil, fmt.Errorf("bus: consumer %q requires an explicit pull consumer cutover", desired.Name)
	}
	if legacy.PushBound {
		return nil, errOrderedStandby
	}
	if newerConsumerContract(legacy.Config.Metadata, desired.Metadata) {
		return nil, fmt.Errorf("bus: consumer %q requires a newer contract", desired.Name)
	}
	if err := fenceLegacyConsumer(ctx, js, legacy.Config, desired); err != nil {
		return nil, err
	}
	desired.Name += orderedSuccessor
	desired.Durable = desired.Name
	if legacy.AckFloor.Stream > 0 {
		desired.DeliverPolicy = jsapi.DeliverByStartSequencePolicy
		desired.OptStartSeq = legacy.AckFloor.Stream + 1
	}
	info, err := pullConsumerInfo(ctx, js, DataStream.Name, desired.Name)
	if err != nil {
		return nil, err
	}
	return bindOrdered(ctx, js, desired, info)
}

func fenceLegacyConsumer(ctx context.Context, js jsapi.JetStream, cfg, desired jsapi.ConsumerConfig) error {
	if consumerContract(cfg) >= consumerContract(desired) {
		return nil
	}
	if cfg.Metadata == nil {
		cfg.Metadata = make(map[string]string)
	}
	cfg.Metadata[consumerContractMetadata] = desired.Metadata[consumerContractMetadata]
	_, err := js.UpdatePushConsumer(ctx, DataStream.Name, cfg)
	return err
}

func bindOrdered(ctx context.Context, js jsapi.JetStream, desired jsapi.ConsumerConfig, info *jsapi.ConsumerInfo) (jsapi.Consumer, error) {
	if info == nil {
		return js.CreateConsumer(ctx, DataStream.Name, desired)
	}
	if newerConsumerContract(info.Config.Metadata, desired.Metadata) {
		return nil, fmt.Errorf("bus: consumer %q requires a newer contract", info.Name)
	}
	desired.Name, desired.Durable = info.Name, info.Name
	desired.DeliverPolicy = info.Config.DeliverPolicy
	desired.OptStartSeq = info.Config.OptStartSeq
	desired.OptStartTime = info.Config.OptStartTime
	return js.UpdateConsumer(ctx, DataStream.Name, desired)
}

func (l *orderedLane) run(ctx context.Context, running *sync.WaitGroup) {
	defer running.Done()
	retry := orderedRetryMin
	for ctx.Err() == nil {
		l.unresolvedSince.CompareAndSwap(0, time.Now().UnixNano())
		err := l.pass(ctx)
		if consumerGone(err) {
			err = l.rebind(ctx)
		}
		if errors.Is(err, errOrderedStandby) {
			l.pinID = ""
			l.uncertainAck = 0
			retry = orderedRetryMin
			l.unresolvedSince.Store(0)
			_ = utils.Sleep(ctx, orderedStandbyPause)
			continue
		}
		if err == nil {
			l.unresolvedSince.Store(0)
			retry = orderedRetryMin
			continue
		}
		l.log.Warn("ordered lane pass failed", zap.Error(err), zap.Duration("retry_in", retry))
		_ = utils.Sleep(ctx, retry)
		retry = min(retry*2, orderedRetryMax)
	}
}

func verifyDataGeneration(ctx context.Context, js jsapi.JetStream, epoch int64) error {
	stream, err := js.Stream(ctx, DataStream.Name)
	if err != nil {
		return err
	}
	if stream.CachedInfo().Created.UnixNano() != epoch {
		return errors.New("bus: DATA stream replaced, reconcile partition offsets")
	}
	return nil
}

func (l *orderedLane) rebind(ctx context.Context) error {
	l.pinID = ""
	l.uncertainAck = 0
	if err := verifyDataGeneration(ctx, l.js, l.streamCreated); err != nil {
		return err
	}
	consumer, err := provisionOrdered(ctx, l.js, l.consumerConfig())
	if err != nil {
		return err
	}
	if err := verifyDataGeneration(ctx, l.js, l.streamCreated); err != nil {
		return err
	}
	l.bind(consumer)
	return nil
}

func (l *orderedLane) attach(ctx context.Context) error {
	consumer, err := provisionOrdered(ctx, l.js, l.consumerConfig())
	if err != nil {
		return err
	}
	l.bind(consumer)
	return nil
}

func (l *orderedLane) bind(consumer jsapi.Consumer) {
	l.pendingFetch = 0
	l.consumer = consumer
	l.bound = consumer.CachedInfo().Created
}

func (l *orderedLane) pass(ctx context.Context) error {
	if l.consumer == nil {
		return jsapi.ErrConsumerNotFound
	}
	started := time.Now()
	batch, err := l.fetch()
	if err != nil {
		return err
	}
	l.lastPull = started
	if len(batch) == 0 {
		return l.checkAck(ctx)
	}
	l.pinID = batch[len(batch)-1].wire.Headers().Get("Nats-Pin-Id")
	if err := l.resolve(ctx, batch); err != nil {
		l.release(batch)
		return err
	}
	return l.ack(ctx, batch[len(batch)-1])
}

func (l *orderedLane) resolve(ctx context.Context, batch []orderedDelivery) error {
	// Verification and application must finish before the pin can expire.
	work, cancel := context.WithTimeout(context.WithoutCancel(ctx), orderedPinnedTTL-orderedFetchWait)
	defer cancel()
	if err := l.verifyNothingEarlier(work, len(batch)); err != nil {
		return err
	}
	return l.deliver(work, batch)
}

func (l *orderedLane) fetch() ([]orderedDelivery, error) {
	fetched, err := l.consumer.Fetch(max(l.maxBatch, l.pendingFetch),
		jsapi.FetchMaxWait(orderedFetchWait), jsapi.FetchPriorityGroup(orderedPriorityGroup))
	if err != nil {
		return nil, err
	}
	var batch []orderedDelivery
	for wire := range fetched.Messages() {
		core := pullWireMessage(wire)
		msg, decodeErr := messageFromNATS(core)
		if decodeErr != nil {
			l.log.Warn("ordered delivery ignoring invalid metadata", zap.Uint64("sequence", jetStreamSequence(core)))
			core.Header = nil
			msg, _ = messageFromNATS(core)
		}
		releasePullEnvelope(core)
		batch = append(batch, orderedDelivery{wire: wire, msg: msg})
	}
	if errors.Is(fetched.Error(), jsapi.ErrPinIDMismatch) {
		l.release(batch)
		return nil, errOrderedStandby
	}
	if len(batch) == 0 {
		return nil, fetched.Error()
	}
	slices.SortStableFunc(batch, func(a, b orderedDelivery) int {
		return compareSequence(a.msg.StreamSequence(), b.msg.StreamSequence())
	})
	return batch, nil
}

func compareSequence(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// Pending beyond this batch means a peer or an earlier pass still holds older messages.
func (l *orderedLane) verifyNothingEarlier(ctx context.Context, held int) error {
	info, err := l.consumer.Info(ctx)
	if err != nil {
		return err
	}
	if !l.bound.Equal(info.Created) {
		return jsapi.ErrConsumerDeleted
	}
	// A smaller replacement worker must take the entire outstanding batch before AckAll.
	l.pendingFetch = info.NumAckPending
	if info.NumAckPending != held {
		return errOrderedUnresolved
	}
	l.pendingFetch = 0
	return nil
}

func (l *orderedLane) deliver(ctx context.Context, batch []orderedDelivery) (err error) {
	messages := make([]*Message, len(batch))
	for i, delivery := range batch {
		messages[i] = delivery.msg
	}
	txn := l.app.StartTransaction(l.txnName)
	defer txn.End()
	acceptMetadataTraceHeaders(txn, messages[0].Metadata)
	addMessagingTransactionAttributes(txn, messagingAttributes{operation: "process", destination: l.subject})
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("handler panic: %v", r)
		}
		if err != nil {
			monitor.NoticeError(txn, err)
		}
	}()
	handlerCtx := newrelic.NewContext(ctx, txn)
	return l.handle(handlerCtx, OrderedBatch{Subject: l.subject, StreamCreated: l.streamCreated, Messages: messages})
}

func (l *orderedLane) ack(ctx context.Context, last orderedDelivery) error {
	ackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), pullProvisionTimeout)
	defer cancel()
	err := last.wire.DoubleAck(ackCtx)
	l.uncertainAck = 0
	if err != nil {
		l.uncertainAck = last.msg.StreamSequence()
	}
	return err
}

func (l *orderedLane) checkAck(ctx context.Context) error {
	if l.uncertainAck == 0 {
		return nil
	}
	info, err := l.consumer.Info(ctx)
	if err != nil {
		return err
	}
	if !info.Created.Equal(l.bound) {
		return jsapi.ErrConsumerDeleted
	}
	if info.AckFloor.Stream < l.uncertainAck {
		return errOrderedUnresolved
	}
	l.uncertainAck = 0
	return nil
}

func (l *orderedLane) release(batch []orderedDelivery) {
	for _, delivery := range batch {
		if err := delivery.wire.NakWithDelay(orderedNakDelay); err != nil {
			l.log.Warn("ordered lane nak failed", zap.Error(err))
		}
	}
}

func (l *orderedLane) stuck() bool {
	since := l.unresolvedSince.Load()
	return since != 0 && time.Since(time.Unix(0, since)) >= laneUnhealthyAfter
}
