// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tests

import (
	"encoding/json"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/internal/adminauth"

	"ItsBagelBot/web/admin/services"
	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/session"
)

type Rig struct {
	*consoletest.Replies
	Svc    *services.Services
	Client *laraveltest.Client
	UID    string
	Role   adminauth.Role
}

func NewRig(t *testing.T, role adminauth.Role, edit func(*session.Session), with ...laraveltest.Option) *Rig {
	t.Helper()
	client, conn := NewWithNATS(t, with...)
	client = client.WithoutRedirects()
	uid := consoletest.UniqueID()
	now := time.Now().Unix()
	current := session.Session{
		UserID: uid, Login: "staff", DisplayName: "Staff", SID: "sid-" + uid, IssuedAt: now, ExpiresAt: now + 3600,
	}
	if edit != nil {
		edit(&current)
	}
	g := &Rig{
		Replies: consoletest.NewReplies(conn),
		Svc:     services.From(client.Context()),
		Client:  client.WithSession(map[string]any{session.Key: current}),
		UID:     uid,
		Role:    role,
	}
	g.AnswerAdmin(t, role)
	return g
}

func (g *Rig) AnswerAdmin(t *testing.T, role adminauth.Role) {
	t.Helper()
	reply, err := json.Marshal(map[string]any{"admin": role != "", "role": string(role)})
	if err != nil {
		t.Fatal(err)
	}
	g.Answer(t, g.Svc.Config.Subjects.Auth+".check", string(reply))
}
