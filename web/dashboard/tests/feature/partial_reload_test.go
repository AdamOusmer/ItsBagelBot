// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"testing"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"

	"ItsBagelBot/web/dashboard/tests"
)

type reloadCase struct {
	name    string
	path    string
	state   string
	reload  string
	subject func(g *tests.Rig) string
	full    int
	partial int
}

func notificationsList(g *tests.Rig) string { return g.Svc.Config.Subjects.Notifications + ".list" }

var reloadCases = []reloadCase{
	{
		name: "billing prizes", path: "/billing", state: `{"status":"free","active":true}`, reload: "prizes",
		subject: func(*tests.Rig) string { return "rpc.transactions.giveaways.mine" }, full: 1, partial: 1,
	},
	{
		name: "billing bell skips prizes", path: "/billing", state: `{"status":"free","active":true}`, reload: "bell",
		subject: func(*tests.Rig) string { return "rpc.transactions.giveaways.mine" }, full: 1, partial: 0,
	},
	{
		name: "settings devices", path: "/settings", state: `{"status":"free","active":true}`, reload: "deviceGrants",
		subject: func(g *tests.Rig) string { return g.Svc.Config.Subjects.DashboardDevice + ".list" }, full: 1, partial: 1,
	},
	{
		name: "settings bell skips devices", path: "/settings", state: `{"status":"free","active":true}`, reload: "bell",
		subject: func(g *tests.Rig) string { return g.Svc.Config.Subjects.DashboardDevice + ".list" }, full: 1, partial: 0,
	},
	{
		name: "settings bell skips shared nav", path: "/settings", state: `{"status":"free","active":true}`, reload: "bell",
		subject: func(g *tests.Rig) string { return g.Svc.Config.Subjects.Delegation + ".access" }, full: 1, partial: 0,
	},
	{
		name: "bell reads notifications once", path: "/billing", state: `{"status":"free","active":true}`, reload: "bell",
		subject: notificationsList, full: 0, partial: 1,
	},
	{
		name: "giveaways bell skips live rounds", path: "/giveaways", state: `{"status":"free","active":true}`, reload: "bell",
		subject: func(*tests.Rig) string { return drawrpc.GiveawayPrefix + "." + drawrpc.VerbGiveawayLive }, full: 1, partial: 0,
	},
	{
		name: "giveaways live rounds", path: "/giveaways", state: `{"status":"free","active":true}`, reload: "live",
		subject: func(*tests.Rig) string { return drawrpc.GiveawayPrefix + "." + drawrpc.VerbGiveawayLive }, full: 1, partial: 1,
	},
	{
		name: "flows bell skips summaries", path: "/flows", state: `{"status":"paid","active":true}`, reload: "bell",
		subject: func(g *tests.Rig) string { return g.Svc.Config.Subjects.Modules + ".automation.summaries" }, full: 1, partial: 0,
	},
	{
		name: "flows summaries", path: "/flows", state: `{"status":"paid","active":true}`, reload: "flows",
		subject: func(g *tests.Rig) string { return g.Svc.Config.Subjects.Modules + ".automation.summaries" }, full: 1, partial: 1,
	},
	{
		name: "overlays bell skips list", path: "/overlays/hub", state: `{"status":"free","active":true}`, reload: "bell",
		subject: func(g *tests.Rig) string { return g.Svc.Config.Subjects.Overlays + ".overlay.list" }, full: 1, partial: 0,
	},
	{
		name: "overlays list", path: "/overlays/hub", state: `{"status":"free","active":true}`, reload: "overlays",
		subject: func(g *tests.Rig) string { return g.Svc.Config.Subjects.Overlays + ".overlay.list" }, full: 1, partial: 1,
	},
}

func TestPartialReloadsRunOnlyTheReadsTheirPropsNeed(t *testing.T) {
	for _, c := range reloadCases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, c.state)
			subject := c.subject(g)
			g.Answer(t, subject, `{}`)
			page := g.Client.Get(c.path).AssertOK()
			if got := len(g.Seen(subject)); got != c.full {
				t.Fatalf("full render read %s %d times, want %d", subject, got, c.full)
			}
			g.Svc.Fabric.Cache.Clear()
			page.ReloadOnly(c.reload)
			if got := len(g.Seen(subject)) - c.full; got != c.partial {
				t.Fatalf("reload of %s read %s %d times, want %d", c.reload, subject, got, c.partial)
			}
		})
	}
}
