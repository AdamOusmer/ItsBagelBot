// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	projectionrpc "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/overview/live"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

const topCommands = 3

type CommandDigest struct {
	Top    []projectionrpc.CommandView `json:"top"`
	Active int                         `json:"active"`
	Total  int                         `json:"total"`
	Uses   string                      `json:"uses"`
	OK     bool                        `json:"ok"`
}

type ModuleDigest struct {
	On         int  `json:"on"`
	SwitchedOn int  `json:"switchedOn"`
	Total      int  `json:"total"`
	OK         bool `json:"ok"`
}

type ShareDigest struct {
	People  int  `json:"people"`
	Pending int  `json:"pending"`
	OK      bool `json:"ok"`
}

func commandDigest(rows []projectionrpc.CommandView, err error) CommandDigest {
	if err != nil {
		return CommandDigest{Top: []projectionrpc.CommandView{}, Uses: "0"}
	}
	active := slices.DeleteFunc(slices.Clone(rows), func(c projectionrpc.CommandView) bool { return !c.IsActive })
	var uses int64
	for _, c := range rows {
		uses += c.Uses
	}
	slices.SortStableFunc(active, func(a, b projectionrpc.CommandView) int { return cmp.Compare(b.Uses, a.Uses) })
	return CommandDigest{Top: slices.Clone(active[:min(len(active), topCommands)]), Active: len(active), Total: len(rows), Uses: strconv.FormatInt(uses, 10), OK: true}
}

func visibleCatalog() []catalog.ModuleDef {
	return slices.DeleteFunc(catalog.Modules(), func(def catalog.ModuleDef) bool {
		return def.Hidden || def.Parent != "" || def.Section
	})
}

