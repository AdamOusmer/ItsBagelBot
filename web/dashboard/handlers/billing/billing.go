// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing

import (
	"context"
	"net/http"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/internal/domain/account"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/lazyprop"
	"ItsBagelBot/web/dashboard/services"
)

const sectionBilling = kit.SectionBilling

var (
	readState    = (*services.Services).BillingState
	createBasket = (*services.Services).CheckoutBasketCreate
	billingLinks = (*services.Services).BillingLinks
	readPrizes   = (*services.Services).GiveawayPrizes
	readTrial    = (*services.Services).TrialDays
)

var freeBilling = services.BillingState{Status: account.Free}

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/billing", show)
	r.Post("/billing", action)
	registerDemo(r)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/substate", subState)
}

type board struct {
	account       *services.BillingState
	prizes        []services.PrizeAward
	prizeDegraded bool
}

func (b board) uncertain() bool { return b.account == nil || b.prizeDegraded }

func loadBoard(ctx context.Context, svc *services.Services, userID string) board {
	var account services.BillingState
	var prizes []services.PrizeAward
	var accountErr, prizeErr error
	var wg sync.WaitGroup
	wg.Go(func() { account, accountErr = readState(svc, ctx, userID) })
	wg.Go(func() { prizes, prizeErr = readPrizes(svc, ctx, userID) })
	wg.Wait()
	if prizeErr != nil || prizes == nil {
		prizes = []services.PrizeAward{}
	}
	loaded := board{prizes: prizes, prizeDegraded: prizeErr != nil}
	if accountErr == nil {
		loaded.account = &account
	}
	return loaded
}

type page struct {
	board
	trialDays int
}

func loadPage(ctx context.Context, svc *services.Services, userID string) page {
	var loaded page
	var trialErr error
	var wg sync.WaitGroup
	wg.Go(func() { loaded.board = loadBoard(ctx, svc, userID) })
	wg.Go(func() { loaded.trialDays, trialErr = readTrial(svc, ctx, userID) })
	wg.Wait()
	if trialErr != nil {
		svc.Log.Warn("trial offer read failed", zap.Error(trialErr))
	}
	return loaded
}

func countUpsellClick(r *web.Request, current *session.Session) {
	if current.DelegateOf != "" || r.URL.Query().Get("from") != "overview" {
		return
	}
	services.From(r.Context()).Count("upsell.clicks", "overview")
}

func show(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	current := session.Current(r)
	if current == nil {
		return web.Redirect("/login")
	}
	if refused := gate.GateSection(current, sectionBilling); refused != nil {
		return refused
	}
	countUpsellClick(r, current)
	data := sync.OnceValue(func() page { return loadPage(r.Context(), svc, current.EffectiveID()) })
	return inertia.Render("Billing", inertia.Props{
		"account":       lazyprop.Pick(data, func(p page) *services.BillingState { return p.account }),
		"links":         billingLinks(svc),
		"degraded":      lazyprop.Pick(data, func(p page) bool { return p.account == nil }),
		"autostart":     r.URL.Query().Get("subscribe") == "1",
		"prizes":        lazyprop.Pick(data, func(p page) []services.PrizeAward { return p.prizes }),
		"prizeDegraded": lazyprop.Pick(data, func(p page) bool { return p.prizeDegraded }),
		"trialDays":     lazyprop.Pick(data, func(p page) int { return p.trialDays }),
	})
}

func connectionBody(sub services.ChannelSubState, reply *usersrpc.StateGetReply) map[string]any {
	body := map[string]any{"state": sub.State, "error": sub.Error, "checkedAt": sub.CheckedAt, "chatDrop": sub.ChatDrop}
	if sub.Verification != nil {
		body["verification"] = sub.Verification
	}
	if reply != nil {
		body["lifecycle"] = reply.Lifecycle
		body["lifecycleRevision"] = reply.StateRevision
		body["accountCreatedAt"] = reply.AccountCreatedAt
	}
	return body
}

func subState(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	current := session.Current(r)
	if current != nil && current.DelegateOf != "" {
		return web.JSON(map[string]string{"state": "unknown", "error": "forbidden"}).WithStatus(http.StatusForbidden)
	}
	if current == nil {
		return web.JSON(map[string]string{"state": "unknown", "error": ""}).WithStatus(http.StatusUnauthorized)
	}
	var sub services.ChannelSubState
	var reply usersrpc.StateGetReply
	var replyErr error
	var wg sync.WaitGroup
	wg.Go(func() { sub = svc.ChannelSubState(r.Context(), current.UserID, services.SubStateOptions{}) })
	wg.Go(func() { reply, replyErr = svc.StateReply(r.Context(), current.UserID) })
	wg.Wait()
	if replyErr != nil {
		return web.JSON(connectionBody(sub, nil))
	}
	return web.JSON(connectionBody(sub, &reply))
}
