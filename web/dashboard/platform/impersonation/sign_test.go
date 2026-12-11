// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package impersonation_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"testing"
	"time"

	"ItsBagelBot/web/dashboard/platform/impersonation"
)

func TestSignVerifies(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	privDER, _ := x509.MarshalPKCS8PrivateKey(priv)
	pubDER, _ := x509.MarshalPKIXPublicKey(pub)
	privB64 := base64.StdEncoding.EncodeToString(privDER)
	pubB64 := base64.StdEncoding.EncodeToString(pubDER)
	claims := impersonation.Claims{Sub: "42", Login: "bagel", DisplayName: "Bagel", ByID: "1", ByLogin: "staff"}

	token, err := impersonation.Sign(claims, privB64, now)
	if err != nil {
		t.Fatal(err)
	}
	payload := impersonation.Verify(token, pubB64, now)
	if payload == nil || [2]string{payload.Sub, payload.ByID} != [2]string{"42", "1"} {
		t.Fatalf("payload = %+v", payload)
	}
	if impersonation.Verify(token, pubB64, now.Add(6*time.Minute)) != nil {
		t.Fatal("expired token verified")
	}
	if _, err := impersonation.Sign(claims, "", now); err == nil {
		t.Fatal("missing key signed")
	}
}
