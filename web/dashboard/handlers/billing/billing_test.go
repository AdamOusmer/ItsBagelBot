// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	checkoutLink = `"checkout_url":"https://checkout.example/basket"`
	basketOK     = `{"ident":"b1",` + checkoutLink + `}`
)

type rig struct {
	*tests.Rig
	svc    *services.Services
	client *laraveltest.Client
}

func (g *rig) answer(t *testing.T, subject, reply string) {
	t.Helper()
	g.Answer(t, subject, reply)
}

func (g *rig) seen(subject string) []string { return g.Seen(subject) }

func (g *rig) sentBasket(t *testing.T) transactionsrpc.BasketCreateRequest {
	t.Helper()
	requests := g.seen(g.svc.Config.Subjects.Transactions + ".basket_create")
	var sent transactionsrpc.BasketCreateRequest
	if len(requests) != 1 || json.Unmarshal([]byte(requests[0]), &sent) != nil {
		t.Fatalf("basket requests = %v", requests)
	}
	return sent
}

func newRig(t *testing.T, edit func(*session.Session)) *rig {
	t.Helper()
	base := tests.NewRig(t, edit)
	return &rig{Rig: base, svc: base.Svc, client: base.Client}
}

func (g *rig) stub(t *testing.T, status string, prizes bool, basket string) {
	t.Helper()
	g.stubState(t, fmt.Sprintf(`{"status":%q,"active":true}`, status), prizes, basket)
}

func (g *rig) stubState(t *testing.T, stateReply string, prizes bool, basket string) {
	t.Helper()
	subjects := g.svc.Config.Subjects
	g.AnswerState(t, stateReply)
	awards := `{}`
	if prizes {
		awards = `{"awards":[{"id":"a1","state":"needs_review","prize_months":1,"retry_count":0}]}`
	}
	g.answer(t, "rpc.transactions.giveaways.mine", awards)
	if basket != "" {
		g.answer(t, subjects.Transactions+".basket_create", basket)
	}
}

func (g *rig) count(t *testing.T, plan, result string) int64 {
	t.Helper()
	ctx := g.client.Context()
	if err := g.svc.Analytics.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	key := "an:c:" + time.Now().UTC().Format("20060102")
	cmd := g.svc.Valkey.B().Hget().Key(key).Field("billing.checkout|" + plan + "|" + result).Build()
	n, _ := g.svc.Valkey.Do(ctx, cmd).AsInt64()
	return n
}

type checkoutCase struct {
	name    string
	action  string
	plan    string
	status  string
	prize   bool
	stateIs string
	basket  string
	form    map[string]string
	result  string
	http    int
}

func refusal(code, message string) string {
	return fmt.Sprintf(`{"error":%q,"code":%q}`, message, code)
}

var checkoutCases = []checkoutCase{
	{name: "monthly redirects", action: "subscribe", plan: "monthly", basket: basketOK, result: "redirected", http: 303},
	{name: "single redirects", action: "subscribe", plan: "single", basket: basketOK, result: "redirected", http: 303},
	{name: "paid account blocked", action: "subscribe", plan: "monthly", status: "paid", basket: basketOK, result: "blocked", http: 409},
	{name: "pending prize blocked", action: "subscribe", plan: "single", prize: true, basket: basketOK, result: "blocked", http: 409},
	{name: "state failure", action: "subscribe", plan: "monthly", stateIs: refusal("internal", "state unavailable"), basket: basketOK, result: "rejected", http: 502},
	{name: "no checkout url", action: "subscribe", plan: "monthly", basket: `{"ident":"b1"}`, result: "unavailable", http: 503},
	{name: "provider unavailable", action: "subscribe", plan: "single", basket: refusal("unavailable", "provider down"), result: "unavailable", http: 503},
	{name: "refused", action: "subscribe", plan: "monthly", basket: refusal("invalid", "refused"), result: "rejected", http: 503},
	{name: "coverage refusal", action: "subscribe", plan: "monthly", basket: refusal("conflict", "that account already has premium coverage"), result: "blocked", http: 503},
	{name: "no ident", action: "subscribe", plan: "single", basket: `{}`, result: "rejected", http: 503},
	{name: "gift redirects", action: "gift", plan: "gift", basket: basketOK, form: map[string]string{"recipient": "recipient"}, result: "redirected", http: 303},
	{name: "gift without recipient", action: "gift", plan: "gift", basket: basketOK, form: map[string]string{"recipient": ""}, result: "rejected", http: 400},
	{name: "gift bad recipient", action: "gift", plan: "gift", basket: basketOK, form: map[string]string{"recipient": "bad recipient"}, result: "rejected", http: 400},
	{name: "gift recipient with two ats", action: "gift", plan: "gift", basket: basketOK, form: map[string]string{"recipient": "@@recipient"}, result: "rejected", http: 400},
	{name: "gift note with link", action: "gift", plan: "gift", basket: basketOK, form: map[string]string{"recipient": "recipient", "message": "https://example.com"}, result: "rejected", http: 400},
	{name: "gift refused", action: "gift", plan: "gift", basket: refusal("conflict", "refused"), form: map[string]string{"recipient": "recipient"}, result: "rejected", http: 409},
	{name: "gift provider unavailable", action: "gift", plan: "gift", basket: refusal("unavailable", "provider down"), form: map[string]string{"recipient": "recipient"}, result: "unavailable", http: 409},
	{name: "gift recipient has premium", action: "gift", plan: "gift", basket: refusal("invalid", "that user already has premium"), form: map[string]string{"recipient": "recipient"}, result: "blocked", http: 409},
	{name: "gift recipient covered", action: "gift", plan: "gift", basket: refusal("conflict", "that account already has premium coverage"), form: map[string]string{"recipient": "recipient"}, result: "blocked", http: 409},
	{name: "gift without ident", action: "gift", plan: "gift", basket: `{}`, form: map[string]string{"recipient": "recipient"}, result: "rejected", http: 502},
	{name: "gift without url", action: "gift", plan: "gift", basket: `{"ident":"b1"}`, form: map[string]string{"recipient": "recipient"}, result: "unavailable", http: 502},
}

