// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/layoutprop"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const bellPeek = 5

func RootProps(r *web.Request) (inertia.Props, error) {
	svc := services.From(r.Context())
	return inertia.Props{
		"locale":        RequestLocale(r),
		"cursorEnabled": cursorEnabled(r),
		"localeNames": inertia.Lazy(func(context.Context) (map[string]string, error) {
			return svc.Catalog.LocaleNames(), nil
		}),
		"origin": requestOrigin(r, svc.Config.Origin),
	}, nil
}

func loginRedirect(r *web.Request) *web.Response {
	next := r.URL.Path
	if r.URL.RawQuery != "" {
		next += "?" + r.URL.RawQuery
	}
	if next == "/" {
		return web.Redirect("/login")
	}
	return web.Redirect("/login?next=" + url.QueryEscape(next))
}

func isCheckoutReturn(r *web.Request, path string) bool {
	if path != "/billing" {
		return false
	}
	outcome := r.URL.Query().Get("checkout")
	return outcome == "complete" || outcome == "cancelled"
}

func consentRedirect(r *web.Request, svc *services.Services, s *session.Session, account services.AccountState) *web.Response {
	if !gate.NeedsConsent(svc, account, s) {
		return nil
	}
	next := kit.SafeReturnPath(r.URL.RequestURI())
	if next == "" {
		next = "/"
	}
	return web.Redirect("/consent?next=" + url.QueryEscape(next))
}

func consentApplies(s *session.Session, checkout bool, path string) bool {
	if checkout || path == "/settings" {
		return false
	}
	return !s.Impersonating()
}

func sectionOf(path string) string {
	first, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	if first == "" {
		return "overview"
	}
	return first
}

func authorizedDashboards(ctx context.Context, svc *services.Services, s *session.Session) []map[string]string {
	dashboards := []map[string]string{}
	if s.DelegateOf != "" {
		return dashboards
	}
	grants, err := svc.DelegationAccess(ctx, s.UserID)
	if err != nil {
		return dashboards
	}
	for _, grant := range grants {
		dashboards = append(dashboards, map[string]string{"href": "/delegate/enter?owner=" + grant.OwnerUserID, "name": grant.OwnerLogin})
	}
	return dashboards
}

func bell(ctx context.Context, svc *services.Services, s *session.Session) (services.NotificationsView, error) {
	empty := services.NotificationsView{Notifications: []services.Notification{}}
	if s.DelegateOf != "" {
		return empty, nil
	}
	peek, err := svc.NotificationsForUser(ctx, s.UserID)
	if err != nil {
		return empty, nil
	}
	if len(peek.Notifications) > bellPeek {
		peek.Notifications = peek.Notifications[:bellPeek]
	}
	return peek, nil
}

func shareNavigation(r *web.Request, svc *services.Services, s *session.Session, account services.AccountState) {
	partial := isPartialReload(r)
	var once sync.Once
	var dashboards []map[string]string
	var flags map[string]bool
	load := func(ctx context.Context) {
		once.Do(func() {
			var reads sync.WaitGroup
			reads.Go(func() { flags, _ = gate.ModuleFlags(ctx, svc, s.UserID) })
			if !partial {
				dashboards = authorizedDashboards(ctx, svc, s)
			}
			premium := gate.BoardPremium(ctx, svc, s, account)
			reads.Wait()
			flags = catalog.WithBetaLocks(flags, premium)
		})
	}
	inertia.Share(r, "authorizedDashboards", inertia.Lazy(func(ctx context.Context) ([]map[string]string, error) {
		if partial {
			return authorizedDashboards(ctx, svc, s), nil
		}
		load(ctx)
		return dashboards, nil
	}))
	inertia.Share(r, "moduleFlags", inertia.Lazy(func(ctx context.Context) (map[string]bool, error) {
		load(ctx)
		return flags, nil
	}))
}

func shareAppProps(r *web.Request, svc *services.Services, s *session.Session, account services.AccountState) {
	locale := RequestLocale(r)
	shareNavigation(r, svc, s, account)
	props := map[string]any{
		"moduleNav": inertia.Lazy(func(context.Context) ([]kit.NavChild, error) {
			return svc.Catalog.ModuleNav(locale), nil
		}),
		"navLabels": inertia.Lazy(func(context.Context) (map[string]string, error) {
			return svc.Catalog.NavLabels(locale), nil
		}),
		"role":        s.Role,
		"displayName": s.DisplayName,
		"login":       s.Login,
		"board":       s.EffectiveID(),
		"delegateOf":  nilIfEmpty(s.DelegateOf),
		"isPremium":   gate.IsPremium(account),
		"isAlpha":     account.Alpha,
		"onboarded":   account.Onboarded,
		"replay":      gate.SessionReplay(svc, account, s),
		"bell":        layoutprop.Kept(r, inertia.Defer(func(ctx context.Context) (services.NotificationsView, error) { return bell(ctx, svc, s) })),
	}
	if session.IsSelfSignIn(s) {
		props["twitchReconnectHref"] = kit.TwitchLoginHref(r.URL.Path, true)
	}
	if s.Impersonating() {
		props["impersonatorLogin"] = s.ImpersonatorLogin
	}
	if s.DelegateOf != "" {
		props["delegateLogin"] = s.DelegateLogin
		props["sections"] = append([]string{}, s.Sections...)
	}
	for key, value := range props {
		inertia.Share(r, key, value)
	}
}

func nilIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func isPartialReload(r *web.Request) bool {
	return r.Header.Get("X-Inertia-Partial-Data") != "" || r.Header.Get("X-Inertia-Partial-Component") != ""
}

func countView(r *web.Request, svc *services.Services, s *session.Session) {
	if r.Method != http.MethodGet || isPartialReload(r) {
		return
	}
	who := "owner"
	if s.DelegateOf != "" {
		who = "delegate"
	}
	svc.Count("dashboard.views", sectionOf(r.URL.Path), who)
}

func needsScopeRefresh(svc *services.Services, s *session.Session, checkout bool) bool {
	if checkout || !session.IsSelfSignIn(s) {
		return false
	}
	return kit.TwitchScopeGap(svc.Config.LoginScopes, s.Scopes)
}

func AppLayout() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if !readOnly(r) {
			return next(r)
		}
		svc := services.From(r.Context())
		s := session.Current(r)
		if s == nil {
			return loginRedirect(r)
		}
		path := strings.TrimRight(r.URL.Path, "/")
		checkout := isCheckoutReturn(r, path)
		if needsScopeRefresh(svc, s, checkout) {
			return inertia.Location("/auth/login?reauth=1&next=" + url.QueryEscape(r.URL.RequestURI()))
		}
		account, err := layoutAccountState(r, s.UserID)
		if err == nil && consentApplies(s, checkout, path) {
			if refused := consentRedirect(r, svc, s, account); refused != nil {
				return refused
			}
		}
		countView(r, svc, s)
		shareAppProps(r, svc, s, account)
		return next(r)
	})
}
