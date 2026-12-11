// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	jsapi "github.com/nats-io/nats.go/jetstream"
)

const (
	laneAliasBucket    = "admin_lanes"
	laneAliasStream    = "KV_" + laneAliasBucket
	lanePinDescription = "operator-pinned permanent lane (admin)"
)

type LaneConsumer struct {
	Stream, Name  string
	Filter        string
	AckPolicy     string
	Created       time.Time
	Durable       bool
	Push          bool
	PushBound     bool
	Delivered     uint64
	Pending       uint64
	Redelivered   int
	AckPending    int
	MaxAckPending int
	Waiting       int
	config        jsapi.ConsumerConfig
}

type LaneListing struct {
	Streams   int
	Failed    map[string]struct{}
	Consumers []LaneConsumer
}

var ackPolicyNames = map[jsapi.AckPolicy]string{
	jsapi.AckNonePolicy:        "none",
	jsapi.AckAllPolicy:         "all",
	jsapi.AckExplicitPolicy:    "explicit",
	jsapi.AckFlowControlPolicy: "flow_control",
}

func laneConsumerOf(stream string, info *jsapi.ConsumerInfo) LaneConsumer {
	cfg := info.Config
	return LaneConsumer{
		Stream:        stream,
		Name:          info.Name,
		Filter:        cmp.Or(cfg.FilterSubject, strings.Join(cfg.FilterSubjects, ", ")),
		AckPolicy:     cmp.Or(ackPolicyNames[cfg.AckPolicy], "explicit"),
		Created:       info.Created,
		Durable:       cfg.Durable != "",
		Push:          cfg.DeliverSubject != "",
		PushBound:     info.PushBound,
		Delivered:     info.Delivered.Consumer,
		Pending:       info.NumPending,
		Redelivered:   info.NumRedelivered,
		AckPending:    info.NumAckPending,
		MaxAckPending: cfg.MaxAckPending,
		Waiting:       info.NumWaiting,
		config:        cfg,
	}
}

type streamLanes struct {
	name      string
	consumers []LaneConsumer
	err       error
}

func (h *Hub) streamNames(ctx context.Context) ([]string, error) {
	lister := h.js.StreamNames(ctx)
	var names []string
	for name := range lister.Name() {
		names = append(names, name)
	}
	return names, lister.Err()
}

func (h *Hub) readStreamLanes(ctx context.Context, name string) streamLanes {
	read := streamLanes{name: name}
	stream, err := h.js.Stream(ctx, name)
	if err != nil {
		read.err = err
		return read
	}
	lister := stream.ListConsumers(ctx)
	for info := range lister.Info() {
		read.consumers = append(read.consumers, laneConsumerOf(name, info))
	}
	read.err = lister.Err()
	return read
}

func (h *Hub) ListLaneConsumers(ctx context.Context) (LaneListing, error) {
	names, err := h.streamNames(ctx)
	if err != nil {
		return LaneListing{}, err
	}
	reads := make([]streamLanes, len(names))
	var group sync.WaitGroup
	for i, name := range names {
		group.Go(func() { reads[i] = h.readStreamLanes(ctx, name) })
	}
	group.Wait()

	listing := LaneListing{Streams: len(names), Failed: map[string]struct{}{}}
	for _, read := range reads {
		if read.err != nil {
			listing.Failed[read.name] = struct{}{}
			continue
		}
		listing.Consumers = append(listing.Consumers, read.consumers...)
	}
	return listing, nil
}

func (h *Hub) LaneConsumer(ctx context.Context, stream, name string) (LaneConsumer, error) {
	consumer, err := h.js.Consumer(ctx, stream, name)
	if err != nil {
		return LaneConsumer{}, err
	}
	return laneConsumerOf(stream, consumer.CachedInfo()), nil
}

func (l LaneConsumer) Group() string {
	if l.Filter == "" {
		return l.Name
	}
	return cmp.Or(strings.TrimSuffix(l.Name, "_"+subjectToken(l.Filter)), l.Name)
}

func (h *Hub) PinLane(ctx context.Context, lane LaneConsumer) error {
	cfg := lane.config
	durable := "adminperm_" + subjectToken(cfg.FilterSubject)
	cfg.Name = durable
	cfg.Durable = durable
	cfg.InactiveThreshold = 0
	cfg.Description = lanePinDescription
	_, err := h.js.CreateOrUpdateConsumer(ctx, lane.Stream, cfg)
	return err
}

func (h *Hub) DeleteLaneConsumer(ctx context.Context, stream, name string) error {
	return h.js.DeleteConsumer(ctx, stream, name)
}

func (h *Hub) laneAliasStore(ctx context.Context) (jsapi.KeyValue, error) {
	h.aliasMu.Lock()
	defer h.aliasMu.Unlock()
	if h.aliases != nil {
		return h.aliases, nil
	}
	if err := h.ensureAliasBucket(ctx); err != nil {
		return nil, err
	}
	store, err := h.js.KeyValue(ctx, laneAliasBucket)
	if err != nil {
		return nil, err
	}
	h.aliases = store
	return store, nil
}

func (h *Hub) ensureAliasBucket(ctx context.Context) error {
	stream, err := h.js.Stream(ctx, laneAliasStream)
	if errors.Is(err, jsapi.ErrStreamNotFound) {
		_, err = h.js.CreateKeyValue(ctx, jsapi.KeyValueConfig{
			Bucket:      laneAliasBucket,
			History:     1,
			Replicas:    h.aliasReplicas,
			Description: "admin lane display aliases",
		})
		return err
	}
	if err != nil {
		return err
	}
	cfg := stream.CachedInfo().Config
	if cfg.Replicas == h.aliasReplicas {
		return nil
	}
	cfg.Replicas = h.aliasReplicas
	_, err = h.js.UpdateStream(ctx, cfg)
	return err
}

func (h *Hub) EnsureLaneAliasStore(ctx context.Context) error {
	_, err := h.laneAliasStore(ctx)
	return err
}

func (h *Hub) LaneAliases(ctx context.Context) (map[string]string, error) {
	store, err := h.laneAliasStore(ctx)
	if err != nil {
		return nil, err
	}
	watcher, err := store.WatchAll(ctx, jsapi.IgnoreDeletes())
	if err != nil {
		return nil, err
	}
	defer func() { _ = watcher.Stop() }()
	aliases := map[string]string{}
	for {
		select {
		case entry := <-watcher.Updates():
			if entry == nil {
				return aliases, nil
			}
			aliases[entry.Key()] = string(entry.Value())
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (h *Hub) SetLaneAlias(ctx context.Context, key, alias string) error {
	store, err := h.laneAliasStore(ctx)
	if err != nil {
		return err
	}
	if alias == "" {
		return store.Delete(ctx, key)
	}
	_, err = store.Put(ctx, key, []byte(alias))
	return err
}
