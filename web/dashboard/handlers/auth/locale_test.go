// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

func TestSignInWithDifferentDeviceLocale(t *testing.T) {
	for _, tc := range []struct {
		name   string
		signup bool
		writes int
	}{
		{"returning account", false, 0},
		{"first sign-in", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn := bustest.NATS(t)
			replies := consoletest.NewReplies(conn)
			replies.Answer(t, "rpc.dashboard.state_get", `{"locale":"it"}`)
			replies.Answer(t, "rpc.dashboard.locale_set", `{"ok":true}`)
			client := rpc.NewClient(conn)
			svc := &services.Services{RPC: client, Log: zap.NewNop(), Fabric: fabric.New(16, "invalidate", client, fabric.DashboardScopes())}
			svc.Config.Subjects.Dashboard = "rpc.dashboard"
			req := httptest.NewRequest(http.MethodGet, "/auth/callback", nil)
			req.AddCookie(&http.Cookie{Name: kit.LocaleCookie, Value: "en"})
			seeded := seedCookies(web.NewRequest(req), svc, "123", tc.signup)
			if got := len(replies.Seen("rpc.dashboard.locale_set")); got != tc.writes {
				t.Fatalf("locale writes = %d, want %d", got, tc.writes)
			}
			if tc.signup {
				return
			}
			if len(seeded) != 1 || seeded[0].Value != "it" {
				t.Fatalf("expected Italian cookie, got %v", seeded)
			}
		})
	}
}
