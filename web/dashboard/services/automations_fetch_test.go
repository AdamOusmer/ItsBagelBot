// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"

	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"

	"github.com/stretchr/testify/require"
)

func TestDeletingAStoredKeyNamesItByLabel(t *testing.T) {
	nc := bustest.NATS(t)
	client := rpc.NewClient(nc)
	svc := &services.Services{
		Config: services.Config{Subjects: services.Subjects{Commands: "commands"}},
		RPC:    client,
		Fabric: fabric.New(4, "", client, fabric.DashboardScopes()),
	}
	replies := consoletest.NewReplies(nc)
	replies.Answer(t, "commands.fetch_delete", `{}`)

	require.NoError(t, svc.FetchKeyDelete(t.Context(), "42", "forecast"))
	sent := replies.Seen("commands.fetch_delete")
	require.Len(t, sent, 1)
	require.JSONEq(t, `{"user_id":"42","kind":"key","label":"forecast"}`, sent[0])
}
