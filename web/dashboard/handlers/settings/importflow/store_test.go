// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importflow_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/handlers/settings/importflow"
	"ItsBagelBot/web/dashboard/services"
)

func TestCommitLeavesSettingsSavedDuringTheImport(t *testing.T) {
	nc := bustest.NATS(t)
	replies := consoletest.NewReplies(nc)
	replies.Answer(t, "modules.list", `{"modules":[
		{"name":"timers","is_enabled":true,"revision":4,"configs":{"timers":[{"id":"t-1","message":"hi"}]}},
		{"name":"triggers","is_enabled":true,"revision":7,"configs":{"rules":"yo => sup"}}]}`)
	replies.Answer(t, "modules.patch", `{"conflict":true,"rev":9}`)
	engine := importflow.Engine{Store: importflow.RPCStore{Svc: &services.Services{
		Config: services.Config{Subjects: services.Subjects{Modules: "modules"}},
		RPC:    rpc.NewClient(nc),
		Fabric: fabric.New(4, "", nil, fabric.DashboardScopes()),
		Log:    zap.NewNop(),
	}}}
	manifest := importer.Manifest{Timers: baseManifest().Timers, Triggers: triggerManifest().Triggers}

	res, err := engine.Commit(t.Context(), "streamer", importflow.CommitRequest{Source: "nightbot", Manifest: manifest})

	require.NoError(t, err)
	require.Equal(t, importer.Stats{}, res.Applied)
	require.Equal(t, []importer.FailedItem{
		{Kind: importer.FailedTimer, Name: "tick", Reason: importer.ReasonModule},
		{Kind: importer.FailedTrigger, Name: "bye", Reason: importer.ReasonModule},
		{Kind: importer.FailedTrigger, Name: "hello", Reason: importer.ReasonModule},
	}, res.Failed)

	revisions := map[string]int{}
	for _, body := range replies.Seen("modules.patch") {
		request := modulesrpc.DashboardRequest{ExpectedRev: new(int)}
		require.NoError(t, codec.Unmarshal([]byte(body), &request))
		revisions[request.Name] = *request.ExpectedRev
	}
	require.Equal(t, map[string]int{"timers": 4, "triggers": 7}, revisions)
}
