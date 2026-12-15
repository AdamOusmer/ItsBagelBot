// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loyalty

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

const (
	freshGameCookie = "bagel_loyalty_game_fresh"
	freshGameTTL    = 30 * time.Second

	freezeActionTimeout = 60 * time.Second
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/loyalty", showLoyalty)
	r.Post("/loyalty", loyaltyAction).Timeout(freezeActionTimeout)
	r.Get("/giveaways", showGiveaways)
	r.Post("/giveaways", giveawayAction)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/loyalty/status", status)
	r.Get("/giveaways/eligible", eligible)
	r.Get("/giveaways/live", live)
}

func noStore(res *web.Response) *web.Response {
	return res.WithHeader("Cache-Control", "no-store")
}

func gameCookie(set bool) *http.Cookie {
	fresh := cookie.Forget(freshGameCookie)
	if set {
		fresh = cookie.New(freshGameCookie, "1", freshGameTTL)
	}
	fresh.Path = "/loyalty"
	return fresh
}

type pageData struct {
	view    loyaltyView
	top     *services.StandingsPage
	freeze  *services.FreezeView
	raffle  *drawrpc.RaffleStatus
	games   []gameView
	freshed bool
}

func (p pageData) props() inertia.Props {
	rows := []services.Standing{}
	var topFreeze *services.FreezeStamp
	if p.top != nil {
		rows, topFreeze = p.top.Rows, p.top.Freeze
	}
	return inertia.Props{
		"enabled": p.view.Enabled, "config": p.view.Config, "disabledTriggers": p.view.DisabledTriggers,
		"top": rows, "topFreeze": topFreeze, "freeze": p.freeze, "raffle": p.raffle, "games": p.games,
	}
}

func blankProps() inertia.Props {
	props := pageData{games: gameSettings(nil)}.props()
	props["degraded"] = true
	return props
}

func ptrIfOK[T any](value T, err error) *T {
	if err != nil {
		return nil
	}
	return &value
}

func loadPage(r *web.Request, svc *services.Services, uid string) (pageData, error) {
	ctx := r.Context()
	page := pageData{freshed: r.CookieValue(freshGameCookie) != ""}
	var rows []contract.ModuleView
	var err error
	var wg sync.WaitGroup
	for _, read := range []func(){
		func() { page.top = ptrIfOK(svc.TopStandings(ctx, uid)) },
		func() { page.freeze, _ = svc.ReadFreeze(ctx, uid) },
		func() { rows, err = loyaltyRows(ctx, svc, uid, page.freshed) },
		func() { page.raffle = ptrIfOK(svc.RaffleStatus(ctx, uid)) },
	} {
		wg.Go(read)
	}
	wg.Wait()
	if err != nil {
		return pageData{}, err
	}
	page.view = loyaltyFromBlob(services.ModuleBlobFromRows(rows, catalog.ModLoyalty))
	page.games = gameSettings(rows)
	return page, nil
}

func showLoyalty(r *web.Request) *web.Response {
	cur := session.Current(r)
	if redirect := gate.GateModulePage(cur, catalog.ModLoyalty); redirect != nil {
		return redirect
	}
	if cur == nil {
		return web.Redirect("/login")
	}
	page, err := loadPage(r, services.From(r.Context()), cur.EffectiveID())
	if err != nil {
		return inertia.Render("Loyalty", blankProps())
	}
	res := inertia.Render("Loyalty", page.props())
	if page.freshed {
		res = res.WithCookie(gameCookie(false))
	}
	return res
}

func status(r *web.Request) *web.Response {
	cur := session.Current(r)
	if redirect := gate.GateModulePage(cur, catalog.ModLoyalty); redirect != nil {
		return redirect
	}
	if cur == nil {
		return noStore(web.JSON(nil).WithStatus(http.StatusUnauthorized))
	}
	return noStore(web.JSON(ptrIfOK(services.From(r.Context()).RaffleStatus(r.Context(), cur.EffectiveID()))))
}

func act(op, invalid string, run commands.ModuleMutation) func(*web.Request) *web.Response {
	return commands.ModuleAction(catalog.ModLoyalty, op, run, commands.ModuleActionOpts{Invalid: invalid})
}

