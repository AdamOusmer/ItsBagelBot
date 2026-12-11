// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package session

import (
	"encoding/json"
	"time"

	"go.laravel.com/web"
)

const (
	Key              = "bagel"
	CursorCookie     = "bagel_cursor"
	DeletedCookie    = "bagel_account_deleted"
	TTL              = 7 * 24 * time.Hour
	ImpersonationTTL = time.Hour
)

type Role string

const RoleStreamer Role = "streamer"

type Session struct {
	UserID            string   `json:"user_id"`
	Login             string   `json:"login"`
	DisplayName       string   `json:"display_name"`
	Role              Role     `json:"role"`
	SID               string   `json:"sid"`
	IssuedAt          int64    `json:"iat"`
	ExpiresAt         int64    `json:"expires_at"`
	ImpersonatorID    string   `json:"impersonator_id,omitempty"`
	ImpersonatorLogin string   `json:"impersonator_login,omitempty"`
	DelegateOf        string   `json:"delegate_of,omitempty"`
	DelegateLogin     string   `json:"delegate_login,omitempty"`
	Sections          []string `json:"sections,omitempty"`
	Scopes            []string `json:"scopes,omitempty"`
}

func Current(r *web.Request) *Session {
	if !r.HasSession() {
		return nil
	}
	s, ok := r.Session().Value[Session](Key)
	if !ok || !s.live(time.Now()) {
		return nil
	}
	return &s
}

func (s Session) live(now time.Time) bool {
	return s.UserID != "" && s.ExpiresAt > now.Unix()
}

func HoldsData(payload []byte) bool {
	var stored struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if json.Unmarshal(payload, &stored) != nil {
		return true
	}
	return len(stored.Data) > 0
}

func Put(r *web.Request, s Session) {
	r.Session().Put(Key, s)
}

func Clear(r *web.Request) {
	r.Session().Forget(Key)
}

func (s *Session) EffectiveID() string {
	if s.DelegateOf != "" {
		return s.DelegateOf
	}
	return s.UserID
}

func HasOwnerAccess(s *Session) bool {
	return s != nil && s.DelegateOf == ""
}

func IsSelfSignIn(s *Session) bool {
	return HasOwnerAccess(s) && s.ImpersonatorID == ""
}

func (s *Session) Impersonating() bool { return s.ImpersonatorID != "" }

func New(identity Session, ttl time.Duration) Session {
	now := time.Now()
	identity.IssuedAt = now.Unix()
	identity.ExpiresAt = now.Add(ttl).Unix()
	return identity
}

// Regenerate on sign-in so a planted session id cannot carry over.
func Start(r *web.Request, s Session) {
	r.Session().Regenerate()
	Put(r, s)
}
