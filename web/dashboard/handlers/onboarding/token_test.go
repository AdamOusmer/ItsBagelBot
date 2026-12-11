// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding_test

import (
	"strings"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

const (
	tokenPath   = "/oauth/desktop/token"
	formType    = "application/x-www-form-urlencoded"
	goodRedir   = "http%3A%2F%2F127.0.0.1%3A51123%2Fcallback"
	goodVerif   = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	goodGrant   = "grant_type=authorization_code&client_id=itsbagelbot-desktop&code=abc123&code_verifier=" + goodVerif + "&redirect_uri=" + goodRedir
	invalidBody = `{"error":"invalid_request"}`
)

func TestTokenEndpointRefusals(t *testing.T) {
	client := tests.New(t)
	cases := []struct {
		name        string
		contentType string
		body        string
		status      int
		want        string
	}{
		{"json content type", "application/json", `{"grant_type":"authorization_code"}`, 400, invalidBody},
		{"oversized body", formType, goodGrant + "&pad=" + strings.Repeat("x", 5000), 400, invalidBody},
		{"wrong client", formType, strings.Replace(goodGrant, "itsbagelbot-desktop", "someone-else", 1), 400, `{"error":"invalid_client"}`},
		{"unsupported grant", formType, "grant_type=password&client_id=itsbagelbot-desktop", 400, `{"error":"unsupported_grant_type"}`},
		{"malformed verifier", formType, strings.Replace(goodGrant, goodVerif, "too-short", 1), 400, invalidBody},
	}
	for _, c := range cases {
		res := client.PostBody(tokenPath, c.contentType, []byte(c.body))
		if res.Status != c.status || strings.TrimSpace(res.Body) != c.want {
			t.Errorf("%s: %d %s, want %d %s", c.name, res.Status, res.Body, c.status, c.want)
		}
		if res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("Pragma") != "no-cache" {
			t.Errorf("%s: missing no-store headers: %v", c.name, res.Header)
		}
		if res.Header.Get("Set-Cookie") != "" {
			t.Errorf("%s: token endpoint set a cookie", c.name)
		}
	}
}

func TestTokenEndpointRateLimitsPerCode(t *testing.T) {
	client := tests.New(t)
	body := []byte(goodGrant)
	var last int
	var retry string
	for range 11 {
		res := client.PostBody(tokenPath, formType, body)
		last, retry = res.Status, res.Header.Get("Retry-After")
	}
	if last != 429 || retry == "" {
		t.Errorf("11th attempt: status %d retry-after %q, want 429 with Retry-After", last, retry)
	}
}
