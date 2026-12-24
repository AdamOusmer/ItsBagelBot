// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package session

import (
	"encoding/json"
	"slices"
	"sync"
	"time"

	"go.laravel.com/inertia"
	laravelsession "go.laravel.com/session"
	"go.laravel.com/web"
)

const (
	// Use Put or Clear for changes to Key that keep the framework session ID.
	Key              = "bagel"
	DeletedCookie    = "bagel_account_deleted"
	TTL              = 7 * 24 * time.Hour
	ImpersonationTTL = time.Hour
	StreamLifetime   = 5 * time.Minute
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

type decodedSessionKey struct{}

type decodedSession struct {
	mu     sync.Mutex
	source *laravelsession.Session
	id     string
	value  Session
}

func (d *decodedSession) read(source *laravelsession.Session) Session {
	d.mu.Lock()
	defer d.mu.Unlock()
	id := source.ID()
	if d.source != source || d.id != id {
		d.value, _ = source.Value[Session](Key)
		d.source, d.id = source, id
	}
	return d.value
}

func Current(r *web.Request) *Session {
	if !r.HasSession() {
		return nil
	}
	s := currentValue(r)
	if !s.live(time.Now()) {
		return nil
	}
	return &s
}

func AccountID(r *web.Request) string {
	if current := Current(r); current != nil {
		return current.UserID
	}
	return ""
}

func currentValue(r *web.Request) Session {
	decoded, _ := r.Context().Value(decodedSessionKey{}).(*decodedSession)
	if decoded == nil {
		s, _ := r.Session().Value[Session](Key)
		return s
	}
	s := decoded.read(r.Session())
	s.Sections = slices.Clone(s.Sections)
	s.Scopes = slices.Clone(s.Scopes)
	return s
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
	writeIdentity(r, func(source *laravelsession.Session) {
		source.Put(Key, s)
	})
}

func Clear(r *web.Request) {
	writeIdentity(r, func(source *laravelsession.Session) {
		source.Forget(Key)
	})
}

func writeIdentity(r *web.Request, write func(*laravelsession.Session)) {
	if decoded, ok := r.Context().Value(decodedSessionKey{}).(*decodedSession); ok {
		decoded.mu.Lock()
		defer decoded.mu.Unlock()
		decoded.source = nil
	}
	write(r.Session())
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
	inertia.ClearHistory(r)
	Put(r, s)
}
