// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package urchin_test

import (
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/engine"
	"ItsBagelBot/app/gossip/internal/provider"
	"ItsBagelBot/app/gossip/internal/providers/urchin"
	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestTagsRPCAdmitsOneProviderBurstIntoOneBatch(t *testing.T) {
	const burst = 8
	recorder := &batchRecorder{players: make(map[string][]batchTag)}
	accounts := make([]string, burst)
	for i := range accounts {
		accounts[i] = canonicalTestUUID(i + 1)
		recorder.players[accounts[i]] = []batchTag{{TagType: "test"}}
	}
	cfg := urchin.Config{APIKey: "test-key", BaseURL: providertest.Upstream(t, recorder.stubs(t)), BatchWindow: 200 * time.Millisecond}
	p := urchin.New(cfg, providertest.Deps(providertest.NewMemStore()))
	nc := testnats.Connect(t)
	wiring := bus.RPCWiring{NC: nc, Log: zap.NewNop(), Queue: "gossip-rpc"}
	require.NoError(t, engine.Serve(wiring, "rpc.gossip", []provider.Provider{p}))
	inbox := nats.NewInbox()
	replies, err := nc.SubscribeSync(inbox)
	require.NoError(t, err)
	for _, account := range accounts {
		body, err := codec.Marshal(gossiprpc.Request{Account: account, IsPremium: true})
		require.NoError(t, err)
		require.NoError(t, nc.PublishRequest("rpc.gossip.urchin.tags", inbox, body))
	}
	for range burst {
		msg, err := replies.NextMsg(3 * time.Second)
		require.NoError(t, err)
		var reply gossiprpc.UrchinTagsReply
		require.NoError(t, codec.Unmarshal(msg.Data, &reply))
		require.Empty(t, reply.Error)
	}
	require.Equal(t, [][]string{accounts}, recorder.all())
}
