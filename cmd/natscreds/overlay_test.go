// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/pkg/codec"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
)

func overlayBroker(t *testing.T, h *harness) string {
	t.Helper()
	preload, err := os.ReadFile(h.cfg.PreloadPath)
	require.NoError(t, err)
	conf := fmt.Sprintf("listen: 127.0.0.1:-1\noperator: %q\nsystem_account: %q\nresolver: MEMORY\n%s", h.cfg.OperatorJWTPath, h.keys(t).Accounts["SYS"], preload)
	file := filepath.Join(t.TempDir(), "operator.conf")
	require.NoError(t, os.WriteFile(file, []byte(conf), 0600))
	opts, err := server.ProcessConfigFile(file)
	require.NoError(t, err)
	srv, err := server.NewServer(opts)
	require.NoError(t, err)
	go srv.Start()
	t.Cleanup(srv.Shutdown)
	require.True(t, srv.ReadyForConnections(3*time.Second))
	return srv.ClientURL()
}

func developerFixture(t *testing.T) (*harness, <-chan string) {
	t.Helper()
	h := newHarness(t, "")
	h.apply(t)
	url := overlayBroker(t, h)
	t.Setenv("NATS_RPC_URL", url)
	t.Setenv("NATS_CA_PEM", "")
	gateway := h.sourceClient(t, "controls-gateway")
	received := make(chan string, 8)
	_, err := gateway.Subscribe("dev.overlay.source.7.11", func(msg *nats.Msg) {
		received <- string(msg.Data)
		_ = msg.Respond([]byte(`{"sent":true}`))
	})
	require.NoError(t, err)
	require.NoError(t, gateway.Flush())
	return h, received
}

func (h *harness) sourceClient(t *testing.T, project string) *nats.Conn {
	t.Helper()
	nc, err := nats.Connect(os.Getenv("NATS_RPC_URL"), nats.UserJWTAndSeed(h.secret(project, "NATS_RPC_JWT"), h.secret(project, "NATS_RPC_NKEY_SEED")))
	require.NoError(t, err)
	t.Cleanup(nc.Close)
	return nc
}

func TestDeveloperOverlayCommands(t *testing.T) {
	h, received := developerFixture(t)
	before := h.store.setCalls
	data, err := os.ReadFile("../../overlays/protocol.json")
	require.NoError(t, err)
	var protocol struct {
		Commands []string `json:"commands"`
	}
	require.NoError(t, codec.Unmarshal(data, &protocol))
	require.NotEmpty(t, protocol.Commands)
	for _, cmd := range protocol.Commands {
		var result bytes.Buffer
		err = runOverlay([]string{"overlay", cmd, "7", "11"}, h.store, &result)
		require.NoError(t, err)
		require.JSONEq(t, `{"command":"`+cmd+`"}`, <-received)
		require.Equal(t, "Sent "+cmd+" to connected overlay 11 for Twitch user 7.\n", result.String())
	}
	err = runOverlay(strings.Fields("overlay test 7 12"), h.store, io.Discard)
	require.ErrorIs(t, err, nats.ErrNoResponders)
	require.Equal(t, before, h.store.setCalls)
}

func TestConsolesCannotSendOverlayCommands(t *testing.T) {
	h, _ := developerFixture(t)
	for _, project := range []string{"admin", "dashboard"} {
		nc := h.sourceClient(t, project)
		_, err := nc.Request("dev.overlay.source.7.11", []byte(`{"command":"test"}`), time.Second)
		require.ErrorIs(t, err, nats.ErrNoResponders)
	}
}

func TestOverlayRejectsInvalidInputBeforeSigning(t *testing.T) {
	for _, args := range []string{"overlay", "overlay reboot 7 11", "overlay test 7.* 11", "overlay test 7 0", "overlay test 07 11", "overlay test 7 11 extra", "unknown test 7 11"} {
		require.ErrorIs(t, runOverlay(strings.Fields(args), nil, io.Discard), overlayUsage)
	}
}
