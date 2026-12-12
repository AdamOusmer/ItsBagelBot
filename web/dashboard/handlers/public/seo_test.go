// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/dashboard/tests"
)

func TestRobotsPerHost(t *testing.T) {
	client := tests.New(t)
	hosts := []struct{ host, contains string }{
		{"dashboard.itsbagelbot.com", "Allow: /login"},
		{"stats.itsbagelbot.com", "Sitemap: https://stats.itsbagelbot.com/sitemap.xml"},
		{"leaderboard.itsbagelbot.com", "Disallow: /auth/"},
		{"commands.itsbagelbot.com", "Allow: /user/"},
		{"queue.itsbagelbot.com", "Disallow: /sr/*/data"},
		{"example.test", "Allow: /login"},
	}
	for _, h := range hosts {
		t.Run(h.host, func(t *testing.T) {
			client.Get("https://"+h.host+"/robots.txt").
				AssertStatus(http.StatusOK).
				AssertSee(h.contains).
				AssertHeader("Content-Type", "text/plain; charset=utf-8")
		})
	}
}

func TestSitemapOnlyForStats(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	want := `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://stats.itsbagelbot.com/</loc></url></urlset>`
	client.Get("https://stats.itsbagelbot.com/sitemap.xml").AssertStatus(http.StatusOK).AssertSee(want)
	for _, host := range []string{"dashboard", "queue", "commands", "leaderboard"} {
		t.Run(host, func(t *testing.T) {
			client.Get("https://"+host+".itsbagelbot.com/sitemap.xml").
				AssertNotFound().
				AssertHeader("Content-Type", "text/plain; charset=utf-8")
		})
	}
}

func TestWebhookRefusesWithoutAValidSignature(t *testing.T) {
	cases := []struct {
		name   string
		secret string
		status int
	}{
		{"no secret configured", "", http.StatusServiceUnavailable},
		{"unsigned delivery", "whsec_NTU1NTU1NTU1NTU1NTU1NTU1NTU1NTU1", http.StatusUnauthorized},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"RESEND_WEBHOOK_SECRET": c.secret}))
			client.PostJSON("/webhooks/resend", map[string]string{}).AssertStatus(c.status)
		})
	}
}
