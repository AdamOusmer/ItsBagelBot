// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package main

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/pkg/bus"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func stagingBroker(t *testing.T, dir string) (string, nats.JetStreamContext) {
	t.Helper()
	opts := brokerOptions()
	require.Equal(t, []any{"127.0.0.1", 4222, "hub", "/state"}, []any{opts.Host, opts.Port, opts.JetStreamDomain, opts.StoreDir})
	opts.Port, opts.StoreDir = -1, dir
	srv, err := server.NewServer(opts)
	require.NoError(t, err)
	srv.Start()
	t.Cleanup(func() { srv.Shutdown(); srv.WaitForShutdown() })
	require.True(t, srv.ReadyForConnections(5*time.Second))
	nc, err := nats.Connect(srv.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)
	js, err := nc.JetStream(nats.Domain("hub"))
	require.NoError(t, err)
	return srv.ClientURL(), js
}

func TestStagingStreamsSurviveServiceReconciliationAndRestart(t *testing.T) {
	for _, key := range []string{"NATS_JS_DOMAIN", "NATS_INGRESS_PARTITION", "NATS_HUB_URL", "NATS_LEAF_URL", "NATS_PULL_REPLICAS", "NATS_CA_PEM", "NATS_JWT", "NATS_NKEY_SEED", "SESAME_CONSUMER_NAME"} {
		t.Setenv(key, "")
	}
	dir := t.TempDir()
	for _, phase := range []string{"initial", "restart"} {
		t.Run(phase, func(t *testing.T) {
			url, js := stagingBroker(t, dir)
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			require.Error(t, bus.CheckStagingStreams(ctx, url))
			require.NoError(t, bus.EnsureStagingStreams(ctx, url, zap.NewNop()))
			assertServiceBootstrap(t, ctx, url)
			verifyStagingStreams(t, js)
			if phase == "initial" {
				for _, subject := range []string{"data.staging.test", "twitch.ingress.event.stream"} {
					_, err := js.Publish(subject, []byte("event"))
					require.NoError(t, err)
				}
				return
			}
			for name, want := range map[string]uint64{"DATA": 1, "TWITCH_INGRESS": 0} {
				info, err := js.StreamInfo(name)
				require.NoError(t, err)
				require.Equal(t, want, info.State.Msgs, name)
			}
		})
	}
}

func assertServiceBootstrap(t *testing.T, ctx context.Context, url string) {
	t.Helper()
	sesame := append(bus.IngressLaneSpecs(), bus.IngressDeadLetterStream, bus.TwitchIngressRetryStream)
	for _, specs := range [][]bus.StreamSpec{{bus.DataStream, bus.DataDeadLetterStream}, sesame} {
		require.NoError(t, bus.EnsureStreams(ctx, url, specs, zap.NewNop()))
	}
	require.NoError(t, bus.CheckStagingStreams(ctx, url))
	for _, spec := range []bus.StreamSpec{bus.TwitchIngressPremiumStream, bus.TwitchIngressStandardStream} {
		cfg := bus.PullLaneConsumerConfig("worker", spec.Subjects[0])
		require.True(t, cfg.MemoryStorage)
		require.Equal(t, 1, cfg.Replicas)
	}
}

func verifyStagingStreams(t *testing.T, js nats.JetStreamContext) {
	t.Helper()
	expected := map[string]nats.StorageType{
		"DATA": nats.FileStorage, "DATA_DEFERRALS": nats.FileStorage, "DATA_DLQ": nats.FileStorage, "INGRESS_DLQ": nats.FileStorage,
		"TWITCH_INGRESS": nats.MemoryStorage, "TWITCH_INGRESS_PREMIUM": nats.MemoryStorage, "TWITCH_INGRESS_STANDARD": nats.MemoryStorage,
		"TWITCH_INGRESS_RETRY": nats.MemoryStorage, "TWITCH_OUTGRESS": nats.MemoryStorage, "TWITCH_OUTGRESS_SYSTEM": nats.MemoryStorage,
		"CHANNEL_EVENTS": nats.MemoryStorage,
	}
	require.Len(t, bus.StagingStreams(), len(expected))
	for name, storage := range expected {
		info, err := js.StreamInfo(name)
		require.NoError(t, err)
		require.Equal(t, storage, info.Config.Storage, name)
		require.Equal(t, 1, info.Config.Replicas, name)
		require.Equal(t, int64(4<<20), info.Config.MaxBytes, name)
	}
}

func TestStagingRejectsExternalProvisioningAndInvalidShapes(t *testing.T) {
	for _, key := range []string{"NATS_HUB_URL", "NATS_LEAF_URL", "NATS_PULL_REPLICAS", "NATS_INGRESS_PARTITION", "NATS_JS_DOMAIN"} {
		t.Setenv(key, "")
	}
	for key, value := range map[string]string{"NATS_HUB_URL": "nats://127.0.0.1:4223", "NATS_LEAF_URL": "nats://127.0.0.1:4223", "NATS_PULL_REPLICAS": "3", "NATS_INGRESS_PARTITION": "off", "NATS_JS_DOMAIN": "other"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			require.ErrorContains(t, bus.EnsureStagingStreams(ctx, "nats://127.0.0.1:4222", zap.NewNop()), "staging requires")
		})
	}
}
