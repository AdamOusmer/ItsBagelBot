// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package session_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	laravelsession "go.laravel.com/session"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/session"
)

func withSessionRequest(run func(*web.Request)) {
	r := web.NewRequest(httptest.NewRequest(http.MethodGet, "/", nil))
	r.SetSession(laravelsession.New("", nil))
	session.ConvertLegacySession(session.DashboardAAD, nil).Handle(r, func(r *web.Request) *web.Response {
		run(r)
		return web.Text("")
	})
}

func requireCurrentUser(t *testing.T, r *web.Request, want string) {
	t.Helper()
	var got string
	if s := session.Current(r); s != nil {
		got = s.UserID
	}
	if got != want {
		t.Fatalf("current user = %q, want %q", got, want)
	}
}

func TestCurrentObservesSessionChanges(t *testing.T) {
	withSessionRequest(func(r *web.Request) {
		s := session.New(session.Session{UserID: "42"}, time.Hour)
		other := session.New(session.Session{UserID: "99"}, time.Hour)
		cases := []struct {
			name string
			edit func()
			want string
		}{
			{"put", func() { session.Put(r, other) }, "99"},
			{"clear", func() { session.Clear(r) }, ""},
			{"start", func() { session.Start(r, other) }, "99"},
			{"regenerate", func() { r.Session().Regenerate() }, "42"},
			{"invalidate", func() { r.Session().Invalidate() }, ""},
			{"replace with same ID", func() { r.SetSession(laravelsession.New(r.Session().ID(), nil)) }, ""},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				session.Put(r, s)
				requireCurrentUser(t, r, "42")
				c.edit()
				requireCurrentUser(t, r, c.want)
			})
		}
	})
}

func TestStartOpensANewPageHistory(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Config:     laraveltest.Config(),
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Inertia("/", "Home")
			route.Get("/callback", func(r *web.Request) *web.Response {
				session.Start(r, session.New(session.Session{UserID: "42"}, time.Hour))
				return web.Redirect("/")
			})
		}},
	}).WithHeader("X-Inertia", "true")
	client.Get("/").AssertInertia("Home").AssertJSONMissingPath("clearHistory")
	client.Get("/callback").AssertInertia("Home").AssertJSONPath("clearHistory", true)
	client.Get("/").AssertInertia("Home").AssertJSONMissingPath("clearHistory")
}

func TestCurrentChecksExpiryOnEveryRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		withSessionRequest(func(r *web.Request) {
			session.Put(r, session.New(session.Session{UserID: "42"}, time.Second))
			requireCurrentUser(t, r, "42")
			time.Sleep(time.Second)
			requireCurrentUser(t, r, "")
		})
	})
}

func TestCurrentIsolatesConcurrentReaders(t *testing.T) {
	withSessionRequest(func(r *web.Request) {
		want := session.New(session.Session{
			UserID:   "42",
			Sections: []string{"commands"},
			Scopes:   []string{"read"},
		}, time.Hour)
		session.Put(r, want)
		var readers sync.WaitGroup
		readers.Go(func() { session.Put(r, want) })
		for range 8 {
			readers.Go(func() {
				got := session.Current(r)
				if !reflect.DeepEqual(got, &want) {
					t.Errorf("Current() = %+v, want %+v", got, want)
					return
				}
				got.Sections[0] = "settings"
				got.Scopes[0] = "write"
			})
		}
		readers.Wait()
		if got := session.Current(r); !reflect.DeepEqual(got, &want) {
			t.Fatalf("Current() after readers = %+v, want %+v", got, want)
		}
	})
}

func TestOwnerAccess(t *testing.T) {
	cases := []struct {
		name       string
		s          *session.Session
		owner, own bool
	}{
		{"signed out", nil, false, false},
		{"owner", &session.Session{UserID: "1"}, true, true},
		{"view-as", &session.Session{UserID: "1", ImpersonatorID: "9"}, true, false},
		{"delegate", &session.Session{UserID: "1", DelegateOf: "2"}, false, false},
	}
	for _, c := range cases {
		if got := session.HasOwnerAccess(c.s); got != c.owner {
			t.Errorf("%s: HasOwnerAccess = %v", c.name, got)
		}
		if got := session.IsSelfSignIn(c.s); got != c.own {
			t.Errorf("%s: IsSelfSignIn = %v", c.name, got)
		}
	}
}

func TestEffectiveID(t *testing.T) {
	if got := (&session.Session{UserID: "1"}).EffectiveID(); got != "1" {
		t.Errorf("owner board = %s", got)
	}
	if got := (&session.Session{UserID: "1", DelegateOf: "2"}).EffectiveID(); got != "2" {
		t.Errorf("delegate board = %s", got)
	}
}
