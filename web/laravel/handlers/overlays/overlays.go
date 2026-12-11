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

	"ItsBagelBot/web/laravel/middleware"
	"ItsBagelBot/web/laravel/platform/forms"
	"ItsBagelBot/web/laravel/platform/gate"
	"ItsBagelBot/web/laravel/platform/lazyprop"
	"ItsBagelBot/web/laravel/platform/session"
	"ItsBagelBot/web/laravel/services"
)

const (
	hubPath      = "/overlays/hub"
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
	rootActions = actionSet{"save": savePowered, "add": addPowered, "rotate": rotateLink, "delete": deleteOverlay}
	hubActions  = actionSet{"add": addPowered, "rotate": rotateLink, "delete": deleteOverlay}
	poweredActs = actionSet{"save": savePowered, "rotate": rotateLink}
	customActs  = actionSet{"save": saveCustom}
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/overlays", showRoot)
	r.Post("/overlays", rootActions.handle)

	alpha := r.Middleware(middleware.RequireAlpha())
	alpha.Get(hubPath, showHub)
	alpha.Post(hubPath, hubActions.handle)
	alpha.Get("/overlays/powered", showPowered)
	alpha.Post("/overlays/powered", poweredActs.handle)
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

func poweredOf(r *web.Request, cur *session.Session, list []services.OverlayView) *services.PoweredSettings {
	for _, overlay := range list {
		if overlay.Template != string(overlays.TemplatePowered) {
			continue
		}
		settings, err := services.From(r.Context()).PoweredGet(r.Context(), cur, overlay.ID)
		if err != nil {
			return nil
		}
		return &settings
	}
	return nil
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
	props := inertia.Props{"readOnly": true, "previewOrigin": previewOrigin(r), "overlays": nil, "powered": nil}
	if !session.HasOwnerAccess(cur) {
		return inertia.Render("Overlays", props)
	}
	list := sync.OnceValue(func() []services.OverlayView { return listOf(r, cur) })
	props["readOnly"] = false
	props["overlays"] = lazyprop.Pick(list, func(views []services.OverlayView) []services.OverlayView { return views })
	props["powered"] = lazyprop.Pick(list, func(views []services.OverlayView) *services.PoweredSettings {
		if views == nil {
			return nil
		}
		return poweredOf(r, cur, views)
	})
	return inertia.Render("Overlays", props)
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
		"readOnly": false,
		"overlays": inertia.Lazy(func(context.Context) ([]services.OverlayView, error) { return listOf(r, cur), nil }),
	})
}

func showPowered(r *web.Request) *web.Response {
	cur := session.Current(r)
	if cur == nil {
		return loginRedirect("/overlays/powered")
	}
	if !session.HasOwnerAccess(cur) {
		return web.Redirect(hubPath)
	}
	list := listOf(r, cur)
	if list == nil {
		return inertia.Render("OverlaysPowered", inertia.Props{"previewOrigin": previewOrigin(r), "powered": nil})
	}
	powered := poweredOf(r, cur, list)
	if !hasPoweredTemplate(list) {
		return web.Redirect(hubPath)
	}
	return inertia.Render("OverlaysPowered", inertia.Props{"previewOrigin": previewOrigin(r), "powered": powered})
}

func hasPoweredTemplate(list []services.OverlayView) bool {
	for _, overlay := range list {
		if overlay.Template == string(overlays.TemplatePowered) {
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
