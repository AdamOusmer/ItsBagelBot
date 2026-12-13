// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package session

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

type LegacyAAD string

const (
	DashboardAAD LegacyAAD = "dashboard-session"
	AdminAAD     LegacyAAD = "admin-session"
)

const (
	legacyIVBytes   = 12
	legacyTagBytes  = 16
	legacyKeyBytes  = 32
	legacyClockSkew = 30 * time.Second
)

type legacyCookieKey struct{}

var (
	errSessionKeyMissing = errors.New("session: SESSION_KEY not set")
	errSessionKeyLength  = errors.New("session: SESSION_KEY must decode to 32 bytes")
)

func DecodeKey(b64 string) ([]byte, error) {
	trimmed := strings.TrimSpace(b64)
	if trimmed == "" {
		return nil, errSessionKeyMissing
	}
	raw, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		return nil, err
	}
	if len(raw) != legacyKeyBytes {
		return nil, errSessionKeyLength
	}
	return raw, nil
}

func decryptLegacyToken(value string, aad LegacyAAD, key []byte) ([]byte, bool) {
	if len(key) != legacyKeyBytes || value == "" {
		return nil, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(value, "="))
	if err != nil || len(raw) < legacyIVBytes+legacyTagBytes {
		return nil, false
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, false
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, false
	}
	plaintext, err := gcm.Open(nil, raw[:legacyIVBytes], raw[legacyIVBytes:], []byte(aad))
	return plaintext, err == nil
}

func OpenLegacy(value string, aad LegacyAAD, key []byte, now time.Time) (Session, bool) {
	plaintext, ok := decryptLegacyToken(value, aad, key)
	if !ok {
		return Session{}, false
	}
	var s Session
	if json.Unmarshal(plaintext, &s) != nil || !legacySessionValid(s, now) {
		return Session{}, false
	}
	return s, true
}

func legacySessionValid(s Session, now time.Time) bool {
	if s.UserID == "" || s.IssuedAt <= 0 {
		return false
	}
	if s.ExpiresAt <= s.IssuedAt {
		return false
	}
	nowUnix := now.Unix()
	if s.IssuedAt > nowUnix+int64(legacyClockSkew/time.Second) {
		return false
	}
	if nowUnix > s.ExpiresAt {
		return false
	}
	maxAge := TTL
	if s.ImpersonatorID != "" {
		maxAge = ImpersonationTTL
	}
	return nowUnix-s.IssuedAt <= int64(maxAge/time.Second)
}

func CaptureLegacyCookie() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		name := config.From(r).Session.Cookie
		c, err := r.Cookie(name)
		if err != nil || c.Value == "" {
			return next(r)
		}
		return next(r.WithContext(context.WithValue(r.Context(), legacyCookieKey{}, c.Value)))
	})
}

func HasLegacyCookie(r *web.Request) bool {
	raw, _ := r.Context().Value(legacyCookieKey{}).(string)
	return raw != ""
}

func ConvertLegacySession(aad LegacyAAD, keyB64 func(*web.Request) string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if !r.HasSession() {
			return next(r)
		}
		r = r.WithContext(context.WithValue(r.Context(), decodedSessionKey{}, &decodedSession{}))
		raw, _ := r.Context().Value(legacyCookieKey{}).(string)
		if raw == "" || Current(r) != nil {
			return next(r)
		}
		key, err := DecodeKey(keyB64(r))
		if err != nil {
			return next(r)
		}
		if s, ok := OpenLegacy(raw, aad, key, time.Now()); ok {
			Put(r, s)
		}
		return next(r)
	})
}
