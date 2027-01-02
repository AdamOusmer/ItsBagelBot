//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

//go:embed demo_copy/*.json
var demoCopy embed.FS

const (
	demoPrice    = 7
	demoCurrency = "CAD"
	demoTimeForm = "2006-01-02T15:04:05.000Z"
)

type demoTransaction struct {
	ID        string
	Kind      string
	Plan      string
	Recipient string
	Amount    int
	Currency  string
	At        string
}

var demo = struct {
	sync.Mutex
	account      services.BillingState
	transactions []demoTransaction
}{account: freeBilling}

func init() {
	readState = demoState
	createBasket = demoBasket
	billingLinks = demoLinks
	readPrizes = demoPrizes
	readTrial = demoTrial
}

func demoTrial(*services.Services, context.Context, string) (int, error) {
	return transactionsrpc.TrialDays, nil
}

func demoState(*services.Services, context.Context, string) (services.BillingState, error) {
	demo.Lock()
	defer demo.Unlock()
	return demo.account, nil
}

func demoLinks(svc *services.Services) services.BillingLinks {
	target := svc.Config.Origin + "/billing"
	return services.BillingLinks{CancelURL: &target}
}

func demoPrizes(*services.Services, context.Context, string) ([]services.PrizeAward, error) {
	return nil, nil
}

func demoBasket(svc *services.Services, _ context.Context, req transactionsrpc.BasketCreateRequest) (services.CheckoutBasket, error) {
	kind, plan := "premium", string(planSingle)
	if req.RecipientUsername != "" {
		kind = "gift"
	}
	if req.PackageType == packageSubscription {
		plan = string(planMonthly)
	}
	query := "kind=" + url.QueryEscape(kind) + "&plan=" + url.QueryEscape(plan)
	if kind == "gift" {
		query += "&recipient=" + url.QueryEscape(req.RecipientUsername)
	}
	return services.CheckoutBasket{Ident: "demo-basket", CheckoutURL: svc.Config.Origin + "/billing/demo-checkout?" + query, RecipientLogin: req.RecipientUsername}, nil
}

func demoCheckoutComplete(plan checkoutPlan) {
	demo.Lock()
	defer demo.Unlock()
	expires := time.Now().Add(30 * 24 * time.Hour).UTC().Format(demoTimeForm)
	account := services.BillingState{Active: true, Status: "paid", ExpiresAt: &expires, Source: "tebex"}
	if plan == planMonthly {
		ref := "tbx-r-demo"
		account.SubscriptionRef = &ref
	}
	demo.account = account
}

func demoRecordTransaction(tx demoTransaction) {
	demo.Lock()
	defer demo.Unlock()
	tx.ID = fmt.Sprintf("demo-tx-%d", len(demo.transactions)+1)
	tx.Amount, tx.Currency, tx.At = demoPrice, demoCurrency, time.Now().UTC().Format(demoTimeForm)
	demo.transactions = append(demo.transactions, tx)
}

func readDemoKind(raw string) string {
	if raw == "gift" {
		return "gift"
	}
	return "premium"
}

func demoCopyFor(r *web.Request) map[string]string {
	name := "demo_copy/" + string(middleware.RequestLocale(r)) + ".json"
	raw, err := demoCopy.ReadFile(name)
	if err != nil {
		raw, _ = demoCopy.ReadFile("demo_copy/en.json")
	}
	strings := map[string]string{}
	_ = json.Unmarshal(raw, &strings)
	return strings
}

func demoShow(r *web.Request) *web.Response {
	query := r.URL.Query()
	kind := readDemoKind(query.Get("kind"))
	recipient := ""
	if kind == "gift" {
		recipient = query.Get("recipient")
	}
	return inertia.Render("BillingDemoCheckout", inertia.Props{
		"plan": subscribePlan(query.Get("plan")), "kind": kind, "recipient": recipient, "copy": demoCopyFor(r),
	})
}

type demoPayForm struct {
	Plan      string `json:"plan"`
	Kind      string `json:"kind"`
	Recipient string `json:"recipient"`
}

func demoPay(r *web.Request) *web.Response {
	if forms.ActionName(r) != "pay" {
		return web.Abort(http.StatusNotFound)
	}
	form, _ := r.Bind[demoPayForm]()
	plan, kind, recipient := subscribePlan(form.Plan), readDemoKind(form.Kind), ""
	if kind == "gift" {
		recipient = form.Recipient
	}
	if kind == "premium" {
		demoCheckoutComplete(plan)
	}
	demoRecordTransaction(demoTransaction{Kind: kind, Plan: string(plan), Recipient: recipient})
	return web.Redirect("/billing?checkout=complete").WithStatus(http.StatusSeeOther)
}

func registerDemo(r *routing.Router) {
	r.Get("/billing/demo-checkout", demoShow)
	r.Post("/billing/demo-checkout", demoPay)
}
