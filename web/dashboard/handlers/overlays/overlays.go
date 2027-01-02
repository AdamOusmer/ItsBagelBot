// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"context"
	"net/url"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/songqueue"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

const (
	browsePath   = "/overlays/browse"
	hubPath      = "/overlays/hub"
	poweredPath  = "/overlays/powered"
	mcsrPath     = "/overlays/mcsr"
	petPath      = "/overlays/pet"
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
	hubActions  = actionSet{"add": addTemplate, "rotate": rotateLink, "delete": deleteOverlay}
	poweredActs = actionSet{"save": savePowered, "rotate": rotateLink}
	songsActs   = actionSet{"savesongs": saveSongs, "rotate": rotateLink}
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/overlays", showRoot)
	r.Get(hubPath, showHub)
	r.Get(browsePath, showBrowse)
	r.Get(songqueue.SpotifyLibraryPath, showBrowse)
	r.Get(browsePath+"/support", showBrowse)
	r.Get(browsePath+"/mcsr", showBrowse)
	r.Post(browsePath, actionSet{"add": addTemplate}.handle)
	r.Post(hubPath, hubActions.handle)
	r.Get(poweredPath, showPowered)
	r.Post(poweredPath, poweredActs.handle)
	r.Get(mcsrPath, mcsrPage.show)
	r.Post(mcsrPath, actionSet{"save": saveMCSR, "rotate": rotateLink}.handle)
	r.Get(petPath, petPage.show)
	r.Post(petPath, actionSet{"save": savePet, "rotate": rotateLink}.handle)
	r.Get(songsPath, showSongs)
	r.Post(songsPath, songsActs.handle)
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
	if session.Current(r) == nil {
		return loginRedirect("/overlays")
	}
	return web.Redirect(hubPath)
}

func matchesID(r *web.Request, id uint64) bool {
	q := r.URL.Query()
	return !q.Has("id") || wholeOrZero(q.Get("id")) == id
}

func spotifyLibrary(r *web.Request, cur *session.Session, props inertia.Props) {
	props["category"] = "spotify"
	props["spotify"] = songqueue.SetupProps(r, services.From(r.Context()), cur.EffectiveID())
	style := overlaysrpc.SongStyle(r.URL.Query().Get("style"))
	if slices.Contains(overlaysrpc.SongStyles(), style) {
		props["selectedStyle"] = style
	}
}

func browseTarget(r *web.Request, cur *session.Session, props inertia.Props) *services.SystemSettings {
	template := overlays.TemplateSongs
	switch props["category"] {
	case "mcsr":
		template = overlays.TemplateMCSR
	case "support":
		template = overlays.TemplatePowered
	default:
		props["category"] = "spotify"
	}
	return systemOf(r, cur, listOf(r, cur), template)
}

func browseCategory(path string, alpha bool) string {
	switch path {
	case browsePath + "/support":
		return "support"
	case browsePath + "/mcsr":
		if !alpha {
			return ""
		}
		return "mcsr"
	default:
		return "widgets"
	}
}

func leaveCategory(accountErr error) *web.Response {
	if accountErr != nil {
		return web.Redirect(browsePath)
	}
	return web.Redirect(hubPath)
}

func showBrowse(r *web.Request) *web.Response {
	cur := session.Current(r)
	if !session.HasOwnerAccess(cur) {
		return web.Redirect(hubPath)
	}
	state, err := services.From(r.Context()).StateReply(r.Context(), cur.EffectiveID())
	alpha := err == nil && state.Alpha
	category := browseCategory(r.URL.Path, alpha)
	if category == "" {
		return leaveCategory(err)
	}
	props := inertia.Props{"category": category, "alpha": alpha, "unavailable": err != nil, "previewOrigin": middleware.RequestOrigin(r), "target": nil}
	if r.URL.Query().Has("id") {
		target := browseTarget(r, cur, props)
		if target == nil {
			return web.Redirect(hubPath)
		}
		props["target"] = target
	} else if r.URL.Path == songqueue.SpotifyLibraryPath {
		spotifyLibrary(r, cur, props)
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
	missing   string
	template  overlays.Template
}

var (
	poweredPage = systemPage{"OverlaysPowered", "powered", poweredPath, hubPath, overlays.TemplatePowered}
	mcsrPage    = systemPage{"OverlaysMcsr", "mcsr", mcsrPath, hubPath, overlays.TemplateMCSR}
	songsPage   = systemPage{"OverlaysSongqueue", "songs", songsPath, hubPath, overlays.TemplateSongs}
	petPage     = systemPage{"OverlaysPet", "pet", petPath, browsePath, overlays.TemplatePet}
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
	if p.template == overlays.TemplatePet {
		props["extensionId"] = services.From(r.Context()).Config.TwitchExtensionID
	}
	list := listOf(r, cur)
	if list == nil {
		return inertia.Render(p.component, props)
	}
	if !hasTemplate(r, list, p.template) {
		return web.Redirect(p.missing)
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
