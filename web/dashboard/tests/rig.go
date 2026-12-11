// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tests

import (
	"context"
	"encoding/json"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	valkey_go "github.com/valkey-io/valkey-go"
	"go.laravel.com/laraveltest"

	"ItsBagelBot/internal/domain/consent"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

var idSeq atomic.Int64

func UniqueID() string {
	return strconv.FormatInt(time.Now().UnixMicro()*1000+idSeq.Add(1)%1000, 10)
}

type Replies struct {
	conn     *nats.Conn
	mu       sync.Mutex
	requests map[string][]string
}

func NewReplies(conn *nats.Conn) *Replies {
	return &Replies{conn: conn, requests: map[string][]string{}}
}

func (g *Replies) Answer(t *testing.T, subject, reply string) {
	t.Helper()
	g.AnswerFunc(t, subject, func([]byte) string { return reply })
}

func (g *Replies) AnswerFunc(t *testing.T, subject string, reply func(body []byte) string) {
	t.Helper()
	sub, err := g.conn.Subscribe(subject, func(msg *nats.Msg) {
		g.mu.Lock()
		g.requests[subject] = append(g.requests[subject], string(msg.Data))
		g.mu.Unlock()
		_ = msg.Respond([]byte(reply(msg.Data)))
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sub.Unsubscribe() })
}

func (g *Replies) Seen(subject string) []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.requests[subject]...)
}

type Rig struct {
	*Replies
	Svc     *services.Services
	Client  *laraveltest.Client
	UID     string
	OwnerID string
}

func NewRig(t *testing.T, edit func(*session.Session)) *Rig {
	t.Helper()
	client, conn := NewWithNATS(t)
	client = client.WithoutRedirects()
	svc := services.From(client.Context())
	uid := UniqueID()
	now := time.Now().Unix()
	current := session.Session{
		UserID: uid, Login: "streamer", DisplayName: "Streamer", SID: "sid-" + uid, IssuedAt: now, ExpiresAt: now + 3600,
		Scopes: kit.TwitchScopes(svc.Config.LoginScopes),
	}
	if edit != nil {
		edit(&current)
	}
	return &Rig{Replies: NewReplies(conn), Svc: svc, Client: client.WithSession(map[string]any{session.Key: current}), UID: uid, OwnerID: current.DelegateOf}
}

func NewDelegateRig(t *testing.T, edit func(*session.Session)) *Rig {
	t.Helper()
	return NewRig(t, func(s *session.Session) {
		s.DelegateOf, s.DelegateLogin = "owner-"+s.UserID, "owner"
		if edit != nil {
			edit(s)
		}
	})
}

func NewViewAsRig(t *testing.T, edit func(*session.Session)) *Rig {
	t.Helper()
	return NewRig(t, func(s *session.Session) {
		s.ImpersonatorID, s.ImpersonatorLogin = "staff-"+s.UserID, "staff"
		s.ExpiresAt = s.IssuedAt + int64(session.ImpersonationTTL/time.Second)
		if edit != nil {
			edit(s)
		}
	})
}

type Seed struct {
	Key    string
	Value  string
	Fields map[string]string
	TTL    time.Duration
}

func SeedValkey(t *testing.T, client valkey_go.Client, seeds ...Seed) {
	t.Helper()
	for _, seed := range seeds {
		seedOne(t, client, seed)
	}
}

func seedOne(t *testing.T, client valkey_go.Client, seed Seed) {
	t.Helper()
	ctx := context.Background()
	if err := client.Do(ctx, seedCommand(client, seed)).Error(); err != nil {
		t.Fatalf("seed %s: %v", seed.Key, err)
	}
	key := seed.Key
	t.Cleanup(func() { client.Do(context.Background(), client.B().Del().Key(key).Build()) })
	if seed.TTL <= 0 {
		return
	}
	if err := client.Do(ctx, client.B().Expire().Key(seed.Key).Seconds(int64(seed.TTL/time.Second)).Build()).Error(); err != nil {
		t.Fatalf("expire %s: %v", seed.Key, err)
	}
}

func seedCommand(client valkey_go.Client, seed Seed) valkey_go.Completed {
	if len(seed.Fields) == 0 {
		return client.B().Set().Key(seed.Key).Value(seed.Value).Build()
	}
	hash := client.B().Hset().Key(seed.Key).FieldValue()
	for field, value := range seed.Fields {
		hash = hash.FieldValue(field, value)
	}
	return hash.Build()
}

func (g *Rig) AnswerState(t *testing.T, stateReply string) {
	t.Helper()
	g.Answer(t, g.Svc.Config.Subjects.Dashboard+".state_get", WithConsent(t, stateReply))
}

func WithConsent(t *testing.T, stateReply string) string {
	t.Helper()
	fields := map[string]any{}
	if err := json.Unmarshal([]byte(stateReply), &fields); err != nil {
		return stateReply
	}
	if _, set := fields["terms_version"]; !set {
		fields["terms_version"] = consent.TermsVersion
		fields["onboarded"] = true
		if _, set := fields["session_replay"]; !set {
			fields["session_replay"] = false
		}
	}
	out, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
