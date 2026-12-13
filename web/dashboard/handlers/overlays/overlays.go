// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"context"
	"net/url"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"

	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/lazyprop"
	"ItsBagelBot/web/dashboard/platform/session"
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
	rootActions = actionSet{"save": savePowered, "savesongs": saveSongs, "add": addTemplate, "rotate": rotateLink, "delete": deleteOverlay}
	hubActions  = actionSet{"add": addTemplate, "rotate": rotateLink, "delete": deleteOverlay}
	poweredActs = actionSet{"save": savePowered, "rotate": rotateLink}
	songsActs   = actionSet{"savesongs": saveSongs, "rotate": rotateLink}
	customActs  = actionSet{"save": saveCustom}
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/overlays", showRoot)
	r.Post("/overlays", rootActions.handle)

	alpha := r.Middleware(middleware.RequireAlpha())
	alpha.Get(hubPath, showHub)
	alpha.Get(browsePath, showBrowse)
	alpha.Post(browsePath, actionSet{"add": addTemplate, "save": saveCustom}.handle)
	alpha.Post(hubPath, hubActions.handle)
	alpha.Get(poweredPath, showPowered)
	alpha.Post(poweredPath, poweredActs.handle)
	alpha.Get(songsPath, showSongs)
	alpha.Post(songsPath, songsActs.handle)
	alpha.Get("/overlays/custom", showCustom)
	alpha.Post("/overlays/custom", customActs.handle)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	alpha := r.Middleware(middleware.RequireAlpha())
	alpha.Get("/overlays/assets", ownerAPI(listAssets))
	alpha.Delete("/overlays/assets", ownerAPI(deleteAsset))
	alpha.Post("/overlays/assets", ownerAPI(beginUpload(services.UploadAssets)))
	alpha.Put("/overlays/assets", ownerAPI(relayPart(services.UploadAssets))).Limits(web.Limits{Body: web.NoLimit}).Timeout(0)
	alpha.Post("/overlays/imports", ownerAPI(beginUpload(services.UploadImports)))
	alpha.Put("/overlays/imports", ownerAPI(relayPart(services.UploadImports))).Limits(web.Limits{Body: web.NoLimit}).Timeout(0)
	alpha.Post("/overlays/feed", ownerAPI(controlFeed))
}

func loginRedirect(next string) *web.Response {
	return web.Redirect("/login?next=" + url.QueryEscape(next))
}

func previewOrigin(r *web.Request) string {
	if origin := services.From(r.Context()).Config.OverlayOrigin; origin != "" {
		return origin
	}
	prefix, _ := url.Parse(overlaysrpc.PoweredURLPrefix)
	return prefix.Scheme + "://" + prefix.Host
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
	props := inertia.Props{"readOnly": true, "previewOrigin": previewOrigin(r), "overlays": nil, "powered": nil, "songs": nil}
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

func showBrowse(r *web.Request) *web.Response {
	cur := session.Current(r)
	if cur == nil || !session.HasOwnerAccess(cur) {
		return web.Redirect(hubPath)
	}
	props := inertia.Props{"previewOrigin": previewOrigin(r), "target": nil}
	if r.URL.Query().Has("id") {
		target := systemOf(r, cur, listOf(r, cur), overlays.TemplateSongs)
		if target == nil {
			return web.Redirect(hubPath)
		}
		props["target"] = target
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
		"readOnly": false, "previewOrigin": previewOrigin(r),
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
	props := inertia.Props{"previewOrigin": previewOrigin(r), p.key: nil}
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

func showCustom(r *web.Request) *web.Response {
	cur := session.Current(r)
	if cur == nil {
		return loginRedirect("/overlays/custom")
	}
	if !session.HasOwnerAccess(cur) {
		return inertia.Render("OverlaysCustom", inertia.Props{"readOnly": true, "overlay": nil, "missing": false})
	}
	id := wholeOrZero(r.URL.Query().Get("id"))
	overlay := sync.OnceValue(func() *services.CustomOverlay {
		if id <= 0 {
			return nil
		}
		found, _ := services.From(r.Context()).CustomGet(r.Context(), cur, id)
		return found
	})
	return inertia.Render("OverlaysCustom", inertia.Props{
		"readOnly": false,
		"overlay":  lazyprop.Pick(overlay, func(found *services.CustomOverlay) *services.CustomOverlay { return found }),
		"missing":  lazyprop.Pick(overlay, func(found *services.CustomOverlay) bool { return id > 0 && found == nil }),
	})
}
