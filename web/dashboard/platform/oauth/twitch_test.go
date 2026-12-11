// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth

import (
	"errors"
	"testing"
	"time"
)

func TestCheckClaimsRejectionsAreClaimsErrors(t *testing.T) {
	client := Client{ID: "client"}
	now := time.Unix(1000, 0)
	good := Claims{Sub: "1", Iss: issuer, Nonce: "n", Exp: now.Unix() + 60, Aud: "client"}
	if err := client.checkClaims(good, "n", now); err != nil {
		t.Fatalf("good claims rejected: %v", err)
	}
	for name, mutate := range map[string]func(*Claims){
		"issuer":   func(c *Claims) { c.Iss = "other" },
		"audience": func(c *Claims) { c.Aud = "other" },
		"nonce":    func(c *Claims) { c.Nonce = "x" },
		"expired":  func(c *Claims) { c.Exp = now.Unix() - 1 },
	} {
		claims := good
		mutate(&claims)
		if err := client.checkClaims(claims, "n", now); !errors.Is(err, ErrClaims) {
			t.Errorf("%s: got %v, want ErrClaims", name, err)
		}
	}
}

func TestUndecodableIDTokenIsProtocolError(t *testing.T) {
	for _, token := range []string{"", "a.b", "a.!!!.c", "a.bm90anNvbg.c"} {
		if _, err := (tokenResponse{IDToken: token}).claims(); !errors.Is(err, ErrProtocol) {
			t.Errorf("%q: got %v, want ErrProtocol", token, err)
		}
	}
}
