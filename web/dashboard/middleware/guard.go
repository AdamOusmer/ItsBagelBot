// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"net/http"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/web"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

var publicPrefixes = []string{"/auth", "/login", "/healthz", "/readyz", "/status", "/lang", "/delegate/accept", "/stats", "/u", "/webhooks"}

const delegateExit = "/delegate/exit"

func isPublicPath(path string) bool {
	return slices.ContainsFunc(publicPrefixes, func(prefix string) bool { return path == prefix || strings.HasPrefix(path, prefix+"/") })
}

func see(location string) *web.Response {
	return web.Redirect(location).WithStatus(http.StatusSeeOther)
}

type accountChecks struct {
	banned, revoked, gone bool
}

func checkAccount(r *web.Request, svc *services.Services, s *session.Session) accountChecks {
	var checks accountChecks
	lookup := svc.AccountState
	if readOnly(r) {
		lookup = requestAccountState
	}
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); checks.banned = svc.IsBanned(r.Context(), s.UserID) }()
	go func() { defer wg.Done(); checks.revoked = svc.Revocations.IsRevoked(r.Context(), *s) }()
	go func() {
		defer wg.Done()
		_, err := lookup(r.Context(), s.UserID)
		checks.gone = rpc.CodeOf(err) == rpc.CodeNotFound
	}()
	wg.Wait()
	return checks
}

func (c accountChecks) slug() string {
	switch {
	case c.banned:
		return "banned"
	case c.revoked:
		return "revoked"
	case c.gone:
		return "signedout"
	}
	return ""
}

func reseal(r *web.Request, s *session.Session, sections []string) {
	if slices.Equal(s.Sections, sections) {
		return
	}
	s.Sections = sections
	session.Put(r, *s)
}

func guardDelegateBoard(r *web.Request, svc *services.Services, s *session.Session) *web.Response {
	if svc.IsBanned(r.Context(), s.DelegateOf) {
		return see(delegateExit)
	}
	grant, err := svc.FindGrant(r.Context(), s.UserID, s.DelegateOf)
	if err == nil && grant == nil {
		return see(delegateExit)
	}
	if grant != nil {
		reseal(r, s, grant.Sections)
	}
	return nil
}

func moduleBlocked(r *web.Request, svc *services.Services, s *session.Session) bool {
	def, ok := catalog.BetaModuleAt(r.URL.Path)
	if !ok || def.Section {
		return false
	}
	return gate.ModuleLocked(r.Context(), svc, s, def)
}

func boardChanged(r *web.Request, s *session.Session) bool {
	effective := s.EffectiveID()
	if board := r.Header.Get("X-Dashboard-Board"); board != "" && board != effective {
		return true
	}
	if r.Method != http.MethodPost || r.URL.Path != "/billing" {
		return false
	}
	board := r.URL.Query().Get("board")
	return board != "" && board != effective
}

func guarded(r *web.Request, svc *services.Services, s *session.Session) *web.Response {
	if boardChanged(r, s) {
		body := map[string]any{"ok": false, "code": "board_changed", "error": Translate(r, "common.boardChanged")}
		if !readOnly(r) {
			return forms.Fail(r, http.StatusConflict, body)
		}
		return web.JSON(body).WithStatus(http.StatusConflict)
	}
	if slug := checkAccount(r, svc, s).slug(); slug != "" {
		session.Clear(r)
		return see("/login?e=" + slug)
	}
	if s.DelegateOf != "" && r.URL.Path != delegateExit {
		return guardDelegateBoard(r, svc, s)
	}
	return nil
}

func Guard() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		current := session.Current(r)
		if current == nil || isPublicPath(r.URL.Path) {
			return next(r)
		}
		if refused := guarded(r, services.From(r.Context()), current); refused != nil {
			return refused
		}
		return next(r)
	})
}

func delegateScope(s *session.Session, path string) *web.Response {
	if s.DelegateOf == "" {
		return nil
	}
	allowed := kit.DelegateAllowedPaths(s.Sections)
	if kit.PathnameAllowed(path, allowed, s.Sections) {
		return nil
	}
	if len(allowed) > 0 {
		return see(allowed[0])
	}
	return see(delegateExit)
}

func DelegateScope() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		current := session.Current(r)
		if current == nil {
			return next(r)
		}
		if refused := delegateScope(current, r.URL.Path); refused != nil {
			return refused
		}
		if moduleBlocked(r, services.From(r.Context()), current) {
			return see("/modules")
		}
		return next(r)
	})
}

func RequireAlpha() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if !gate.BroadcasterAlpha(r.Context(), services.From(r.Context()), session.Current(r)) {
			return web.Abort(http.StatusNotFound)
		}
		return next(r)
	})
}
