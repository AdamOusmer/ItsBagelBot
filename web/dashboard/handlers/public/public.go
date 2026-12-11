// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"net/http"
	"regexp"
	"strings"
	"sync"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/validate"

	"ItsBagelBot/web/dashboard/handlers/public/stats"
	"ItsBagelBot/web/dashboard/services"
)

const webhookMaxBody = 64 * 1024

var userIDPattern = regexp.MustCompile(`^[1-9]\d{0,19}$`)

type pages struct {
	sampler *stats.Sampler
}

var shared sync.Map

func pagesFor(svc *services.Services) *pages {
	built, _ := shared.LoadOrStore(svc, &pages{sampler: stats.NewSampler(svc.PublicLiveTotals, nil)})
	return built.(*pages)
}

func RegisterPages(r *routing.Router, _ *services.Services) {
	r.Get("/goodbye", goodbye)
	r.Get("/u/{token}", unsubscribeShow)
	r.Post("/u/{token}", unsubscribeSubmit)
}

func RegisterEdge(r *routing.Router, svc *services.Services) {
	p := pagesFor(svc)
	r.Get("/stats", p.stats)
	r.Get("/user/{channel}", commands)
	r.Get("/{user}", leaderboard)
}

func RegisterBare(r *routing.Router, svc *services.Services) {
	p := pagesFor(svc)
	r.Get("/robots.txt", robots)
	r.Get("/sitemap.xml", sitemap)
	r.Get("/stats/data", p.statsData)
	r.Get("/stats/boards", statsBoards)
	r.Limits(web.Limits{Body: webhookMaxBody}).Middleware(verifySignature()).Post("/webhooks/resend", resendWebhook)
}

func normalizeLogin(raw string) string { return strings.ToLower(strings.TrimLeft(raw, "@")) }

func redirectTo(location string) *web.Response {
	return web.Redirect(location).WithStatus(http.StatusPermanentRedirect)
}

func isLogin(login string) bool { return validate.LoginPattern.MatchString(login) }
