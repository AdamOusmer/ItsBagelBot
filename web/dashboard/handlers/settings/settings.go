// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"context"
	"net/http"
	"sync"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/lazyprop"
	"ItsBagelBot/web/dashboard/services"
)

type outcome[T any] struct {
	value T
	err   error
}

func gather[T any](wg *sync.WaitGroup, load func() (T, error)) *outcome[T] {
	result := &outcome[T]{}
	wg.Go(func() { result.value, result.err = load() })
	return result
}

func (o *outcome[T]) or(fallback T) T {
	if o.err != nil {
		return fallback
	}
	return o.value
}

func redirectHome() *web.Response { return web.Redirect("/").WithStatus(http.StatusFound) }

func fetchKeyRefs(list services.FetchKeyList) map[string][]string {
	refs := map[string][]string{}
	for _, def := range list.Fetches {
		if def.KeyLabel != "" {
			refs[def.KeyLabel] = append(refs[def.KeyLabel], def.Name)
		}
	}
	return refs
}

func emailPreferences(r *web.Request, svc *services.Services, s *session.Session) any {
	if !session.IsSelfSignIn(s) {
		return nil
	}
	var status any
	if account, err := svc.AccountState(r.Context(), s.UserID); err == nil {
		status = account.MarketingStatus
	}
	return map[string]any{"status": status}
}

func sessionReplayChoice(r *web.Request, svc *services.Services, s *session.Session) any {
	if !session.IsSelfSignIn(s) {
		return nil
	}
	account, err := svc.AccountState(r.Context(), s.UserID)
	if err != nil {
		return map[string]any{"enabled": nil}
	}
	return map[string]any{"enabled": account.SessionReplay != nil && *account.SessionReplay}
}

func savedLocale(raw string, err error) string {
	if err != nil || !kit.IsLocale(raw) {
		return string(kit.DefaultLocale)
	}
	return raw
}

type pageData struct {
	given, received *outcome[[]services.DelegationGrant]
	access          *outcome[[]services.AccessGrant]
	notifications   *outcome[services.NotificationsView]
	locale          *outcome[string]
	fetches         *outcome[services.FetchKeyList]
	grant           *outcome[bool]
	devices         *outcome[[]services.DeviceGrantView]
	pages           *outcome[services.PageFlags]
	billing         *outcome[services.BillingState]
}

func loadPage(r *web.Request, svc *services.Services, self string) pageData {
	ctx := r.Context()
	var wg sync.WaitGroup
	data := pageData{
		given:         gather(&wg, func() ([]services.DelegationGrant, error) { return svc.DelegationList(ctx, self) }),
		access:        gather(&wg, func() ([]services.AccessGrant, error) { return svc.DelegationAccess(ctx, self) }),
		notifications: gather(&wg, func() (services.NotificationsView, error) { return svc.NotificationsForUser(ctx, self) }),
		locale:        gather(&wg, func() (string, error) { return svc.UserLocale(ctx, self) }),
		fetches:       gather(&wg, func() (services.FetchKeyList, error) { return svc.FetchKeyList(ctx, self) }),
		grant:         gather(&wg, func() (bool, error) { return svc.HasGrant(ctx, self) }),
		devices:       gather(&wg, func() ([]services.DeviceGrantView, error) { return svc.DeviceGrantList(ctx, self) }),
		pages:         gather(&wg, func() (services.PageFlags, error) { return svc.PageToggles(ctx, self) }),
		billing:       gather(&wg, func() (services.BillingState, error) { return svc.BillingState(ctx, self) }),
	}
	wg.Wait()
	return data
}

func (d pageData) degraded() bool {
	return d.given.err != nil || d.access.err != nil || d.locale.err != nil || d.pages.err != nil
}

func (d pageData) twitchConnected() any {
	if d.grant.err != nil {
		return nil
	}
	return d.grant.value
}

func (d pageData) subscriptionRunning() bool {
	billing := d.billing.or(services.BillingState{})
	return billing.SubscriptionRef != nil && !billing.CancelPending
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func knownList[T any](o *outcome[[]T]) any {
	if o.err != nil {
		return nil
	}
	return nonNil(o.value)
}

func show(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	s := session.Current(r)
	if !session.HasOwnerAccess(s) {
		return redirectHome()
	}
	memo := sync.OnceValue(func() pageData { return loadPage(r, svc, s.UserID) })
	prop := func(pick func(pageData) any) *inertia.Prop { return lazyprop.Pick(memo, pick) }
	return inertia.Render("Settings", inertia.Props{
		"given":             prop(func(d pageData) any { return knownList(d.given) }),
		"received":          prop(func(d pageData) any { return knownList(d.access) }),
		"grantableSections": kit.GrantableSections,
		"notifications":     prop(func(d pageData) any { return nonNil(d.notifications.or(services.NotificationsView{}).Notifications) }),
		"savedLocale":       prop(func(d pageData) any { return savedLocale(d.locale.value, d.locale.err) }),
		"emailPreferences":  inertia.Lazy(func(context.Context) (any, error) { return emailPreferences(r, svc, s), nil }),
		"sessionReplay":     inertia.Lazy(func(context.Context) (any, error) { return sessionReplayChoice(r, svc, s), nil }),
		"pages": prop(func(d pageData) any {
			return d.pages.or(services.PageFlags{Commands: true, Leaderboard: true, SongQueue: true})
		}),
		"twitchConnected":     prop(pageData.twitchConnected),
		"subscriptionRunning": prop(func(d pageData) any { return d.subscriptionRunning() }),
		"degraded":            prop(func(d pageData) any { return d.degraded() }),
		"deviceGrants":        prop(func(d pageData) any { return nonNil(d.devices.or(nil)) }),
		"devicesDegraded":     prop(func(d pageData) any { return d.devices.err != nil }),
		"fetchKeys":           prop(func(d pageData) any { return nonNil(d.fetches.or(services.FetchKeyList{}).Keys) }),
		"fetchKeyRefs":        prop(func(d pageData) any { return fetchKeyRefs(d.fetches.or(services.FetchKeyList{})) }),
	})
}

const (
	settingsActionTimeout = 2 * time.Minute
	importTimeout         = 5 * time.Minute
)

func requestLocale(r *web.Request) kit.Locale { return middleware.RequestLocale(r) }

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/settings", show)
	r.Post("/settings", action).Timeout(settingsActionTimeout)
	r.Get("/settings/import", showImport)
	r.Post("/settings/import", importAction).Limits(web.Limits{Body: importBodyLimit, Uploads: importUploadLimit}).Timeout(importTimeout)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/settings/import/nightbot/connect", nightbotConnect)
	r.Get("/settings/import/nightbot/callback", nightbotCallback)
}

func RegisterPublic(r *routing.Router, _ *services.Services) {
	r.Get("/welcome/import", welcomeImport)
}
