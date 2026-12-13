// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package routes

import (
	"os"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
)

func staticFile(file, name string) *web.Response {
	res := web.File(file)
	if name == "offline.html" {
		return res.WithHeader("Cache-Control", "no-cache")
	}
	return res.WithHeader("Cache-Control", "public, max-age=86400").
		WithHeader("CDN-Cache-Control", "max-age=604800, stale-while-revalidate=86400, stale-if-error=86400")
}

func registerPublicFiles(route *routing.Router, cfg *config.Config) {
	entries, err := os.ReadDir(cfg.App.PublicPath())
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name := entry.Name()
		file := cfg.App.PublicPath(name)
		serve := func(*web.Request) *web.Response { return staticFile(file, name) }
		route.Get("/"+name, serve)
		route.Get(kit.BrandPath+"/"+name, serve)
	}
}
