// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"ItsBagelBot/web/laravel/platform/rpc"

	"ItsBagelBot/web/laravel-admin/services"
)

func newSecretsServices() *services.Services {
	return &services.Services{Config: services.Config{
		DBAdmin:      services.DBAdmin{User: "bagel_admin"},
		DopplerToken: func(string) string { return "" },
	}}
}

func TestSetCredentialRefusesBeforeAnyIO(t *testing.T) {
	cases := []struct {
		name    string
		service services.SecretService
		cred    services.DBCredential
		want    string
	}{
		{"bad user format", "users", services.DBCredential{User: "a b", Pass: strings.Repeat("x", 40)}, "database user must be 3-32"},
		{"admin user", "users", services.DBCredential{User: "bagel_admin", Pass: strings.Repeat("x", 40)}, "refusing to manage the admin database user"},
		{"wrong prefix", "users", services.DBCredential{User: "commands_svc_x", Pass: strings.Repeat("x", 40)}, "user must start with users_svc"},
		{"short password", "users", services.DBCredential{User: "users_svc_x", Pass: "short"}, "password must be 32-128 characters"},
	}
	for _, c := range cases {
		_, err := newSecretsServices().SetCredential(context.Background(), c.service, c.cred)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}

func TestRevokeCredentialRefusesTheAdminUser(t *testing.T) {
	_, err := newSecretsServices().RevokeCredential(context.Background(), "users", "bagel_admin")
	if err == nil || !strings.Contains(err.Error(), "refusing to manage the admin database user") {
		t.Fatalf("got %v", err)
	}
}

func TestRotateWithoutDopplerTokenFailsClosed(t *testing.T) {
	_, err := newSecretsServices().RotateCredential(context.Background(), "users")
	if err == nil || !strings.Contains(err.Error(), "no Doppler token configured") {
		t.Fatalf("got %v", err)
	}
}

func TestCredentialStatusesReportMissingTokens(t *testing.T) {
	statuses, err := newSecretsServices().CredentialStatuses(context.Background())
	if err != nil || len(statuses) != services.SecretServiceCount() {
		t.Fatalf("statuses %d err %v", len(statuses), err)
	}
	for _, status := range statuses {
		if status.CanReadDoppler || status.TokenSource != "missing" {
			t.Errorf("%s: %+v", status.ID, status)
		}
	}
}

func TestParseSecretService(t *testing.T) {
	cases := map[string]bool{"users": true, "notifications": true, "": false, "Users": false, "loyalty": false}
	for raw, want := range cases {
		if _, got := services.ParseSecretService(raw); got != want {
			t.Errorf("%q: got %v want %v", raw, got, want)
		}
	}
}

func TestDeployStatusMapsEveryFailureClass(t *testing.T) {
	_, unconfigured := newSecretsServices().DeployRun(context.Background(), "1")
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"missing app credentials", unconfigured, http.StatusServiceUnavailable},
		{"rpc not found", &rpc.Error{Message: "gone", Code: rpc.CodeNotFound}, http.StatusNotFound},
		{"rpc conflict", &rpc.Error{Message: "busy", Code: rpc.CodeConflict}, http.StatusConflict},
		{"unclassified", errors.New("boom"), http.StatusServiceUnavailable},
	}
	for _, c := range cases {
		if got := services.DeployStatus(c.err); got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
}

func TestApproveIsAlwaysRefused(t *testing.T) {
	_, err := newSecretsServices().DeployRunVerb(context.Background(), services.VerbApprove, "1")
	if got := services.DeployStatus(err); got != http.StatusConflict {
		t.Fatalf("status %d err %v", got, err)
	}
}
