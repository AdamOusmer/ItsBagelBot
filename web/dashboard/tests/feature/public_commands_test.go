// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"testing"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

const commandsHost = "https://commands.itsbagelbot.com"

type commandsCase struct {
	name       string
	path       string
	hidden     bool
	loginDown  bool
	commandsUp bool
	status     int
	location   string
	cached     bool
	degraded   bool
}

var commandsCases = []commandsCase{
	{name: "a visible channel renders as a cacheable page", path: "/user/somechannel", commandsUp: true, status: 200, cached: true},
	{name: "a hidden channel 404s and is edge-cacheable", path: "/user/somechannel", hidden: true, commandsUp: true, status: 404, cached: true},
	{name: "an unreachable users service 404s without an edge outcome", path: "/user/somechannel", loginDown: true, commandsUp: true, status: 404},
	{name: "a degraded directory renders but is never edge-cached", path: "/user/somechannel", status: 200, degraded: true},
	{name: "an at-sign spelling renders", path: "/user/@somechannel", commandsUp: true, status: 200, cached: true},
	{name: "a mixed-case spelling redirects to the canonical url", path: "/user/SomeChannel", commandsUp: true, status: 308, location: "/user/somechannel"},
	{name: "a double at-sign spelling redirects to the canonical url", path: "/user/@@somechannel", commandsUp: true, status: 308, location: "/user/somechannel"},
}

func TestPublicCommandsPage(t *testing.T) {
	for _, c := range commandsCases {
		t.Run(c.name, func(t *testing.T) {
			client, conn := tests.NewWithNATS(t)
			svc := services.From(client.Context())
			replies := consoletest.NewReplies(conn)
			if !c.loginDown {
				replies.Answer(t, svc.Config.Subjects.Dashboard+".login_resolve", `{"user_id":"42","username":"somechannel"}`)
			}
			replies.Answer(t, svc.Config.Subjects.Dashboard+".state_get", tests.WithConsent(t, stateWith(c.hidden)))
			replies.Answer(t, svc.Config.Subjects.Projector+".modules.get", `{"user_id":"42","modules":[]}`)
			if c.commandsUp {
				replies.Answer(t, svc.Config.Subjects.Projector+".commands.get", `{"user_id":"42","commands":[{"name":"hello","response":"hi","is_active":true,"perm":"everyone"}]}`)
			}
			res := client.WithoutRedirects().Get(commandsHost + c.path)
			res.AssertStatus(c.status)
			if res.Header.Get("Location") != c.location {
				t.Errorf("location = %q, want %q", res.Header.Get("Location"), c.location)
			}
			if got := res.Header.Get("CDN-Cache-Control") != ""; got != c.cached {
				t.Errorf("edge cached = %t, want %t", got, c.cached)
			}
			if c.status == http.StatusOK {
				res.AssertViewIs("public.commands").AssertViewHas("Degraded", c.degraded)
			}
		})
	}
}

func stateWith(hidden bool) string {
	if hidden {
		return `{"status":"free","active":true,"commands_page_hidden":true}`
	}
	return `{"status":"free","active":true}`
}
