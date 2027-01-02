// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview_test

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.uber.org/zap"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/overview"
	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

func delegateRig(t *testing.T) *tests.Rig {
	t.Helper()
	owner := consoletest.UniqueID()
	g := tests.NewRig(t, func(s *session.Session) {
		s.DelegateOf, s.DelegateLogin, s.Sections = owner, "owner", []string{"commands"}
	})
	g.AnswerState(t, `{"status":"free","active":true}`)
	return g
}

func TestDelegatesCannotOpenTheLiveStreams(t *testing.T) {
	g := delegateRig(t)
	g.Client.Get("/events").AssertUnauthorized()
	g.Client.Get("/overview/stream").AssertRedirect("/commands")
}

func liveClient(t *testing.T, revocations *session.Revocations, owner session.Session) *laraveltest.Client {
	t.Helper()
	svc := &services.Services{RPC: rpc.NewClient(nil), Fabric: fabric.New(8, "", nil, fabric.DashboardScopes()), Log: zap.NewNop(), Revocations: revocations}
	client := laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{Web: func(r *routing.Router, _ *config.Config) {
			untimed := r.Timeout(0)
			overview.RegisterLive(untimed, svc)
			overview.RegisterAPI(untimed, svc)
		}},
		Services: func(*config.Env, *laravel.App) any { return svc },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "CACHE_STORE": "memory"}))
	return client.WithSession(map[string]any{session.Key: owner})
}

type streamCase struct {
	path     string
	revokeAt time.Duration
	want     time.Duration
}

func requireStreamLength(t *testing.T, c streamCase) {
	t.Helper()
	revocations := consoletest.OfflineRevocations(t)
	owner := session.Session{UserID: consoletest.UniqueID(), ExpiresAt: time.Now().Add(session.TTL).Unix()}
	if c.revokeAt > 0 {
		time.AfterFunc(c.revokeAt, func() { revocations.RevokeAll(t.Context(), owner.UserID, session.TTL) })
	}
	client := liveClient(t, revocations, owner).WithContext(func(ctx context.Context) context.Context {
		ctx, cancel := context.WithTimeout(ctx, time.Hour)
		t.Cleanup(cancel)
		return ctx
	})
	opened := time.Now()
	body := client.Get(c.path).AssertOK().Body
	if lasted := time.Since(opened); lasted != c.want {
		t.Errorf("the stream lasted %s, want %s", lasted, c.want)
	}
	if !strings.HasPrefix(body, "event: ready\n") {
		t.Errorf("the stream did not start with ready: %q", body)
	}
	client.AssertNothingReported()
}

func TestLiveStreamsCloseAfterFiveMinutesOrWithTheirSession(t *testing.T) {
	for name, c := range map[string]streamCase{
		"events":                       {"/events", 0, 5 * time.Minute},
		"overview":                     {"/overview/stream", 0, 5 * time.Minute},
		"events of an ended session":   {"/events", 61 * time.Second, 65 * time.Second},
		"overview of an ended session": {"/overview/stream", 61 * time.Second, 65 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { requireStreamLength(t, c) })
		})
	}
}

func TestDelegateLandsOnTheirFirstSection(t *testing.T) {
	delegateRig(t).Client.Get("/").AssertRedirect("/commands")
}

func TestAccessPageRedirectsToSettings(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Client.Get("/access").AssertRedirect("/settings")
}
