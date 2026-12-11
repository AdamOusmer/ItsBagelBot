// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package impersonation_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"ItsBagelBot/web/dashboard/platform/impersonation"
)

var now = time.Unix(1_800_000_000, 0)

func keys(t *testing.T) (ed25519.PrivateKey, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return priv, base64.StdEncoding.EncodeToString(der)
}

func valid() impersonation.Payload {
	return impersonation.Payload{
		Iss: impersonation.Issuer, Aud: impersonation.Audience, JTI: "j1", Sub: "42", Login: "bagel",
		DisplayName: "Bagel", ByID: "1", ByLogin: "staff", Iat: now.Unix(), Exp: now.Add(5 * time.Minute).Unix(),
	}
}

func sign(t *testing.T, key ed25519.PrivateKey, payload impersonation.Payload) string {
	t.Helper()
	raw, _ := json.Marshal(payload)
	body := base64.RawURLEncoding.EncodeToString(raw)
	return body + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(key, []byte(body)))
}

func TestVerify(t *testing.T) {
	priv, pub := keys(t)
	otherPriv, _ := keys(t)
	mutate := func(edit func(*impersonation.Payload)) impersonation.Payload {
		p := valid()
		edit(&p)
		return p
	}
	cases := []struct {
		name  string
		token string
		pub   string
		now   time.Time
		ok    bool
	}{
		{"valid", sign(t, priv, valid()), pub, now, true},
		{"wrong key", sign(t, otherPriv, valid()), pub, now, false},
		{"wrong issuer", sign(t, priv, mutate(func(p *impersonation.Payload) { p.Iss = "x" })), pub, now, false},
		{"wrong audience", sign(t, priv, mutate(func(p *impersonation.Payload) { p.Aud = "x" })), pub, now, false},
		{"missing jti", sign(t, priv, mutate(func(p *impersonation.Payload) { p.JTI = "" })), pub, now, false},
		{"missing actor login", sign(t, priv, mutate(func(p *impersonation.Payload) { p.ByLogin = "" })), pub, now, false},
		{"ttl over five minutes", sign(t, priv, mutate(func(p *impersonation.Payload) { p.Exp = p.Iat + 301 })), pub, now, false},
		{"expiry before issue", sign(t, priv, mutate(func(p *impersonation.Payload) { p.Exp = p.Iat })), pub, now, false},
		{"issued in the future", sign(t, priv, valid()), pub, now.Add(-time.Minute), false},
		{"issued within the skew", sign(t, priv, valid()), pub, now.Add(-30 * time.Second), true},
		{"expired", sign(t, priv, valid()), pub, now.Add(6 * time.Minute), false},
		{"no dot", "abc", pub, now, false},
		{"two dots", "a.b.c", pub, now, false},
		{"bad key", sign(t, priv, valid()), "%%%", now, false},
		{"empty", "", pub, now, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := impersonation.Verify(c.token, c.pub, c.now) != nil; got != c.ok {
				t.Fatalf("Verify ok = %v, want %v", got, c.ok)
			}
		})
	}
}
