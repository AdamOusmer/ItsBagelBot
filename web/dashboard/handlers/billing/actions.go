// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing

import (
	"errors"
	"net/http"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"go.uber.org/zap"

	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"

	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

type checkoutPlan string

const (
	planMonthly checkoutPlan = "monthly"
	planSingle  checkoutPlan = "single"
	planGift    checkoutPlan = "gift"
)

type checkoutResult string

const (
	resultUnavailable checkoutResult = "unavailable"
	resultRejected    checkoutResult = "rejected"
	resultBlocked     checkoutResult = "blocked"
	resultRedirected  checkoutResult = "redirected"
)

const (
	packageSubscription = "subscription"
	packageSingle       = "single"
)

var premiumHeldErrors = []string{"that user already has premium", "that account already has premium coverage"}

type actor struct{ id, login string }

type denial struct {
	status  int
	message string
}

type failure struct {
	plan   checkoutPlan
	result checkoutResult
	status int
	data   map[string]any
}

type checkoutForm struct {
	Plan      string `json:"plan"`
	Recipient string `json:"recipient"`
	Message   string `json:"message"`
}

func say(r *web.Request, message string) string {
	return actionerrors.Translate(services.From(r.Context()).Catalog, middleware.RequestLocale(r), message)
}

func refuse(r *web.Request, status int, message string) *denial {
	return &denial{status: status, message: say(r, message)}
}

func billingActor(s *session.Session) (actor, bool) {
	if s.DelegateOf == "" {
		return actor{id: s.UserID, login: s.Login}, true
	}
	if !slices.Contains(s.Sections, sectionBilling) {
		return actor{}, false
	}
	login := s.DelegateLogin
	if login == "" {
		login = s.Login
	}
	return actor{id: s.DelegateOf, login: login}, true
}

func authorize(r *web.Request) (actor, *denial) {
	current := session.Current(r)
	if current == nil {
		return actor{}, refuse(r, http.StatusUnauthorized, "Not signed in.")
	}
	who, ok := billingActor(current)
	if !ok {
		return actor{}, refuse(r, http.StatusForbidden, "You do not have access to manage billing.")
	}
	return who, nil
}

func subscribePlan(raw string) checkoutPlan {
	if raw == string(planMonthly) {
		return planMonthly
	}
	return planSingle
}

func packageOf(plan checkoutPlan) string {
	if plan == planMonthly {
		return packageSubscription
	}
	return packageSingle
}

func asRefusal(err error) *rpc.Error {
	var refusal *rpc.Error
	if errors.As(err, &refusal) {
		return refusal
	}
	return nil
}

func checkoutError(err error) checkoutResult {
	refusal := asRefusal(err)
	switch {
	case refusal == nil:
		return resultRejected
	case refusal.Code == rpc.CodeUnavailable:
		return resultUnavailable
	case slices.Contains(premiumHeldErrors, refusal.Message):
		return resultBlocked
	}
	return resultRejected
}

func coverageResult(status int) checkoutResult {
	if status == http.StatusConflict {
		return resultBlocked
	}
	return resultRejected
}

func checkoutFailure(r *web.Request, f failure) *web.Response {
	services.From(r.Context()).Count("billing.checkout", string(f.plan), string(f.result))
	return forms.Fail(r, f.status, f.data)
}

func external(r *web.Request, location string) *web.Response {
	if r.Header.Get("X-Inertia") != "" {
		return inertia.Location(location)
	}
	return web.Redirect(location).WithStatus(http.StatusSeeOther)
}

func checkoutRedirect(r *web.Request, plan checkoutPlan, location string) *web.Response {
	services.From(r.Context()).Count("billing.checkout", string(plan), string(resultRedirected))
	return external(r, location)
}

func unverified(r *web.Request) *denial {
	return refuse(r, http.StatusBadGateway, "Could not verify the current plan. Try again in a moment.")
}

func premiumHeld(r *web.Request, ownerID string) *denial {
	held := loadBoard(r.Context(), services.From(r.Context()), ownerID)
	if held.uncertain() {
		return unverified(r)
	}
	if held.account.Status == "free" && !hasPendingPrize(held.prizes) {
		return nil
	}
	return refuse(r, http.StatusConflict, "This account already has Premium coverage. Subscribing again is blocked while the current prize or plan is being reconciled.")
}

func tebexSubscriptionMissing(r *web.Request, ownerID string) *denial {
	state, err := readState(services.From(r.Context()), r.Context(), ownerID)
	if err != nil {
		return unverified(r)
	}
	if state.Status == "paid" && state.Source == "tebex" {
		return nil
	}
	return refuse(r, http.StatusConflict, "There is no Tebex subscription to cancel for this account.")
}

func subscribe(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	form, _ := r.Bind[checkoutForm]()
	plan := subscribePlan(form.Plan)
	who, denied := authorize(r)
	if denied != nil {
		return checkoutFailure(r, failure{plan, resultRejected, denied.status, map[string]any{"error": denied.message}})
	}
	if blocked := premiumHeld(r, who.id); blocked != nil {
		return checkoutFailure(r, failure{plan, coverageResult(blocked.status), blocked.status, map[string]any{"error": blocked.message}})
	}
	request := transactionsrpc.BasketCreateRequest{UserID: who.id, Username: who.login, IPAddress: r.IP(), PackageType: packageOf(plan)}
	basket, err := createBasket(svc, r.Context(), request)
	if err != nil {
		svc.Log.Error("billing basket create failed", zap.Error(err))
	}
	if basket.CheckoutURL != "" {
		return checkoutRedirect(r, plan, basket.CheckoutURL)
	}
	result := resultUnavailable
	if err != nil {
		result = checkoutError(err)
	}
	return checkoutFailure(r, failure{plan, result, http.StatusServiceUnavailable, map[string]any{"error": say(r, "Subscriptions are not available right now.")}})
}

func cancel(r *web.Request) *web.Response {
	who, denied := authorize(r)
	if denied != nil {
		return forms.Fail(r, denied.status, map[string]any{"error": denied.message})
	}
	target := billingLinks(services.From(r.Context())).CancelURL
	if target == nil {
		return forms.Fail(r, http.StatusServiceUnavailable, map[string]any{"error": say(r, "Subscription management is not available right now.")})
	}
	if blocked := tebexSubscriptionMissing(r, who.id); blocked != nil {
		return forms.Fail(r, blocked.status, map[string]any{"error": blocked.message})
	}
	return external(r, *target)
}

func action(r *web.Request) *web.Response {
	switch forms.ActionName(r) {
	case "subscribe":
		return subscribe(r)
	case "gift":
		return gift(r)
	case "cancel":
		return cancel(r)
	}
	return web.Abort(http.StatusNotFound)
}
