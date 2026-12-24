// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package bus

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ItsBagelBot/pkg/env"
	"github.com/nats-io/nats.go"
	jsapi "github.com/nats-io/nats.go/jetstream"
	"go.uber.org/zap"
)

const (
	streamReplicas          = 1
	systemOutgressStorage   = nats.MemoryStorage
	defaultIngressPartition = "on"
)

func StagingStreams() []StreamSpec {
	specs := append([]StreamSpec{DataDeadLetterStream, IngressDeadLetterStream, OutgressStream, OutgressSystemStream, ChannelEventsStream}, dataStreams()...)
	for i := range specs {
		specs[i].MaxBytes = streamBytes(specs[i].MaxBytes)
	}
	return specs
}

func EnsureStagingStreams(ctx context.Context, url string, log *zap.Logger) error {
	if busURL(endpoint(url)) != url || JSDomain() != "hub" {
		return errors.New("staging requires the embedded hub")
	}
	if !IngressPartitionEnabled() || pullReplicas() != streamReplicas {
		return errors.New("staging requires partitioned ingress and one consumer replica")
	}
	return EnsureConsumerStreams(ctx, StreamSetup{URL: url, Specs: StagingStreams(), Group: env.Get("SESAME_CONSUMER_NAME", "worker"), Log: log})
}

func CheckStagingStreams(ctx context.Context, url string) error {
	nc, err := nats.Connect(url, nats.Timeout(time.Second), nats.NoReconnect())
	if err != nil {
		return err
	}
	defer nc.Close()
	js, err := jsapi.NewWithDomain(nc, "hub")
	if err != nil {
		return err
	}
	for _, spec := range StagingStreams() {
		stream, err := js.Stream(ctx, spec.Name)
		if err != nil {
			return fmt.Errorf("inspect %s: %w", spec.Name, err)
		}
		got, want := stream.CachedInfo().Config, streamConfig(spec)
		if got.Storage != want.Storage || !streamMatches(got, want) {
			return fmt.Errorf("stream %s has unexpected configuration", spec.Name)
		}
	}
	return nil
}

func streamBytes(n int64) int64 {
	if n <= 0 {
		return 4 << 20
	}
	return min(n, 4<<20)
}
