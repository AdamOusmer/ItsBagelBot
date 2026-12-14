// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package impersonation

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

const (
	Issuer      = "bagel-console-admin"
	Audience    = "bagel-console-dashboard"
	maxTTL      = 5 * time.Minute
	maxSkew     = 30 * time.Second
	JTIClaimTTL = 6 * time.Minute
)

type Payload struct {
	Iss         string `json:"iss"`
	Aud         string `json:"aud"`
	JTI         string `json:"jti"`
	Sub         string `json:"sub"`
	Login       string `json:"login"`
	DisplayName string `json:"display_name"`
	ByID        string `json:"by_id"`
	ByLogin     string `json:"by_login"`
	Iat         int64  `json:"iat"`
	Exp         int64  `json:"exp"`
}

func parsePublicKey(b64 string) (ed25519.PublicKey, error) {
	der, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("IMPERSONATION_PUBLIC_KEY must be an Ed25519 SPKI key")
	}
	return key, nil
}

func (p Payload) complete() bool {
	required := []string{p.JTI, p.Sub, p.ByID, p.Login, p.DisplayName, p.ByLogin}
	return !slices.Contains(required, "") && p.Iat > 0 && p.Exp > 0
}

func (p Payload) addressedHere() bool { return p.Iss == Issuer && p.Aud == Audience }

func (p Payload) lifetimeOK(now time.Time) bool {
	issued, expires := time.Unix(p.Iat, 0), time.Unix(p.Exp, 0)
	switch {
	case issued.After(now.Add(maxSkew)):
		return false
	case !expires.After(issued) || expires.Sub(issued) > maxTTL:
		return false
	}
	return !now.After(expires)
}

func (p Payload) validAt(now time.Time) bool {
	return p.addressedHere() && p.complete() && p.lifetimeOK(now)
}

func splitToken(token string) (body, signature string, ok bool) {
	body, signature, ok = strings.Cut(token, ".")
	if body == "" || strings.Contains(signature, ".") {
		return "", "", false
	}
	return body, signature, ok
}

func signedBy(publicKeyB64, body, signature string) bool {
	key, err := parsePublicKey(publicKeyB64)
	if err != nil {
		return false
	}
	sig, err := base64.RawURLEncoding.DecodeString(signature)
	return err == nil && ed25519.Verify(key, []byte(body), sig)
}

func Verify(token, publicKeyB64 string, now time.Time) *Payload {
	body, signature, ok := splitToken(token)
	if !ok || !signedBy(publicKeyB64, body, signature) {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return nil
	}
	var payload Payload
	if json.Unmarshal(raw, &payload) != nil || !payload.validAt(now) {
		return nil
	}
	return &payload
}
