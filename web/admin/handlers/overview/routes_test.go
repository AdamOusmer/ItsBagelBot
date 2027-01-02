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

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/admin/handlers/overview"
	"ItsBagelBot/web/admin/services"
	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/session"
)

func staffClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	svc := &services.Services{Fabric: fabric.New(8, "", nil, nil), Revocations: consoletest.OfflineRevocations(t)}
	client := laraveltest.New(t, laravel.Options{
		Routes:   laravel.Routes{Web: func(r *routing.Router, _ *config.Config) { overview.RegisterAPI(r.Timeout(0), svc) }},
		Services: func(*config.Env, *laravel.App) any { return svc },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "CACHE_STORE": "memory"}))
	staff := session.Session{UserID: consoletest.UniqueID(), ExpiresAt: time.Now().Add(session.TTL).Unix()}
	access := fabric.Key[usersrpc.AuthReply]{Prefix: "auth", Policy: fabric.PolicyAdminRead}
	fabric.Commit(svc.Fabric, access, staff.UserID, usersrpc.AuthReply{Admin: true})
	return client.WithSession(map[string]any{session.Key: staff})
}

func TestUserUpdatesCloseAfterFiveMinutes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := staffClient(t).WithContext(func(ctx context.Context) context.Context {
			ctx, cancel := context.WithTimeout(ctx, time.Hour)
			t.Cleanup(cancel)
			return ctx
		})
		opened := time.Now()
		body := client.Get("/overview/updates").AssertOK().Body
		if lasted := time.Since(opened); lasted != 5*time.Minute {
			t.Errorf("the updates lasted %s, want 5m", lasted)
		}
		if !strings.HasPrefix(body, "event: ready\n") {
			t.Errorf("the updates did not start with ready: %q", body)
		}
		client.AssertNothingReported()
	})
}
