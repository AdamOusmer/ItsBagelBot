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
		"localeNames":   svc.Catalog.LocaleNames(),
		"origin":        requestOrigin(r, svc.Config.Origin),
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
	outcome := r.URL.Query().Get("checkout")
	return path == "/billing" && (outcome == "complete" || outcome == "cancelled")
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
	return !s.Impersonating() && !checkout && path != "/settings"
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

func navLabels(svc *services.Services, locale kit.Locale) map[string]string {
	labels := map[string]string{}
	for _, def := range kit.DashboardSections {
		labels[def.LabelKey] = svc.Catalog.Translate(locale, def.LabelKey, nil)
	}
	for _, key := range []string{"nav.channelpoints", "nav.beta"} {
		labels[key] = svc.Catalog.Translate(locale, key, nil)
	}
	return labels
}

type navData struct {
	dashboards []map[string]string
	flags      map[string]bool
	premium    bool
}

func loadNavData(ctx context.Context, svc *services.Services, s *session.Session) navData {
	var nav navData
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); nav.dashboards = authorizedDashboards(ctx, svc, s) }()
	go func() { defer wg.Done(); nav.flags, _ = gate.ModuleFlags(ctx, svc, s.UserID) }()
	go func() { defer wg.Done(); nav.premium = gate.BroadcasterPremium(ctx, svc, s) }()
	wg.Wait()
	if nav.flags == nil {
		nav.flags = catalog.ModuleFlags(nil)
	}
	return nav
}

func shareAppProps(r *web.Request, svc *services.Services, s *session.Session, account services.AccountState) {
	ctx := r.Context()
	locale := RequestLocale(r)
	nav := sync.OnceValue(func() navData { return loadNavData(ctx, svc, s) })
	props := map[string]any{
		"moduleNav":   kit.ModuleSectionLinks(func(key string) string { return svc.Catalog.Translate(locale, key, nil) }),
		"navLabels":   navLabels(svc, locale),
		"role":        s.Role,
		"displayName": s.DisplayName,
		"login":       s.Login,
		"board":       s.EffectiveID(),
		"delegateOf":  nilIfEmpty(s.DelegateOf),
		"authorizedDashboards": inertia.Lazy(func(context.Context) ([]map[string]string, error) {
			return nav().dashboards, nil
		}),
		"isPremium": account.Status == "vip" || account.Status == "paid",
		"isAlpha":   account.Alpha,
		"onboarded": account.Onboarded,
		"replay":    gate.SessionReplay(svc, account, s),
		"moduleFlags": inertia.Lazy(func(context.Context) (map[string]bool, error) {
			loaded := nav()
			return catalog.WithBetaLocks(loaded.flags, loaded.premium), nil
		}),
		"bell": layoutprop.Kept(r, inertia.Defer(func(ctx context.Context) (services.NotificationsView, error) { return bell(ctx, svc, s) })),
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
	return !checkout && session.IsSelfSignIn(s) && kit.TwitchScopeGap(svc.Config.LoginScopes, s.Scopes)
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
		account, err := svc.AccountState(r.Context(), s.UserID)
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
