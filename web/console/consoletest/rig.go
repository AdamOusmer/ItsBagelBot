// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package consoletest

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

const LocalesDir = "../../../../locales"

func BaseEnv() map[string]string {
	return map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "discard",
		"CACHE_STORE":          "valkey",
		"FEATURE_STORE":        "memory",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"QUEUE_CONNECTION":     "sync",
		"SESSION_DRIVER":       "valkey",
		"SESSION_COOKIE":       "bagel_session",
		"SMS_SENDER":           "log",
		"WORKFLOW_STORE":       "memory",
		"LOCALES_DIR":          LocalesDir,
	}
}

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