func TestCheckoutActions(t *testing.T) {
	for _, c := range checkoutCases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, nil)
			stateReply := c.stateIs
			if stateReply == "" {
				stateReply = fmt.Sprintf(`{"status":%q,"active":true}`, cmp.Or(c.status, "free"))
			}
			g.stubState(t, stateReply, c.prize, c.basket)
			before := g.count(t, c.plan, c.result)
			body := map[string]string{"plan": c.plan}
			for key, value := range c.form {
				body[key] = value
			}
			res := g.client.PostJSON("/billing?/"+c.action, body)
			res.AssertStatus(c.http)
			if after := g.count(t, c.plan, c.result); after-before != 1 {
				t.Errorf("billing.checkout|%s|%s moved by %d, want 1", c.plan, c.result, after-before)
			}
		})
	}
}

func TestRefusedSubscribeExplainsWhy(t *testing.T) {
	covered := refusal("conflict", "that account already has premium coverage")
	for _, c := range []struct{ name, state, basket, message string }{
		{"stored agreement", `{"status":"free","subscription_ref":"tbx-r-1"}`, covered, "subscriptionStillRunning"},
		{"other coverage", `{"status":"free"}`, covered, "premiumAlreadyHeld"},
		{"provider down beside a stored agreement", `{"status":"free","subscription_ref":"tbx-r-1"}`, refusal("unavailable", "provider down"), "subscriptionsUnavailable"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, nil)
			g.stubState(t, c.state, false, c.basket)
			want := g.svc.Catalog.Translate(kit.DefaultLocale, "serverErrors."+c.message, nil)
			g.client.PostJSON("/billing?/subscribe", map[string]string{"plan": "monthly"}).
				AssertStatus(503).AssertJSON(map[string]any{"error": want})
		})
	}
}

func TestStaleCheckoutDoesNotOpenABasket(t *testing.T) {
	g := newRig(t, nil)
	g.stub(t, "free", false, basketOK)
	for _, header := range []string{"", g.UID} {
		client := g.client.WithHeader("X-Dashboard-Board", header)
		client.PostJSON("/billing?/subscribe&board=previous", map[string]string{"plan": "monthly"}).AssertStatus(409)
	}
	if sent := g.seen(g.svc.Config.Subjects.Transactions + ".basket_create"); len(sent) != 0 {
		t.Fatalf("basket requests = %v", sent)
	}
}

func TestRedirectsGoToTheBasket(t *testing.T) {
	g := newRig(t, nil)
	g.stub(t, "free", false, basketOK)
	g.client.PostJSON("/billing?/subscribe", map[string]string{"plan": "monthly"}).AssertRedirect("https://checkout.example/basket")
}

func TestDeliveredPrizeLeavesCheckoutOpenOnAFreeAccount(t *testing.T) {
	for _, state := range []string{"scheduled", "active"} {
		t.Run(state, func(t *testing.T) {
			g := newRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			g.answer(t, "rpc.transactions.giveaways.mine", fmt.Sprintf(`{"awards":[{"id":"a1","state":%q,"prize_months":1}]}`, state))
			g.answer(t, g.svc.Config.Subjects.Transactions+".basket_create", basketOK)
			g.client.PostJSON("/billing?/subscribe", map[string]string{"plan": "single"}).AssertRedirect("https://checkout.example/basket")
		})
	}
}