func moduleDigest(rows []projectionrpc.ModuleView, err error, premium bool) ModuleDigest {
	visible := visibleCatalog()
	if err != nil {
		return ModuleDigest{Total: len(visible)}
	}
	enabled := map[string]bool{}
	for _, row := range rows {
		enabled[row.Name] = row.IsEnabled
	}
	digest := ModuleDigest{Total: len(visible), OK: true}
	for _, def := range visible {
		on, listed := enabled[def.ID]
		if !listed {
			on = def.DefaultEnabled
		}
		if def.NotToggleable {
			digest.On++
			continue
		}
		if on {
			digest.On++
			digest.SwitchedOn += btoi(!def.BetaLocked(premium))
		}
	}
	return digest
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func shareDigest(consumed []bool, err error) ShareDigest {
	if err != nil {
		return ShareDigest{}
	}
	people := 0
	for _, done := range consumed {
		people += btoi(done)
	}
	return ShareDigest{People: people, Pending: len(consumed) - people, OK: true}
}

func delegateLanding(cur *session.Session) string {
	if cur == nil || cur.DelegateOf == "" {
		return ""
	}
	if len(cur.Sections) > 0 {
		return "/" + cur.Sections[0]
	}
	return "/delegate/exit"
}

func scopeGap(svc *services.Services, cur *session.Session) bool {
	return session.IsSelfSignIn(cur) && kit.TwitchScopeGap(svc.Config.LoginScopes, cur.Scopes)
}

func digestProps(svc *services.Services, cur *session.Session) inertia.Props {
	uid := cur.UserID
	return inertia.Props{
		"conn": inertia.Defer(func(ctx context.Context) (services.ConnData, error) { return svc.OverviewConn(ctx, uid), nil }, "conn"),
		"commands": inertia.Defer(func(ctx context.Context) (CommandDigest, error) {
			return commandDigest(svc.ListCommands(ctx, uid)), nil
		}, "commands"),
		"modules": inertia.Defer(func(ctx context.Context) (ModuleDigest, error) {
			var premium bool
			var wg sync.WaitGroup
			wg.Go(func() { premium = gate.BroadcasterPremium(ctx, svc, cur) })
			rows, err := svc.ListModules(ctx, uid)
			wg.Wait()
			return moduleDigest(rows, err, premium), nil
		}, "modules"),
		"shares": inertia.Defer(func(ctx context.Context) (ShareDigest, error) {
			return shareDigest(svc.OverviewShares(ctx, uid)), nil
		}, "shares"),
		"twitchScopeGap": scopeGap(svc, cur),
	}
}

func liveProps(svc *services.Services, uid string) inertia.Props {
	lanes := func(ctx context.Context) *services.OverviewLanes { return svc.OverviewLanes(ctx, uid) }
	return inertia.Props{
		"stream":   inertia.Defer(func(ctx context.Context) (services.StreamMeta, error) { return lanes(ctx).Stream.Await(ctx) }, "live"),
		"history":  inertia.Defer(func(ctx context.Context) (services.StreamHistory, error) { return lanes(ctx).History.Await(ctx) }, "live"),
		"counters": inertia.Defer(func(ctx context.Context) (services.StreamCounters, error) { return lanes(ctx).Counters.Await(ctx) }, "live"),
		"volume":   inertia.Defer(func(ctx context.Context) (services.ChatVolume, error) { return lanes(ctx).Volume.Await(ctx) }, "live"),
		"feed":     inertia.Defer(func(ctx context.Context) (services.ActivityFeed, error) { return lanes(ctx).Feed.Await(ctx) }, "live"),
		"answered": inertia.Defer(func(ctx context.Context) (services.AnsweredTonight, error) { return awaitAnswered(ctx, lanes(ctx)) }, "live"),
	}
}

func show(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	cur := session.Current(r)
	if landing := delegateLanding(cur); landing != "" {
		return web.Redirect(landing)
	}
	if cur == nil || cur.UserID == "" {
		return web.Redirect("/login")
	}
	if r.URL.Query().Get("welcome") == "1" {
		return web.Redirect("/welcome")
	}
	props := digestProps(svc, cur)
	maps.Copy(props, liveProps(svc, cur.UserID))
	return inertia.Render("Overview", props)
}

type ownerStep func(ctx context.Context, svc *services.Services, uid string) error

var errTermsPending = errors.New("terms not accepted")

func afterTerms(step ownerStep) ownerStep {
	return func(ctx context.Context, svc *services.Services, uid string) error {
		account, err := svc.AccountState(ctx, uid)
		if err != nil {
			return err
		}
		if gate.NeedsTerms(account) {
			return errTermsPending
		}
		return step(ctx, svc, uid)
	}
}

func enable(ctx context.Context, svc *services.Services, uid string) error {
	if err := svc.SetActive(ctx, uid, true); err != nil {
		return err
	}
	return svc.PublishEventSub(ctx, uid, true, false)
}

func enableAndVerify(ctx context.Context, svc *services.Services, uid string) error {
	if err := svc.SetActive(ctx, uid, true); err != nil {
		return err
	}
	return svc.RetryLifecycle(ctx, uid)
}

func disconnect(ctx context.Context, svc *services.Services, uid string) error {
	if err := svc.PublishEventSub(ctx, uid, false, true); err != nil {
		return err
	}
	return svc.SetActive(ctx, uid, false)
}

var ownerActions = map[string]ownerStep{
	"retry": afterTerms(func(ctx context.Context, svc *services.Services, uid string) error {
		return svc.RetryLifecycle(ctx, uid)
	}),
	"enableAndVerify": afterTerms(enableAndVerify),
	"enable":          afterTerms(enable),
	"restart": afterTerms(func(ctx context.Context, svc *services.Services, uid string) error {
		return svc.PublishEventSubReconnect(ctx, uid)
	}),
	"disconnect": disconnect,
	"testChat": afterTerms(func(ctx context.Context, svc *services.Services, uid string) error {
		return svc.SendTestChat(ctx, uid)
	}),
}

func stepFailed(r *web.Request, name string, err error) *web.Response {
	if errors.Is(err, errTermsPending) {
		return forms.Fail(r, http.StatusBadRequest, map[string]any{"error": middleware.Translate(r, "serverErrors.acceptAgreement")})
	}
	return forms.Fail(r, http.StatusBadGateway, map[string]any{"error": name + " failed"})
}

func action(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	run, known := ownerActions[name]
	if !known {
		return web.Abort(http.StatusNotFound)
	}
	cur := session.Current(r)
	if cur != nil && !session.HasOwnerAccess(cur) {
		return forms.Fail(r, http.StatusForbidden, nil)
	}
	if cur == nil || cur.UserID == "" {
		return forms.Fail(r, http.StatusUnauthorized, nil)
	}
	svc := services.From(r.Context())
	if err := run(r.Context(), svc, cur.UserID); err != nil {
		return stepFailed(r, name, err)
	}
	go svc.AuditImpersonation(context.WithoutCancel(r.Context()), cur, name, "")
	return forms.Ok(r, map[string]any{"ok": true, "action": name})
}

func access(*web.Request) *web.Response { return web.Redirect("/settings") }

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/", show)
	r.Post("/", action)
	r.Get("/access", access)
}

func RegisterAPI(r *routing.Router, s *services.Services) {
	broadcast := live.NewBroadcast(live.Config{Name: "live", Interval: tickInterval, Unchanged: unchangedFrame}, liveFrame(s))
	r.Get("/overview/stream", func(req *web.Request) *web.Response { return overviewStream(broadcast, req) })
}
