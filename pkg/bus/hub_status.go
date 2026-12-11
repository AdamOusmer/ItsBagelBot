// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"slices"
	"time"

	"github.com/nats-io/nats.go"
	jsapi "github.com/nats-io/nats.go/jetstream"
	"go.uber.org/zap"
)

const (
	statusCallTimeout = 1500 * time.Millisecond
	statusFetchWait   = time.Second
	statusReadTimeout = 2 * time.Second
)

type StatusMessage struct {
	Subject string
	Data    []byte
	At      time.Time
}

type StatusSubscription struct{ sub *nats.Subscription }

func (s *StatusSubscription) Stop() { _ = s.sub.Unsubscribe() }

func (s *StatusSubscription) Active() bool { return s.sub.IsValid() }

func (h *Hub) SubscribeStatus(prefix string, handle func(StatusMessage)) (*StatusSubscription, error) {
	sub, err := h.nc.Subscribe(prefix+".>", func(msg *nats.Msg) {
		handle(StatusMessage{Subject: msg.Subject, Data: slices.Clone(msg.Data), At: time.Now()})
	})
	if err != nil {
		return nil, err
	}
	return &StatusSubscription{sub: sub}, nil
}

func (h *Hub) FlushStatus(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, statusCallTimeout)
	defer cancel()
	return h.nc.FlushWithContext(ctx)
}

func (h *Hub) statusReplayConsumer(ctx context.Context, filter string, since time.Time) (jsapi.Stream, jsapi.Consumer, error) {
	ctx, cancel := context.WithTimeout(ctx, statusCallTimeout)
	defer cancel()
	name, err := h.js.StreamNameBySubject(ctx, filter)
	if err != nil {
		return nil, nil, err
	}
	stream, err := h.js.Stream(ctx, name)
	if err != nil {
		return nil, nil, err
	}
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jsapi.ConsumerConfig{
		FilterSubjects: []string{filter},
		DeliverPolicy:  jsapi.DeliverByStartTimePolicy,
		OptStartTime:   &since,
		AckPolicy:      jsapi.AckNonePolicy,
		MemoryStorage:  true,
		Replicas:       1,
	})
	return stream, consumer, err
}

func dropReplayConsumer(stream jsapi.Stream, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), statusCallTimeout)
	defer cancel()
	if err := stream.DeleteConsumer(ctx, name); err != nil {
		zap.L().Warn("admin event history consumer cleanup failed", zap.Error(err))
	}
}

func (h *Hub) ReplayStatus(ctx context.Context, prefix string, since time.Time) ([]StatusMessage, error) {
	stream, consumer, err := h.statusReplayConsumer(ctx, prefix+".>", since)
	if err != nil {
		return nil, err
	}
	defer dropReplayConsumer(stream, consumer.CachedInfo().Name)

	infoCtx, cancelInfo := context.WithTimeout(ctx, statusCallTimeout)
	defer cancelInfo()
	info, err := consumer.Info(infoCtx)
	if err != nil || info.NumPending == 0 {
		return nil, err
	}
	return readReplay(ctx, consumer, int(info.NumPending))
}

func readReplay(ctx context.Context, consumer jsapi.Consumer, pending int) ([]StatusMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, statusReadTimeout)
	defer cancel()
	batch, err := consumer.Fetch(pending, jsapi.FetchMaxWait(statusFetchWait))
	if err != nil {
		return nil, err
	}
	var replay []StatusMessage
	for {
		select {
		case msg, open := <-batch.Messages():
			if !open {
				return replay, batch.Error()
			}
			replay = append(replay, replayedStatus(msg))
		case <-ctx.Done():
			return replay, ctx.Err()
		}
	}
}

func replayedStatus(msg jsapi.Msg) StatusMessage {
	replayed := StatusMessage{Subject: msg.Subject(), Data: slices.Clone(msg.Data())}
	if meta, err := msg.Metadata(); err == nil {
		replayed.At = meta.Timestamp
	}
	return replayed
}
