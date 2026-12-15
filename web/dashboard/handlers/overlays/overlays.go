// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"context"
	"net/url"
	"slices"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/songqueue"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/lazyprop"
	"ItsBagelBot/web/dashboard/services"
)

const (
	browsePath   = "/overlays/browse"
	hubPath      = "/overlays/hub"
	poweredPath  = "/overlays/powered"
	songsPath    = "/overlays/songqueue"
	listErrorKey = "listError"
	errorKey     = "error"
)

type actionSet map[string]web.Handler

func (set actionSet) handle(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	if run, ok := set[name]; ok {
		return run(r)
	}
	return forms.UnknownAction(name)
}

var (
	rootActions = actionSet{"savewidget": saveWidget, "save": savePowered, "savesongs": saveSongs, "add": addTemplate, "rotate": rotateLink, "delete": deleteOverlay}
	hubActions  = actionSet{"add": addTemplate, "rotate": rotateLink, "delete": deleteOverlay}
	poweredActs = actionSet{"save": savePowered, "rotate": rotateLink}
	songsActs   = actionSet{"savesongs": saveSongs, "rotate": rotateLink}
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/overlays", showRoot)
	r.Post("/overlays", rootActions.handle)

	alpha := r.Middleware(middleware.RequireAlpha())
	alpha.Get(hubPath, showHub)
	alpha.Get(browsePath, showBrowse)
	alpha.Get(songqueue.SpotifyLibraryPath, showBrowse)
	alpha.Get(browsePath+"/support", showBrowse)
	alpha.Post(browsePath, actionSet{"add": addTemplate}.handle)
	alpha.Post(hubPath, hubActions.handle)
	alpha.Get(poweredPath, showPowered)
	alpha.Post(poweredPath, poweredActs.handle)
	alpha.Get("/overlays/widget", showWidget)
	alpha.Post("/overlays/widget", actionSet{"savewidget": saveWidget, "rotate": rotateLink}.handle)
	alpha.Get(songsPath, showSongs)
	alpha.Post(songsPath, songsActs.handle)
}

func loginRedirect(next string) *web.Response {
	return web.Redirect("/login?next=" + url.QueryEscape(next))
}

func systemOf(r *web.Request, cur *session.Session, list []services.OverlayView, template overlays.Template) *services.SystemSettings {
	for _, overlay := range list {
		if overlay.Template != string(template) || !matchesID(r, overlay.ID) {
			continue
		}
		settings, err := services.From(r.Context()).SystemGet(r.Context(), cur, overlay.ID)
		if err != nil {
			return nil
		}
		return &settings
	}
	return nil
}

func systemProp(r *web.Request, cur *session.Session, list func() []services.OverlayView, template overlays.Template) *inertia.Prop {
	return lazyprop.Pick(list, func(views []services.OverlayView) *services.SystemSettings {
		if views == nil {
			return nil
		}
		return systemOf(r, cur, views, template)
	})
}

func listOf(r *web.Request, cur *session.Session) []services.OverlayView {
	list, err := services.From(r.Context()).OverlayList(r.Context(), cur)
	if err != nil {
		return nil
	}
	if list == nil {
		return []services.OverlayView{}
	}
	return list
}

func showRoot(r *web.Request) *web.Response {
	cur := session.Current(r)
	if cur == nil {
		return loginRedirect("/overlays")
	}
	if gate.AccountAlpha(r.Context(), services.From(r.Context()), cur.UserID) {
		return web.Redirect(hubPath)
	}
	props := inertia.Props{"readOnly": true, "previewOrigin": middleware.RequestOrigin(r), "overlays": nil, "powered": nil, "songs": nil}
	if !session.HasOwnerAccess(cur) {
		return inertia.Render("Overlays", props)
	}
	list := sync.OnceValue(func() []services.OverlayView { return listOf(r, cur) })
	props["readOnly"] = false
	props["overlays"] = lazyprop.Pick(list, func(views []services.OverlayView) []services.OverlayView { return views })
	props["powered"] = systemProp(r, cur, list, overlays.TemplatePowered)
	props["songs"] = systemProp(r, cur, list, overlays.TemplateSongs)
	return inertia.Render("Overlays", props)
}

