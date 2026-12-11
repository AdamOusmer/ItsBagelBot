// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

func TestProbesAnswerAnyHostWhilePagesRequireTheAppHost(t *testing.T) {
	cases := []struct {
		name, path, host string
		status           int
	}{
		{name: "liveness by pod address", path: "/healthz", host: "10.42.1.7", status: http.StatusOK},
		{name: "readiness by pod address", path: "/readyz", host: "10.42.1.7", status: http.StatusOK},
		{name: "page on a foreign host", path: "/login", host: "evil.example", status: http.StatusBadRequest},
		{name: "page on the app host", path: "/login", host: "admin.example.test", status: http.StatusOK},
	}
	client := admintests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "https://admin.example.test"}))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client.WithoutRedirects().WithHeader("X-Forwarded-Host", tc.host).Get(tc.path).AssertStatus(tc.status)
		})
	}
}
