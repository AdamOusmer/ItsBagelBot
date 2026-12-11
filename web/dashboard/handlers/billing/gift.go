// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing

import (
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/web"
	"go.uber.org/zap"

	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"
	"ItsBagelBot/internal/domain/validate"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const maxGiftMessage = 280

var loginShape = regexp.MustCompile(`(?i)^[a-z0-9_]{1,25}$`)

type giftInput struct{ recipient, message string }

type giftCheck struct {
	failed  func(giftInput) bool
	message string
}

var giftChecks = []giftCheck{
	{func(g giftInput) bool { return g.recipient == "" }, "Enter the Twitch username to gift to."},
	{func(g giftInput) bool {
		return !loginShape.MatchString(strings.ToLower(strings.TrimLeft(g.recipient, "@")))
	}, "That does not look like a Twitch username."},
	{func(g giftInput) bool { return g.message != "" && validate.ContainsLink(g.message) }, "Gift notes can't contain links or web addresses. Please remove it and try again."},
}

func readGift(form checkoutForm) giftInput {
	message := kit.UTF16Prefix(strings.TrimSpace(form.Message), maxGiftMessage)
	return giftInput{recipient: strings.TrimSpace(form.Recipient), message: message}
}

func giftFailureOf(r *web.Request, g giftInput, outcome failure, message string) failure {
	outcome.plan = planGift
	outcome.data = map[string]any{"gift": true, "error": say(r, message), "recipient": g.recipient, "message": g.message}
	return outcome
}

func giftCheckout(r *web.Request, current *session.Session, g giftInput) (string, *failure) {
	svc := services.From(r.Context())
	request := transactionsrpc.BasketCreateRequest{UserID: current.UserID, Username: current.Login, RecipientUsername: g.recipient, IPAddress: r.IP(), GiftMessage: g.message}
	basket, err := createBasket(svc, r.Context(), request)
	if err == nil && basket.CheckoutURL != "" {
		return basket.CheckoutURL, nil
	}
	result := resultUnavailable
	if err != nil {
		result = checkoutError(err)
	}
	if refusal := asRefusal(err); refusal != nil {
		svc.Log.Warn("billing gift rejected", zap.String("user", current.UserID), zap.String("recipient", g.recipient), zap.Error(err))
		refused := giftFailureOf(r, g, failure{result: result, status: http.StatusConflict}, refusal.Message)
		return "", &refused
	}
	if err != nil {
		svc.Log.Error("billing gift basket create failed", zap.Error(err))
	}
	unavailable := giftFailureOf(r, g, failure{result: result, status: http.StatusBadGateway}, "Gifting is not available right now. Try again in a moment.")
	return "", &unavailable
}

func gift(r *web.Request) *web.Response {
	_, denied := authorize(r)
	if denied != nil {
		return checkoutFailure(r, failure{planGift, resultRejected, denied.status, map[string]any{"gift": true, "error": denied.message}})
	}
	form, _ := r.Bind[checkoutForm]()
	input := readGift(form)
	for _, check := range giftChecks {
		if check.failed(input) {
			return checkoutFailure(r, giftFailureOf(r, input, failure{result: resultRejected, status: http.StatusBadRequest}, check.message))
		}
	}
	target, failed := giftCheckout(r, session.Current(r), input)
	if failed != nil {
		return checkoutFailure(r, *failed)
	}
	return checkoutRedirect(r, planGift, target)
}