func matchesID(r *web.Request, id uint64) bool {
	q := r.URL.Query()
	return !q.Has("id") || wholeOrZero(q.Get("id")) == id
}

func spotifyLibrary(r *web.Request, cur *session.Session, props inertia.Props) {
	props["category"] = "spotify"
	props["spotify"] = songqueue.SetupProps(r, services.From(r.Context()), cur.EffectiveID())
	style := overlaysrpc.SongStyle(r.URL.Query().Get("style"))
	if slices.Contains(overlaysrpc.SongStyles, style) {
		props["selectedStyle"] = style
	}
}

func browseTarget(r *web.Request, cur *session.Session, props inertia.Props) *services.SystemSettings {
	template := overlays.TemplateSongs
	props["category"] = "spotify"
	if r.URL.Path == browsePath+"/support" {
		template = overlays.TemplatePowered
		props["category"] = "support"
	}
	return systemOf(r, cur, listOf(r, cur), template)
}

func showBrowse(r *web.Request) *web.Response {
	cur := session.Current(r)
	if !session.HasOwnerAccess(cur) {
		return web.Redirect(hubPath)
	}
	props := inertia.Props{"category": "widgets", "previewOrigin": middleware.RequestOrigin(r), "target": nil}
	if r.URL.Query().Has("id") {
		target := browseTarget(r, cur, props)
		if target == nil {
			return web.Redirect(hubPath)
		}
		props["target"] = target
	} else if r.URL.Path == songqueue.SpotifyLibraryPath {
		spotifyLibrary(r, cur, props)
	} else if r.URL.Path == browsePath+"/support" {
		props["category"] = "support"
	}
	return inertia.Render("OverlaysBrowse", props)
}

func showHub(r *web.Request) *web.Response {
	cur := session.Current(r)
	if cur == nil {
		return loginRedirect("/overlays")
	}
	if !session.HasOwnerAccess(cur) {
		return inertia.Render("OverlaysHub", inertia.Props{"readOnly": true, "overlays": nil})
	}
	return inertia.Render("OverlaysHub", inertia.Props{
		"readOnly": false, "previewOrigin": middleware.RequestOrigin(r),
		"overlays": inertia.Lazy(func(context.Context) ([]services.OverlayView, error) { return listOf(r, cur), nil }),
	})
}

type systemPage struct {
	component string
	key       string
	path      string
	template  overlays.Template
}

var (
	poweredPage = systemPage{"OverlaysPowered", "powered", poweredPath, overlays.TemplatePowered}
	songsPage   = systemPage{"OverlaysSongqueue", "songs", songsPath, overlays.TemplateSongs}
)

func (p systemPage) show(r *web.Request) *web.Response {
	cur := session.Current(r)
	if cur == nil {
		return loginRedirect(p.path)
	}
	if !session.HasOwnerAccess(cur) {
		return web.Redirect(hubPath)
	}
	props := inertia.Props{"previewOrigin": middleware.RequestOrigin(r), p.key: nil}
	list := listOf(r, cur)
	if list == nil {
		return inertia.Render(p.component, props)
	}
	if !hasTemplate(r, list, p.template) {
		return web.Redirect(hubPath)
	}
	props[p.key] = systemOf(r, cur, list, p.template)
	return inertia.Render(p.component, props)
}

func showPowered(r *web.Request) *web.Response { return poweredPage.show(r) }

func showSongs(r *web.Request) *web.Response { return songsPage.show(r) }

func hasTemplate(r *web.Request, list []services.OverlayView, template overlays.Template) bool {
	for _, overlay := range list {
		if overlay.Template == string(template) && matchesID(r, overlay.ID) {
			return true
		}
	}
	return false
}

func showWidget(r *web.Request) *web.Response {
	cur := session.Current(r)
	if !session.HasOwnerAccess(cur) {
		return web.Redirect(hubPath)
	}
	id := wholeOrZero(r.URL.Query().Get("id"))
	settings, err := services.From(r.Context()).SystemGet(r.Context(), cur, id)
	if err != nil || settings.Widget == nil {
		return web.Redirect(hubPath)
	}
	return inertia.Render("OverlaysWidget", inertia.Props{"settings": settings})
}
