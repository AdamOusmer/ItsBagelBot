// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/web/console/kit"
)

const (
	seoCacheControl = "public, max-age=0, s-maxage=86400, stale-while-revalidate=604800"
	textType        = "text/plain; charset=utf-8"
	xmlType         = "application/xml; charset=utf-8"
)

var sitemapPaths = map[kit.SeoHost][]string{kit.SeoStats: {"/"}}

const robotsDashboard = `# ItsBagelBot Dashboard: ` + i18n.DashboardURL + `
# A private, auth-gated app. Only the public sign-in landing should be indexed;
# everything else sits behind login and must not be crawled or indexed.

User-agent: *
Allow: /$
Allow: /login
Disallow: /
`

const robotsStats = `# ItsBagelBot Stats: https://stats.itsbagelbot.com
# The root IS the public stats page (hooks.ts reroutes '/' to /stats on this
# host) and is the canonical URL the page declares, so the root is the one
# document to index. Everything else this host answers is either the same page
# under its unpinned /stats path, a data or SSE endpoint behind it, or an authed
# route that redirects to sign-in, none of them search results.
#
# /sitemap.xml is allowed explicitly: a sitemap that robots.txt disallows cannot
# be fetched, which would make the Sitemap line below point at a closed door.

User-agent: *
Allow: /$
Allow: /sitemap.xml
Disallow: /

Sitemap: https://stats.itsbagelbot.com/sitemap.xml
`

const robotsLeaderboard = `# ItsBagelBot Leaderboards: https://leaderboard.itsbagelbot.com
# One public board per channel at /<login>, each declaring this host in its
# canonical URL. They are meant to be found, so the default here is Allow.
#
# No Sitemap line: these URLs cannot be enumerated yet (the users service
# exposes no channel listing), and a sitemap with an empty urlset is an error
# against the property rather than a neutral no-op.

User-agent: *
Allow: /

# Not documents: JSON and SSE endpoints.
Disallow: /stats/
Disallow: /events

# Session machinery. Crawling these spends budget on redirects to sign-in and,
# for the locale preference write, on setting cookies for a client that has none.
Disallow: /auth/
Disallow: /delegate/
Disallow: /lang

# Health and monitoring surfaces.
Disallow: /healthz
Disallow: /readyz
Disallow: /status
`

const robotsCommands = `# ItsBagelBot Commands: https://commands.itsbagelbot.com
# The short host the bot hands out in chat: !cmd answers with
# commands.itsbagelbot.com/user/<login>, a channel's public command page. That
# is the only document this host publishes; the app answers its other routes
# here as it does everywhere, and every one of them belongs to another host.
#
# No Sitemap line: as with the leaderboard, one URL exists per enrolled channel
# and the users service exposes no listing to enumerate them yet.

User-agent: *
Allow: /user/
Disallow: /
`

const robotsQueue = `# ItsBagelBot Queue: https://queue.itsbagelbot.com
# Public channel pages: the play queue at /<login> and the Spotify song queue
# at /sr/<login>. Each declares this host in its canonical URL.

User-agent: *
Allow: /

# Not documents: the JSON endpoints behind each page.
Disallow: /*/data
Disallow: /sr/*/data
`

var robotsBody = map[kit.SeoHost]string{
	kit.SeoDashboard: robotsDashboard, kit.SeoStats: robotsStats, kit.SeoLeaderboard: robotsLeaderboard,
	kit.SeoCommands: robotsCommands, kit.SeoQueue: robotsQueue,
}

func sitemapBody(origin string, paths []string) string {
	var entries strings.Builder
	for _, path := range paths {
		entries.WriteString("<url><loc>" + origin + path + "</loc></url>")
	}
	return `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + entries.String() + `</urlset>`
}

func seoResponse(body, contentType string) *web.Response {
	return web.Text(body).WithHeader("Content-Type", contentType).WithHeader("Cache-Control", seoCacheControl)
}

func robots(r *web.Request) *web.Response {
	return seoResponse(robotsBody[kit.SeoHostOf(r.Hostname())], textType)
}

func sitemap(r *web.Request) *web.Response {
	host := kit.SeoHostOf(r.Hostname())
	paths := sitemapPaths[host]
	if len(paths) == 0 {
		return web.Abortf(http.StatusNotFound, "Not found")
	}
	return seoResponse(sitemapBody(kit.SeoOrigin[host], paths), xmlType)
}
