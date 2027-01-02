// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"strings"
	"testing"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"

	"github.com/stretchr/testify/require"
)

func fetchServices(t *testing.T) (*services.Services, *consoletest.Replies) {
	t.Helper()
	nc := bustest.NATS(t)
	client := rpc.NewClient(nc)
	return &services.Services{
		Config: services.Config{Subjects: services.Subjects{Commands: "commands", Gossip: "gossip"}},
		RPC:    client,
		Fabric: fabric.New(4, "", client, fabric.DashboardScopes()),
	}, consoletest.NewReplies(nc)
}

func TestTryingAWebRequestSendsAnActiveDefinition(t *testing.T) {
	svc, replies := fetchServices(t)
	subject := gossiprpc.Subject("gossip", "custom", "fetch")
	replies.Answer(t, subject, `{"status":"ok","values":["12"]}`)

	reply, err := svc.FetchRehearse(t.Context(), "42", services.FetchDefInput{Name: "forecast", URL: "https://api.example/now"})
	require.NoError(t, err)
	require.Equal(t, []string{"12"}, reply.Values)

	var sent gossiprpc.Request
	require.NoError(t, codec.Unmarshal([]byte(strings.Join(replies.Seen(subject), "")), &sent))
	require.True(t, sent.Def.IsActive)
}

func TestDeletingAStoredKeyNamesItByLabel(t *testing.T) {
	svc, replies := fetchServices(t)
	replies.Answer(t, "commands.fetch_delete", `{}`)

	require.NoError(t, svc.FetchKeyDelete(t.Context(), "42", "forecast"))
	sent := replies.Seen("commands.fetch_delete")
	require.Len(t, sent, 1)
	require.JSONEq(t, `{"user_id":"42","kind":"key","label":"forecast"}`, sent[0])
}