var loyaltyActions = map[string]func(*web.Request) *web.Response{
	"toggle":       act("toggle", "Invalid settings.", toggle),
	"save":         act("save", "Invalid settings.", save),
	"triggers":     act("triggers", "Invalid settings.", triggers),
	"reset":        act("reset", "Invalid request.", reset),
	"freeze":       act("freeze", "Invalid request.", freeze),
	"unfreeze":     act("unfreeze", "", unfreeze),
	"gameSettings": saveGameSettings,
}

func loyaltyAction(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	if handle, ok := loyaltyActions[name]; ok {
		return handle(r)
	}
	return forms.UnknownAction(name)
}

func toggle(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	ctx, svc := call.Request.Context(), services.From(call.Request.Context())
	enabled := call.Form.Checked("is_enabled")
	if _, err := svc.SetModuleEnabled(ctx, call.UserID, catalog.ModLoyalty, enabled); err != nil {
		return commands.ModuleOutcome{}, err
	}
	if enabled {
		return commands.ModuleOutcome{Detail: "true"}, nil
	}
	return commands.ModuleOutcome{Detail: "false"}, svc.DisableChildren(ctx, call.UserID, catalog.ModLoyalty)
}

func save(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	ctx, svc := call.Request.Context(), services.From(call.Request.Context())
	config, ok, err := parseConfig(call.Form.Text("config"))
	if err != nil || !ok {
		return commands.ModuleOutcome{Invalid: true}, err
	}
	err = svc.PatchModuleConfig(ctx, call.UserID, catalog.ModLoyalty, config.partial())
	if rpc.CodeOf(err) == rpc.CodeConflict {
		stale := map[string]any{"ok": false, "conflict": true}
		return commands.ModuleOutcome{Refusal: &commands.ModuleRefusal{Status: http.StatusConflict, Data: stale}}, nil
	}
	detail := config.PointsName
	if detail == "" {
		detail = "points"
	}
	return commands.ModuleOutcome{Detail: detail}, err
}

func triggers(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	ctx, svc := call.Request.Context(), services.From(call.Request.Context())
	saved, err := writeLoyaltyTriggers(ctx, svc, call.UserID, call.Form.Text(catalog.DisabledTriggersKey))
	if saved == "" {
		saved = "all-on"
	}
	return commands.ModuleOutcome{Detail: saved}, err
}

func reset(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	if call.Form.Text("confirm") != "reset" {
		return commands.ModuleOutcome{Invalid: true}, nil
	}
	svc := services.From(call.Request.Context())
	total, err := svc.ResetPoints(call.Request.Context(), call.UserID)
	if rpc.CodeOf(err) == rpc.CodeConflict {
		frozen := map[string]any{"ok": false, "reason": "frozen"}
		return commands.ModuleOutcome{Refusal: &commands.ModuleRefusal{Status: http.StatusConflict, Data: frozen}}, nil
	}
	if err != nil {
		return commands.ModuleOutcome{}, err
	}
	svc.EdgePurger.ScheduleLeaderboardPurge(context.WithoutCancel(call.Request.Context()), call.UserID)
	return commands.ModuleOutcome{Detail: strconv.FormatInt(total, 10)}, nil
}

func validFreezeMinutes(minutes float64) bool {
	inRange := minutes >= 1 && minutes <= float64(catalog.FreezeMaxMinutes)
	return inRange && minutes == math.Trunc(minutes)
}

func freezeActor(call commands.ModuleCall) services.GiveawayActor {
	return services.GiveawayActor{UserID: call.UserID, ActorID: session.Current(call.Request).UserID}
}

func freeze(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	minutes := parseNumber(call.Form.Text("minutes"))
	if !validFreezeMinutes(minutes) {
		return commands.ModuleOutcome{Invalid: true}, nil
	}
	svc := services.From(call.Request.Context())
	err := svc.FreezeStandings(call.Request.Context(), freezeActor(call), int(minutes))
	return commands.ModuleOutcome{Detail: strconv.Itoa(int(minutes))}, err
}

func unfreeze(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	svc := services.From(call.Request.Context())
	return commands.ModuleOutcome{}, svc.UnfreezeStandings(call.Request.Context(), freezeActor(call))
}