func TestStaffViewAsOpensCheckoutForTheViewedAccount(t *testing.T) {
	g := newRig(t, func(s *session.Session) { s.ImpersonatorID, s.ImpersonatorLogin = "9", "staff" })
	g.stub(t, "free", false, basketOK)
	g.client.PostJSON("/billing?/subscribe", map[string]string{"plan": "monthly"}).AssertStatus(303)
	sent := g.sentBasket(t)
	if got := sent.UserID; got != g.UID {
		t.Errorf("basket owner = %v", got)
	}
}

func TestDelegateWithBillingAccessChecksOutForTheOwner(t *testing.T) {
	owner := consoletest.UniqueID()
	g := newRig(t, func(s *session.Session) {
		s.DelegateOf, s.DelegateLogin, s.Sections = owner, "owner", []string{"billing"}
	})
	g.stub(t, "free", false, basketOK)
	g.client.PostJSON("/billing?/subscribe", map[string]string{"plan": "single"}).AssertStatus(303)
	sent := g.sentBasket(t)
	if got := [2]string{sent.UserID, sent.PackageType}; got != [2]string{owner, "single"} {
		t.Errorf("basket = %v", got)
	}
}

func TestGiftRejectionKeepsTheSubmittedForm(t *testing.T) {
	g := newRig(t, nil)
	g.stub(t, "free", false, refusal("conflict", "refused"))
	g.client.PostJSON("/billing?/gift", map[string]string{"recipient": "recipient", "message": "a gift"}).
		AssertStatus(409).
		AssertHeader(forms.ResultHeader, "failure").
		AssertJSON(map[string]any{"gift": true, "error": "refused", "recipient": "recipient", "message": "a gift"})
}

func TestCancelNeedsATebexSubscription(t *testing.T) {
	t.Setenv("TEBEX_CANCEL_URL", "https://manage.example/cancel")
	cases := []struct {
		name, state string
		status      int
	}{
		{"free account", `{"status":"free"}`, 409},
		{"admin grant", `{"status":"paid","source":"admin"}`, 409},
		{"admin grant beside a running agreement", `{"status":"paid","source":"admin","subscription_ref":"tbx-r-1"}`, 303},
		{"free account beside a running agreement", `{"status":"free","subscription_ref":"tbx-r-1"}`, 303},
		{"tebex subscriber", `{"status":"paid","source":"tebex"}`, 303},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, nil)
			g.AnswerState(t, c.state)
			g.client.PostJSON("/billing?/cancel", map[string]string{}).AssertStatus(c.status)
		})
	}
}

func TestCancelWithoutAManagementLink(t *testing.T) {
	t.Setenv("TEBEX_CANCEL_URL", "http://insecure.example/cancel")
	g := newRig(t, nil)
	g.AnswerState(t, `{"status":"paid","source":"tebex"}`)
	g.client.PostJSON("/billing?/cancel", map[string]string{}).AssertStatus(503)
}

func TestUnknownActionIsNotFound(t *testing.T) {
	g := newRig(t, nil)
	g.stub(t, "free", false, "")
	g.client.PostJSON("/billing?/refund", map[string]string{}).AssertNotFound()
}

func TestBillingPageProps(t *testing.T) {
	g := newRig(t, nil)
	g.stub(t, "paid", true, "")
	g.client.Get("/billing?subscribe=1").AssertOK().AssertInertia("Billing").
		AssertProp("account.status", "paid").AssertProp("degraded", false).
		AssertProp("autostart", true).AssertProp("prizes.0.state", "needs_review")
}

func TestBillingPageShowsTheTrialOffer(t *testing.T) {
	for _, c := range []struct {
		name, offer string
		days        int
	}{
		{"eligible", `{"trial_days":14}`, 14},
		{"already billed", `{"trial_days":0}`, 0},
		{"offer unavailable", refusal("unavailable", "down"), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, nil)
			g.stub(t, "free", false, "")
			g.answer(t, g.svc.Config.Subjects.Transactions+".trial_offer", c.offer)
			g.client.Get("/billing").AssertOK().AssertInertia("Billing").
				AssertProp("account.status", "free").AssertProp("trialDays", c.days)
		})
	}
}

func TestBillingPageSeparatesPlanAndPrizeFailures(t *testing.T) {
	cases := []struct {
		name, state, prizes string
		account             any
		degraded, prizeDown bool
	}{
		{"plan unknown", refusal("internal", "down"), `{}`, nil, true, false},
		{"prizes unknown", `{"status":"free","active":true}`, refusal("internal", "down"), "free", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, nil)
			g.AnswerState(t, c.state)
			g.answer(t, "rpc.transactions.giveaways.mine", c.prizes)
			res := g.client.Get("/billing").AssertOK().AssertInertia("Billing").
				AssertProp("degraded", c.degraded).AssertProp("prizeDegraded", c.prizeDown)
			if c.account == nil {
				res.AssertProp("account", nil)
				return
			}
			res.AssertProp("account.status", c.account)
		})
	}
}

