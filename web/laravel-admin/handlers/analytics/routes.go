// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analytics

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/analyticsview"
	"ItsBagelBot/web/laravel-admin/services"
)

func Register(r *routing.Router, s *services.Services) {
	r.Get("/analytics", show(s))
}

func show(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		admin := access.RequireRole(r, access.AnalyticsRead)
		if admin == nil {
			return web.Redirect("/").WithStatus(http.StatusFound)
		}
		days := services.PickWindow(r.URL.Query().Get("days"), services.AnalyticsWindows, services.DefaultAnalyticsWindow)
		window := services.NewAnalyticsWindow(days, time.Now())
		return inertia.Render("Admin/Analytics", inertia.Props{
			"days":        days,
			"defaultDays": services.DefaultAnalyticsWindow,
			"windows":     services.AnalyticsWindows,
			"period":      window.Period(),
			"analytics": inertia.Defer(func(ctx context.Context) (analyticsview.Panel[analyticsview.View], error) {
				return readAnalytics(ctx, s, admin.ID, window), nil
			}, "analytics"),
			"donations": inertia.Defer(func(ctx context.Context) (analyticsview.Panel[analyticsview.DonationsView], error) {
				return readDonations(ctx, s, admin.ID, days), nil
			}, "donations"),
		})
	}
}

func readAnalytics(ctx context.Context, s *services.Services, actorID string, window services.AnalyticsWindow) analyticsview.Panel[analyticsview.View] {
	reads, err := s.AnalyticsReads(ctx, actorID, window)
	if err != nil {
		return analyticsview.Panel[analyticsview.View]{View: analyticsview.Build(window.Empty()), Degraded: true}
	}
	return analyticsview.Panel[analyticsview.View]{View: analyticsview.Build(reads)}
}

func readDonations(ctx context.Context, s *services.Services, actorID string, days int) analyticsview.Panel[analyticsview.DonationsView] {
	reply, err := s.DonationsSummary(ctx, actorID, days)
	if err != nil {
		return analyticsview.Panel[analyticsview.DonationsView]{View: analyticsview.BuildDonations(transactionsrpc.DonationsReply{}), Degraded: true}
	}
	return analyticsview.Panel[analyticsview.DonationsView]{View: analyticsview.BuildDonations(reply)}
}
