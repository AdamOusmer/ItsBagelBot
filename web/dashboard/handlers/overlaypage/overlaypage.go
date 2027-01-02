// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlaypage

import (
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/overlays"

	"ItsBagelBot/web/dashboard/services"
)

const policy = "default-src 'none'; script-src 'self'; style-src 'self'; " +
	"img-src 'self' https://cdn.itsbagelbot.com https://i.scdn.co; font-src 'self'; " +
	"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/o", page)
	r.Get("/powered", page)
	r.Get("/powered/{path...}", file)
}

func page(*web.Request) *web.Response {
	res := web.HTML(string(overlays.Page()))
	res.Header.Set("Content-Security-Policy", policy)
	return res
}

func file(r *web.Request) *web.Response {
	asset, ok := overlays.File(r.PathValue("path"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return &web.Response{Status: http.StatusOK, Body: asset.Body, Header: http.Header{
		"Content-Type":  {asset.ContentType},
		"Cache-Control": {"public, max-age=300"},
	}}
}
