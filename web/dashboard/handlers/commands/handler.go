// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"context"
	"net/http"
	"strings"
	"sync"

	contract "ItsBagelBot/internal/domain/rpc/projection"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/commands", Show)
	r.Post("/commands", Action)
}

type publicPage struct {
	On  bool   `json:"on"`
	URL string `json:"url"`
}

func publicPageState(ctx context.Context, svc *services.Services, cur *session.Session, uid string) publicPage {
	login := cur.Login
	if cur.DelegateOf != "" {
		login = cur.DelegateLogin
	}
	flags, _ := svc.PageToggles(ctx, uid)
	page := publicPage{On: flags.Commands}
	if login != "" {
		page.URL = kit.SeoOrigin[kit.SeoCommands] + "/user/" + strings.ToLower(login)
	}
	return page
}

type pageData struct {
	commands []contract.CommandView
	modules  []contract.ModuleView
	fetches  FetchLists
	public   publicPage
	err      error
}

func loadPage(ctx context.Context, svc *services.Services, cur *session.Session, uid string) pageData {
	var data pageData
	var wg sync.WaitGroup
	wg.Add(4)
	go func() { defer wg.Done(); data.commands, data.err = svc.ListCommands(ctx, uid) }()
	go func() { defer wg.Done(); data.modules, _ = svc.ListModules(ctx, uid) }()
	go func() {
		defer wg.Done()
		var err error
		if data.fetches, err = fetchList(ctx, uid); err != nil {
			data.fetches = FetchLists{Defs: []any{}, Keys: []any{}}
		}
	}()
	go func() { defer wg.Done(); data.public = publicPageState(ctx, svc, cur, uid) }()
	wg.Wait()
	return data
}

func Show(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	cur := session.Current(r)
	if res := gate.GateSection(cur, "commands"); res != nil {
		return res
	}
	if cur == nil {
		return web.Redirect("/login")
	}
	uid := cur.EffectiveID()
	data := loadPage(r.Context(), svc, cur, uid)
	if data.err != nil {
		return inertia.Render("Commands", inertia.Props{
			"commands": mergeCommands(nil, nil), "defs": []any{}, "keys": []any{}, "board": uid, "degraded": true, "publicPage": nil,
		})
	}
	return inertia.Render("Commands", inertia.Props{
		"commands": mergeCommands(data.commands, data.modules), "defs": data.fetches.Defs, "keys": data.fetches.Keys,
		"board": uid, "publicPage": data.public,
	})
}

type actionCtx struct {
	r      *web.Request
	svc    *services.Services
	uid    string
	cur    *session.Session
	locale kit.Locale
	form   forms.Form
}

func (c actionCtx) refuse(status int, message string) *web.Response {
	return forms.Refusal(c.r, status, actionerrors.Translate(c.svc.Catalog, c.locale, message))
}

func (c actionCtx) failed(err error, action string) *web.Response {
	c.svc.Log.Error("[commands] "+action+" failed", zap.Error(err))
	return forms.Fail(c.r, http.StatusBadRequest, map[string]any{"ok": false})
}

func (c actionCtx) audit(action, detail string) {
	c.svc.AuditImpersonation(c.r.Context(), c.cur, action, detail)
}

var actions = map[string]func(actionCtx) *web.Response{
	"savefetch":         func(c actionCtx) *web.Response { return c.fetchOutcome(saveFetch(c.r, c.uid, c.form)) },
	"deletefetch":       func(c actionCtx) *web.Response { return c.fetchOutcome(removeFetch(c.r, c.uid, c.form)) },
	"testfetch":         func(c actionCtx) *web.Response { return c.fetchOutcome(RehearseFetch(c.r, c.uid, c.form)) },
	"save":              saveCommand,
	"toggle":            toggleCommand,
	"delete":            deleteCommand,
	"bulk":              bulkCommands,
	"toggleBuiltin":     toggleBuiltin,
	"saveBuiltinReply":  saveBuiltinReply,
	"saveBuiltinAccess": saveBuiltinAccess,
}

func (c actionCtx) fetchOutcome(out FetchOutcome) *web.Response {
	if out.OK {
		return forms.Ok(c.r, out.Body)
	}
	return forms.Fail(c.r, out.Status, actionerrors.TranslateBody(c.svc.Catalog, c.locale, out.Body))
}

func Action(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	run, ok := actions[name]
	if !ok {
		return forms.UnknownAction(name)
	}
	svc := services.From(r.Context())
	cur := session.Current(r)
	if res := gate.GateSection(cur, "commands"); res != nil {
		return res
	}
	locale := middleware.RequestLocale(r)
	if cur == nil {
		return forms.Refusal(r, http.StatusUnauthorized, actionerrors.Translate(svc.Catalog, locale, "Not signed in."))
	}
	form, err := forms.ReadForm(r)
	if err != nil {
		return web.Fail(err)
	}
	return run(actionCtx{r: r, svc: svc, uid: cur.EffectiveID(), cur: cur, locale: locale, form: form})
}
