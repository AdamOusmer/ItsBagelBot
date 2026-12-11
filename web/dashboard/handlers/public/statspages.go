// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"context"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/handlers/public/stats"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/fabric"
	"ItsBagelBot/web/dashboard/services"
)

const (
	boardsCacheKey    = "public-stats:boards"
	boardsSharedKey   = "public-stats:boards:v1"
	boardsSharedTTL   = 2 * time.Second
	statsPage         = "public.stats"
	browserCacheValue = "public, max-age=0"
)

// CDN-Cache-Control, never s-maxage: Cloudflare drops stale-while-revalidate when s-maxage is present.
func edgeJSON(body any, cdn string) *web.Response {
	return web.JSON(body).WithHeader("Cache-Control", browserCacheValue).WithHeader("CDN-Cache-Control", cdn)
}

func loadBoards(ctx context.Context, svc *services.Services) stats.Boards {
	boards, err := fabric.ReadKey(ctx, svc.Fabric, boardsCacheKey, fabric.PolicyBoard, func(ctx context.Context) (stats.Boards, error) {
		return services.SharedSnapshot(ctx, svc, services.SnapshotOptions[stats.Boards]{
			Key: boardsSharedKey, TTL: boardsSharedTTL,
			Load:    func(ctx context.Context) (stats.Boards, error) { return stats.Load(ctx, svc), nil },
			Publish: func(boards stats.Boards) bool { return !boards.Degraded },
		})
	})
	if err != nil {
		return stats.Unavailable()
	}
	return boards
}

func (p *pages) stats(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	var (
		totals stats.Stats
		boards stats.Boards
	)
	parallel(
		func() { totals = p.sampler.Stats(r.Context()) },
		func() { boards = loadBoards(r.Context(), svc) },
	)
	e := edge{ttl: statsTTL, outcome: edgePage}
	head.Merge(r, kit.PageHead{
		Title:       middleware.Translate(r, "stats.title"),
		Description: middleware.Translate(r, "stats.metaDescription"),
		URL:         statsURL,
	}.Head())
	builder := statsBuilder{r: r, locale: middleware.RequestLocale(r)}
	return e.apply(r, web.View(statsPage, builder.view(totals, boards)))
}

func (p *pages) statsData(r *web.Request) *web.Response {
	return edgeJSON(p.sampler.Stats(r.Context()), "max-age=1, stale-if-error=60")
}

func statsBoards(r *web.Request) *web.Response {
	return edgeJSON(loadBoards(r.Context(), services.From(r.Context())), "max-age=1, stale-while-revalidate=2, stale-if-error=60")
}
