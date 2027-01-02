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

	"ItsBagelBot/internal/domain/account"
	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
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

const (
	premiumCovered     = "This account already has Premium coverage. Subscribing again is blocked while the current prize or plan is being reconciled."
	agreementMayCharge = "This account has a Tebex subscription that may still charge. Open Manage subscription to check or cancel it."
	checkoutClosed     = "Subscriptions are not available right now."
)

var premiumHeldErrors = []string{"that user already has premium", "that account already has premium coverage"}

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

func authorize(r *web.Request) (string, *denial) {
	current := session.Current(r)
	if current == nil {
		return "", refuse(r, http.StatusUnauthorized, "Not signed in.")
	}
	if !session.HasOwnerAccess(current) && !slices.Contains(current.Sections, string(sectionBilling)) {
		return "", refuse(r, http.StatusForbidden, "You do not have access to manage billing.")
	}
	return current.EffectiveID(), nil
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

func premiumHeld(r *web.Request, held board) *denial {
	if held.uncertain() {
		return unverified(r)
	}
	if held.account.Status == account.Free && !hasUndeliveredPrize(held.prizes) {
		return nil
	}
	return refuse(r, http.StatusConflict, premiumCovered)
}

func managedByTebex(state services.BillingState) bool {
	if state.SubscriptionRef != nil {
		return true
	}
	return state.Status == account.Paid && state.Source == string(account.SourceTebex)
}

func tebexSubscriptionMissing(r *web.Request, ownerID string) *denial {
	state, err := readState(services.From(r.Context()), r.Context(), ownerID)
	if err != nil {
		return unverified(r)
	}
	if managedByTebex(state) {
		return nil
	}
	return refuse(r, http.StatusConflict, "There is no Tebex subscription to cancel for this account.")
}

func basketFailure(state services.BillingState, err error) (checkoutResult, string) {
	if err == nil {
		return resultUnavailable, checkoutClosed
	}
	result := checkoutError(err)
	if result != resultBlocked {
		return result, checkoutClosed
	}
	if managedByTebex(state) {
		return result, agreementMayCharge
	}
	return result, premiumCovered
}

func subscribe(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	form, _ := r.Bind[checkoutForm]()
	plan := subscribePlan(form.Plan)
	ownerID, denied := authorize(r)
	if denied != nil {
		return checkoutFailure(r, failure{plan, resultRejected, denied.status, map[string]any{"error": denied.message}})
	}
	held := loadBoard(r.Context(), svc, ownerID)
	if blocked := premiumHeld(r, held); blocked != nil {
		return checkoutFailure(r, failure{plan, coverageResult(blocked.status), blocked.status, map[string]any{"error": blocked.message}})
	}
	request := transactionsrpc.BasketCreateRequest{UserID: ownerID, IPAddress: r.IP(), PackageType: packageOf(plan)}
	basket, err := createBasket(svc, r.Context(), request)
	if err != nil {
		svc.Log.Error("billing basket create failed", zap.Error(err))
	}
	if basket.CheckoutURL != "" {
		return checkoutRedirect(r, plan, basket.CheckoutURL)
	}
	result, message := basketFailure(*held.account, err)
	return checkoutFailure(r, failure{plan, result, http.StatusServiceUnavailable, map[string]any{"error": say(r, message)}})
}

func cancel(r *web.Request) *web.Response {
	ownerID, denied := authorize(r)
	if denied != nil {
		return forms.Fail(r, denied.status, map[string]any{"error": denied.message})
	}
	target := billingLinks(services.From(r.Context())).CancelURL
	if target == nil {
		return forms.Fail(r, http.StatusServiceUnavailable, map[string]any{"error": say(r, "Subscription management is not available right now.")})
	}
	if blocked := tebexSubscriptionMissing(r, ownerID); blocked != nil {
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