func TestSubscribeWaitsForAKnownPlan(t *testing.T) {
	g := newRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.answer(t, "rpc.transactions.giveaways.mine", refusal("internal", "down"))
	g.answer(t, g.svc.Config.Subjects.Transactions+".basket_create", basketOK)
	g.client.PostJSON("/billing?/subscribe", map[string]string{"plan": "monthly"}).AssertStatus(502)
	if sent := g.seen(g.svc.Config.Subjects.Transactions + ".basket_create"); len(sent) != 0 {
		t.Errorf("basket requests = %v", sent)
	}
}

func TestSubStateReportsConnectionAndLifecycle(t *testing.T) {
	g := newRig(t, nil)
	subjects := g.svc.Config.Subjects
	g.answer(t, subjects.OutgressRPC+".channel.get", `{"found":true,"channel":{"sub_state":"ok","sub_error":"","sub_checked_at":"2026-01-02T03:04:05Z"}}`)
	g.answer(t, subjects.Dashboard+".state_get", `{"status":"free","lifecycle":null,"state_revision":4,"account_created_at":1700}`)
	g.client.GetJSON("/substate").AssertOK().AssertJSON(map[string]any{
		"state": "ok", "error": "", "checkedAt": "2026-01-02T03:04:05Z", "lifecycle": nil, "lifecycleRevision": 4, "accountCreatedAt": 1700,
	})
}

func TestSubStateReportsRecentBlockedReplies(t *testing.T) {
	for _, c := range []struct {
		name  string
		isMod bool
		age   time.Duration
		want  string
	}{
		{"recent", false, time.Hour, "followers_only_mode"},
		{"bot is a moderator", true, time.Hour, ""},
		{"older than a day", false, 25 * time.Hour, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, nil)
			g.AnswerState(t, `{"status":"free"}`)
			g.answer(t, g.svc.Config.Subjects.OutgressRPC+".channel.get", fmt.Sprintf(
				`{"found":true,"channel":{"sub_state":"ok","is_mod":%t,"chat_drop_code":"followers_only_mode","chat_dropped_at":%q}}`,
				c.isMod, time.Now().Add(-c.age).Format(time.RFC3339)))
			g.client.GetJSON("/substate").AssertOK().AssertJSON(map[string]any{"chatDrop": c.want})
		})
	}
}

func TestSubStateWithoutBackends(t *testing.T) {
	g := newRig(t, nil)
	g.answer(t, g.svc.Config.Subjects.Dashboard+".state_get", refusal("internal", "down"))
	g.client.GetJSON("/substate").AssertOK().AssertJSON(map[string]any{"state": "unknown", "error": ""}).AssertJSONMissingPath("lifecycle")
}

func TestChannelSubStateRequests(t *testing.T) {
	cases := []struct {
		name    string
		opts    services.SubStateOptions
		reply   string
		request string
		state   string
	}{
		{"plain read", services.SubStateOptions{}, `{"found":true,"channel":{"sub_state":"ok"}}`, `{"broadcaster_id":"1001"}`, "ok"},
		{"verify and repair", services.SubStateOptions{Verify: true, Repair: true}, `{"found":true,"channel":{"sub_state":"pending"},"verification":{"expected":4,"present":3,"repairing":true}}`, `{"broadcaster_id":"1001","verify":true,"repair":true}`, "pending"},
		{"unrecognized state", services.SubStateOptions{Verify: true}, `{"found":true,"channel":{"sub_state":""},"verification":{"expected":4,"present":4,"repairing":false}}`, `{"broadcaster_id":"1001","verify":true}`, "unknown"},
		{"not found", services.SubStateOptions{}, `{"found":false}`, `{"broadcaster_id":"1001"}`, "unknown"},
		{"refusal", services.SubStateOptions{}, refusal("internal", "down"), `{"broadcaster_id":"1001"}`, "unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, nil)
			subject := g.svc.Config.Subjects.OutgressRPC + ".channel.get"
			g.answer(t, subject, c.reply)
			got := g.svc.ChannelSubState(g.client.Context(), "1001", c.opts)
			requests := g.seen(subject)
			if string(got.State) != c.state {
				t.Errorf("state %q, want %q", got.State, c.state)
			}
			if !slices.Equal(requests, []string{c.request}) {
				t.Errorf("requests %v, want %s", requests, c.request)
			}
		})
	}
}
