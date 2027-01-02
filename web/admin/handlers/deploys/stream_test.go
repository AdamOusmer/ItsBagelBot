// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package deploys_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"

	"ItsBagelBot/internal/adminauth"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/admin/handlers/deploys"
	"ItsBagelBot/web/admin/services"
	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/session"
)

func releaseConfig(t *testing.T) services.Config {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	block := pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}
	return services.LoadConfig(config.NewEnv(map[string]string{
		"RELEASE_GITHUB_APP_ID":              "1",
		"RELEASE_GITHUB_APP_INSTALLATION_ID": "2",
		"RELEASE_GITHUB_APP_PRIVATE_KEY":     string(pem.EncodeToMemory(&block)),
		"RELEASE_GITHUB_OWNER":               "example",
		"RELEASE_GITHUB_REPO":                "source",
	}))
}

func answerRun(client *laraveltest.Client) {
	httpclienttest.New(client).PreventStrayRequests().
		Respond("/app/installations/2/access_tokens", httpclienttest.JSON(map[string]any{
			"token": "test", "expires_at": time.Now().Add(2 * time.Hour),
		})).
		Respond("/repos/example/source/actions/runs/8", httpclienttest.JSON(map[string]any{
			"id": 8, "path": ".github/workflows/release.yml", "event": "workflow_dispatch", "head_branch": "main",
			"display_title": "bump  by staff", "status": "in_progress", "updated_at": time.Now(),
		})).
		Respond("/repos/example/source/actions/runs/8/jobs*", httpclienttest.JSON(map[string]any{
			"total_count": 0, "jobs": []any{},
		}))
}

func ownerClient(t *testing.T, cfg services.Config) *laraveltest.Client {
	t.Helper()
	svc := &services.Services{Config: cfg, Fabric: fabric.New(8, "", nil, nil), Revocations: consoletest.OfflineRevocations(t)}
	client := laraveltest.New(t, laravel.Options{
		Routes:   laravel.Routes{Web: func(r *routing.Router, _ *config.Config) { deploys.RegisterPlain(r.Timeout(0), svc) }},
		Services: func(*config.Env, *laravel.App) any { return svc },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "CACHE_STORE": "memory"}))
	answerRun(client)
	owner := session.Session{UserID: consoletest.UniqueID(), ExpiresAt: time.Now().Add(session.TTL).Unix()}
	staff := fabric.Key[usersrpc.AuthReply]{Prefix: "auth", Policy: fabric.PolicyAdminRead}
	fabric.Commit(svc.Fabric, staff, owner.UserID, usersrpc.AuthReply{Admin: true, Role: string(adminauth.Owner)})
	return client.WithSession(map[string]any{session.Key: owner})
}

func requireRunStreamLength(t *testing.T, client *laraveltest.Client, want time.Duration) {
	t.Helper()
	opened := time.Now()
	body := client.Get("/deploys/8/stream").AssertOK().Body
	if lasted := time.Since(opened); lasted != want {
		t.Errorf("the stream lasted %s, want %s", lasted, want)
	}
	if !strings.HasPrefix(body, "event: run\n") {
		t.Errorf("the stream did not start with the run: %q", body)
	}
	client.AssertNothingReported()
}

func TestRunStreamClosesAfterFiveMinutes(t *testing.T) {
	cfg := releaseConfig(t)
	synctest.Test(t, func(t *testing.T) {
		client := ownerClient(t, cfg).WithContext(func(ctx context.Context) context.Context {
			ctx, cancel := context.WithTimeout(ctx, time.Hour)
			t.Cleanup(cancel)
			return ctx
		})
		requireRunStreamLength(t, client, 5*time.Minute)
	})
}
