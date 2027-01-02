// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/app/db/transactions/ent"
	"ItsBagelBot/app/db/transactions/ent/enttest"
	"ItsBagelBot/app/db/transactions/repository"
	"ItsBagelBot/app/db/transactions/tebex"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/internal/domain/rpc/giveaways"
	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/testdb"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func requestBasket(t *testing.T, nc *nats.Conn, req transactionsrpc.BasketCreateRequest) transactionsrpc.BasketCreateReply {
	t.Helper()
	payload, err := codec.Marshal(req)
	require.NoError(t, err)
	msg, err := nc.Request("checkout.basket_create", payload, 3*time.Second)
	require.NoError(t, err)
	var reply transactionsrpc.BasketCreateReply
	require.NoError(t, codec.Unmarshal(msg.Data, &reply))
	return reply
}

type checkoutProviderCall struct {
	path      string
	body      map[string]any
	leaseHeld bool
}

func checkoutProvider(t *testing.T, db *ent.Client, userID uint64, failPackage bool) (*tebex.Client, <-chan checkoutProviderCall) {
	t.Helper()
	calls := make(chan checkoutProviderCall, 8)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := codec.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		lease, err := db.GiveawayUserLease.Get(r.Context(), fmt.Sprintf("user:%d", userID))
		call := checkoutProviderCall{r.URL.Path, body, err == nil && lease.LeaseUntil.After(time.Now())}
		select {
		case calls <- call:
		default:
			t.Error("unexpected extra provider request")
		}
		if failPackage && r.URL.Path == "/api/baskets/basket/packages" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"ident":"basket","links":{"checkout":"https://checkout.example/basket"}}}`))
	}))
	t.Cleanup(provider.Close)
	client, err := tebex.New(tebex.Config{WebhookSecret: "webhook-secret", WebstoreToken: "store", PrivateKey: "private", PackageID: 42, TrialPackageID: 43, BaseURL: provider.URL})
	require.NoError(t, err)
	return client, calls
}

func requireCheckoutLeaseState(t *testing.T, guard *CheckoutGuard, db *ent.Client, held bool) {
	t.Helper()
	lease, err := db.GiveawayUserLease.Get(context.Background(), "user:7")
	require.NoError(t, err)
	require.Equal(t, held, lease.LeaseUntil.After(time.Now()), "only a preexisting owner's lease should remain held")
	if held {
		return
	}
	release, err := guard.Lease.AcquireUserLease(context.Background(), 7)
	require.NoError(t, err, "released lease can be reacquired immediately")
	release()
}

type checkoutCoverageFunc func(context.Context, uint64) (usersrpc.PremiumCoverage, error)

func (f checkoutCoverageFunc) Coverage(ctx context.Context, id uint64) (usersrpc.PremiumCoverage, error) {
	return f(ctx, id)
}

type checkoutBasketCase struct {
	name          string
	coverage      fakeCoverage
	award         bool
	heldLease     bool
	providerFails bool
	wantCode      domainrpc.Code
	wantError     string
	wantCalls     int
}

func saveAward(t *testing.T, db *ent.Client, userID uint64, state giveaways.AwardState) {
	t.Helper()
	_, err := db.GiveawayAward.Create().SetID("award").SetGiveawayID("campaign").SetDrawID("draw").SetUserID(userID).SetOrdinal(1).SetPrizeMonths(1).SetIntervalRule("calendar-month").SetState(string(state)).Save(t.Context())
	require.NoError(t, err)
}

func checkoutBasketGuard(t *testing.T, db *ent.Client, tc checkoutBasketCase) (*CheckoutGuard, <-chan bool) {
	t.Helper()
	ctx := context.Background()
	coverageChecks := make(chan bool, 8)
	guard := NewCheckoutGuard(db, checkoutCoverageFunc(func(ctx context.Context, id uint64) (usersrpc.PremiumCoverage, error) {
		lease, err := db.GiveawayUserLease.Get(ctx, "user:7")
		coverageChecks <- id == 7 && err == nil && lease.LeaseUntil.After(time.Now())
		return tc.coverage.Coverage(ctx, id)
	}), fakeAgreements{"tbx-r-7": {Status: "Active"}})
	if tc.award {
		saveAward(t, db, 7, giveaways.AwardSelected)
	}
	if tc.heldLease {
		release, err := guard.Lease.AcquireUserLease(ctx, 7)
		require.NoError(t, err)
		t.Cleanup(release)
	}
	return guard, coverageChecks
}

func requireCheckoutCoverageChecks(t *testing.T, coverageChecks <-chan bool, tc checkoutBasketCase) {
	t.Helper()
	if tc.award || tc.heldLease {
		require.Empty(t, coverageChecks, "lease acquisition and award checks must precede users coverage reads")
	} else {
		require.Len(t, coverageChecks, 1)
		require.True(t, <-coverageChecks, "coverage must be checked under the buyer's lease")
	}
}

func checkoutCalls(t *testing.T, calls <-chan checkoutProviderCall) (map[string]any, map[string]any) {
	t.Helper()
	require.Len(t, calls, 2)
	created, added := <-calls, <-calls
	require.True(t, created.leaseHeld && added.leaseHeld, "lease must cover both provider calls")
	require.Equal(t, "/api/accounts/store/baskets", created.path)
	require.NotContains(t, created.body, "username")
	return created.body, added.body
}

func TestCheckoutRPCBasketLeaseLifecycle(t *testing.T) {
	for _, tc := range []checkoutBasketCase{
		{name: "eligible buyer", wantCalls: 2},
		{name: "package addition fails", providerFails: true, wantCode: domainrpc.CodeUnavailable, wantError: "checkout is unavailable right now", wantCalls: 2},
		{name: "pending award", award: true, wantCode: domainrpc.CodeConflict, wantError: errAlreadyPremium.Error()},
		{name: "running agreement", coverage: storedAgreement("tbx-r-7"), wantCode: domainrpc.CodeConflict, wantError: errAlreadyPremium.Error()},
		{name: "coverage unavailable", coverage: fakeCoverage{err: errors.New("users down")}, wantCode: domainrpc.CodeUnavailable, wantError: "could not verify premium coverage"},
		{name: "checkout in progress", heldLease: true, wantCode: domainrpc.CodeConflict, wantError: errCheckoutInProgress.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := enttest.Open(t, testdb.Driver, testdb.MemDSN(testdb.Name(t.Name())))
			t.Cleanup(func() { _ = db.Close() })
			guard, coverageChecks := checkoutBasketGuard(t, db, tc)
			client, calls := checkoutProvider(t, db, 7, tc.providerFails)
			nc := testnats.Connect(t)
			require.NoError(t, SubscribeCheckout(bus.RPCWiring{NC: nc, Log: zap.NewNop()}, client, CheckoutConfig{Prefix: "checkout", Guard: guard}))
			reply := requestBasket(t, nc, transactionsrpc.BasketCreateRequest{UserID: "7", IPAddress: " 192.0.2.1 ", PackageType: "single"})
			require.Equal(t, tc.wantCode, reply.Code)
			require.Equal(t, tc.wantError, reply.Error)
			require.Len(t, calls, tc.wantCalls)
			requireCheckoutCoverageChecks(t, coverageChecks, tc)
			if tc.wantCalls != 0 {
				created, added := checkoutCalls(t, calls)
				require.Equal(t, map[string]any{"user_id": "7"}, created["custom"])
				require.Equal(t, "192.0.2.1", created["ip_address"])
				require.Equal(t, map[string]any{"package_id": float64(42), "quantity": float64(1), "type": "single"}, added)
			}
			if tc.wantError == "" {
				require.Equal(t, "basket", reply.Ident)
				require.Equal(t, "https://checkout.example/basket", reply.CheckoutURL)
			} else {
				require.Empty(t, reply.Ident)
				require.Empty(t, reply.CheckoutURL)
			}
			requireCheckoutLeaseState(t, guard, db, tc.heldLease)
		})
	}
}

type checkoutHarness struct {
	nc      *nats.Conn
	db      *ent.Client
	calls   <-chan checkoutProviderCall
	lookups chan usersrpc.AdminRequest
}

func newCheckoutHarness(t *testing.T, leaseUser uint64, lookup func(usersrpc.AdminRequest) usersrpc.AdminReply) *checkoutHarness {
	t.Helper()
	db := enttest.Open(t, testdb.Driver, testdb.MemDSN(testdb.Name(t.Name())))
	t.Cleanup(func() { _ = db.Close() })
	client, calls := checkoutProvider(t, db, leaseUser, false)
	nc := testnats.Connect(t)
	wiring := bus.RPCWiring{NC: nc, Log: zap.NewNop()}
	h := &checkoutHarness{nc: nc, db: db, calls: calls, lookups: make(chan usersrpc.AdminRequest, 8)}
	if lookup != nil {
		require.NoError(t, bus.Serve(wiring, "users.get", func(_ context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
			h.lookups <- req
			return lookup(req)
		}))
	}
	require.NoError(t, SubscribeCheckout(wiring, client, CheckoutConfig{Prefix: "checkout", UserGetSubject: "users.get", Guard: NewCheckoutGuard(db, fakeCoverage{}, nil), History: repository.NewTransactions(db)}))
	return h
}

func requestTrialOffer(t *testing.T, nc *nats.Conn, userID string) transactionsrpc.TrialOfferReply {
	t.Helper()
	reply, err := bus.RequestJSONTimeout[transactionsrpc.TrialOfferReply](t.Context(), nc, "checkout.trial_offer", transactionsrpc.TrialOfferRequest{UserID: userID}, 3*time.Second)
	require.NoError(t, err)
	return reply
}

func TestTrialIsOfferedOnlyToAccountsTebexNeverBilled(t *testing.T) {
	for _, tc := range []struct {
		name        string
		event       repository.WebhookEvent
		packageType string
		wantDays    int
		wantPackage float64
	}{
		{name: "new account on monthly", packageType: "subscription", wantDays: 14, wantPackage: 43},
		{name: "new account on one month", packageType: "single", wantDays: 14, wantPackage: 42},
		{name: "used its trial", event: repository.WebhookEvent{Type: "recurring-payment.trial.started", Status: repository.WebhookProcessed, UserID: 7}, packageType: "subscription", wantPackage: 42},
		{name: "another account was billed", event: repository.WebhookEvent{Type: "payment.completed", Status: repository.WebhookProcessed, UserID: 8}, packageType: "subscription", wantDays: 14, wantPackage: 43},
		{name: "a failed event is not a purchase", event: repository.WebhookEvent{Type: "payment.completed", Status: repository.WebhookFailed, UserID: 7}, packageType: "subscription", wantDays: 14, wantPackage: 43},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newCheckoutHarness(t, 7, nil)
			if tc.event.Type != "" {
				tc.event.ID = "evt"
				require.NoError(t, repository.NewTransactions(h.db).SaveWebhookEvent(t.Context(), tc.event))
			}
			require.Equal(t, tc.wantDays, requestTrialOffer(t, h.nc, "7").TrialDays)
			require.Empty(t, requestBasket(t, h.nc, transactionsrpc.BasketCreateRequest{UserID: "7", PackageType: tc.packageType}).Error)
			_, added := checkoutCalls(t, h.calls)
			require.Equal(t, map[string]any{"package_id": tc.wantPackage, "quantity": float64(1), "type": tc.packageType}, added)
		})
	}
}

func TestTrialIsNotOfferedWithoutATrialPackage(t *testing.T) {
	client, err := tebex.New(tebex.Config{WebstoreToken: "store", PackageID: 42})
	require.NoError(t, err)
	nc := testnats.Connect(t)
	require.NoError(t, SubscribeCheckout(bus.RPCWiring{NC: nc, Log: zap.NewNop()}, client, CheckoutConfig{Prefix: "checkout"}))
	require.Equal(t, transactionsrpc.TrialOfferReply{}, requestTrialOffer(t, nc, "7"))
}

func TestCheckoutStopsWhenTrialEligibilityIsUnknown(t *testing.T) {
	h := newCheckoutHarness(t, 7, nil)
	broken := enttest.Open(t, testdb.Driver, testdb.MemDSN(testdb.Name(t.Name()+"-history")))
	require.NoError(t, broken.Close())
	client, calls := checkoutProvider(t, h.db, 7, false)
	require.NoError(t, SubscribeCheckout(bus.RPCWiring{NC: h.nc, Log: zap.NewNop()}, client, CheckoutConfig{Prefix: "broken", Guard: NewCheckoutGuard(h.db, fakeCoverage{}, nil), History: repository.NewTransactions(broken)}))
	reply, err := bus.RequestJSONTimeout[transactionsrpc.BasketCreateReply](t.Context(), h.nc, "broken.basket_create", transactionsrpc.BasketCreateRequest{UserID: "7", PackageType: "subscription"}, 3*time.Second)
	require.ErrorContains(t, err, "checkout is unavailable right now")
	require.Empty(t, reply.CheckoutURL)
	require.Empty(t, calls, "an account promised a trial must not reach the paid package")
}

func (h *checkoutHarness) customOf(t *testing.T, call checkoutProviderCall) map[string]any {
	t.Helper()
	custom, ok := call.body["custom"].(map[string]any)
	require.True(t, ok)
	return custom
}

func eligibleRecipient(usersrpc.AdminRequest) usersrpc.AdminReply {
	return usersrpc.AdminReply{User: &usersrpc.AdminUserView{ID: 9, Username: "Recipient", Status: "free"}}
}

func TestCheckoutRPCGiftRecipientAndAttribution(t *testing.T) {
	for _, tc := range []struct {
		name          string
		view          *usersrpc.AdminUserView
		note          string
		unavailable   bool
		lookupRefusal domainrpc.Refusal
		wantError     string
		wantCode      domainrpc.Code
	}{
		{name: "eligible recipient", view: &usersrpc.AdminUserView{ID: 9, Username: "Recipient", Status: "free"}, note: "  Enjoy\x00\tpremium!  "},
		{name: "recipient without a Twitch ID", view: &usersrpc.AdminUserView{Username: "Recipient"}, wantCode: domainrpc.CodeInvalid, wantError: errRecipientNotEligible.Error()},
		{name: "self gift", view: &usersrpc.AdminUserView{ID: 7, Username: "Buyer"}, wantCode: domainrpc.CodeInvalid, wantError: "that is your own account — use Subscribe instead"},
		{name: "banned recipient", view: &usersrpc.AdminUserView{ID: 9, Banned: true}, wantCode: domainrpc.CodeInvalid, wantError: errRecipientNotEligible.Error()},
		{name: "premium recipient", view: &usersrpc.AdminUserView{ID: 9, Status: "PAID"}, wantCode: domainrpc.CodeConflict, wantError: errRecipientAlreadyPremium.Error()},
		{name: "unregistered recipient", wantCode: domainrpc.CodeInvalid, wantError: errRecipientNotRegistered.Error()},
		{name: "users reports missing recipient", lookupRefusal: domainrpc.Refused(domainrpc.CodeNotFound, "missing"), wantCode: domainrpc.CodeInvalid, wantError: errRecipientNotRegistered.Error()},
		{name: "users rejects lookup during outage", lookupRefusal: domainrpc.Refused(domainrpc.CodeInternal, "offline"), wantCode: domainrpc.CodeUnavailable, wantError: errRecipientLookup.Error()},
		{name: "recipient lookup unavailable", unavailable: true, wantCode: domainrpc.CodeUnavailable, wantError: errRecipientLookup.Error()},
		{name: "obfuscated gift link", view: &usersrpc.AdminUserView{ID: 9, Username: "Recipient"}, note: "visit example[.]com", wantCode: domainrpc.CodeInvalid, wantError: errGiftMessageLink.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var lookup func(usersrpc.AdminRequest) usersrpc.AdminReply
			if !tc.unavailable {
				lookup = func(usersrpc.AdminRequest) usersrpc.AdminReply {
					return usersrpc.AdminReply{User: tc.view, Refusal: tc.lookupRefusal}
				}
			}
			h := newCheckoutHarness(t, 9, lookup)
			reply := requestBasket(t, h.nc, transactionsrpc.BasketCreateRequest{UserID: "7", RecipientUsername: " @ReCiPiEnT ", IPAddress: "2001:db8::1", PackageType: "subscription", GiftMessage: tc.note})
			require.Equal(t, tc.wantError, reply.Error)
			if !tc.unavailable {
				require.Len(t, h.lookups, 1)
				require.Equal(t, "recipient", (<-h.lookups).Username)
			}
			if tc.wantError != "" {
				require.Equal(t, tc.wantCode, reply.Code)
				require.Empty(t, h.calls, "recipient refusal must not create a provider basket")
				count, err := h.db.GiveawayUserLease.Query().Count(t.Context())
				require.NoError(t, err)
				require.Zero(t, count, "recipient validation must precede acquiring a premium lease")
				return
			}
			require.Equal(t, "Recipient", reply.RecipientLogin)
			require.Equal(t, "basket", reply.Ident)
			require.Equal(t, "https://checkout.example/basket", reply.CheckoutURL)
			created, added := checkoutCalls(t, h.calls)
			spec := tebex.BasketSpec{UserID: 9, GiftedByID: 7, GiftMessage: "Enjoy premium!"}
			custom, ok := created["custom"].(map[string]any)
			require.True(t, ok)
			signature, _ := custom["sig"].(string)
			require.True(t, spec.ValidGift("webhook-secret", signature))
			require.Equal(t, map[string]any{"user_id": "9", "gifted_by": "7", "gift_message": "Enjoy premium!", "sig": signature}, custom)
			require.NotContains(t, created, "ip_address")
			require.Equal(t, "single", added["type"], "gifts must use a nonrecurring package")
			lease, err := h.db.GiveawayUserLease.Get(t.Context(), "user:9")
			require.NoError(t, err)
			require.False(t, lease.LeaseUntil.After(time.Now()), "recipient's lease must be released")
			count, err := h.db.GiveawayUserLease.Query().Count(t.Context())
			require.NoError(t, err)
			require.Equal(t, 1, count, "gift lease must belong to recipient, not buyer")
		})
	}
}

func TestCheckoutRPCWaitsOnlyForUndeliveredPrizes(t *testing.T) {
	for _, tc := range []struct {
		state     giveaways.AwardState
		wantError string
	}{
		{giveaways.AwardSelected, errAlreadyPremium.Error()},
		{giveaways.AwardPreparing, errAlreadyPremium.Error()},
		{giveaways.AwardNeedsReview, errAlreadyPremium.Error()},
		{giveaways.AwardScheduled, ""},
		{giveaways.AwardActive, ""},
		{giveaways.AwardCompleted, ""},
	} {
		t.Run(string(tc.state), func(t *testing.T) {
			h := newCheckoutHarness(t, 9, eligibleRecipient)
			saveAward(t, h.db, 9, tc.state)
			purchase := requestBasket(t, h.nc, transactionsrpc.BasketCreateRequest{UserID: "9", PackageType: "single"})
			require.Equal(t, tc.wantError, purchase.Error)
			gift := requestBasket(t, h.nc, transactionsrpc.BasketCreateRequest{UserID: "7", RecipientUsername: "recipient", PackageType: "single"})
			require.Equal(t, tc.wantError, gift.Error)
		})
	}
}

func TestCheckoutRPCGiftMessageIsSanitizedBeforeTheProvider(t *testing.T) {
	for _, tc := range []struct {
		name string
		note string
		want string
	}{
		{"trims surrounding space", "  hi there  ", "hi there"},
		{"keeps newlines", "line1\nline2", "line1\nline2"},
		{"turns tabs into spaces", "a\tb", "a b"},
		{"strips control characters", "hi\x00\x07 there", "hi there"},
		{"drops a blank note", "   ", ""},
		{"caps a note by runes", strings.Repeat("é", giftMessageMaxRunes+120), strings.Repeat("é", giftMessageMaxRunes)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newCheckoutHarness(t, 9, eligibleRecipient)
			reply := requestBasket(t, h.nc, transactionsrpc.BasketCreateRequest{UserID: "7", RecipientUsername: "recipient", PackageType: "single", GiftMessage: tc.note})
			require.Empty(t, reply.Error)
			created := <-h.calls
			custom := h.customOf(t, created)
			if tc.want == "" {
				require.NotContains(t, custom, "gift_message")
				return
			}
			require.Equal(t, tc.want, custom["gift_message"])
		})
	}
}

func TestCheckoutRPCGiftMessageLinksAreRefusedAfterSanitizing(t *testing.T) {
	for _, tc := range []struct {
		note    string
		blocked bool
	}{
		{"visit example.com now", true},
		{"go to example . com", true},
		{"hey\x00example[.]com", true},
		{"ping me user (at) gmail dot com", true},
		{"thanks so much, enjoy premium!", false},
		{"see you at 3 p.m.", false},
	} {
		t.Run(tc.note, func(t *testing.T) {
			h := newCheckoutHarness(t, 9, eligibleRecipient)
			reply := requestBasket(t, h.nc, transactionsrpc.BasketCreateRequest{UserID: "7", RecipientUsername: "recipient", PackageType: "single", GiftMessage: tc.note})
			if tc.blocked {
				require.Equal(t, errGiftMessageLink.Error(), reply.Error)
				require.Empty(t, h.calls)
				return
			}
			require.Empty(t, reply.Error)
		})
	}
}

func TestCheckoutRPCRejectsUnattributableBaskets(t *testing.T) {
	for _, req := range []transactionsrpc.BasketCreateRequest{
		{UserID: "0"}, {UserID: "not_a_twitch_id"}, {UserID: "0", RecipientUsername: "recipient"}, {UserID: "7", RecipientUsername: " @ "},
	} {
		h := newCheckoutHarness(t, 7, eligibleRecipient)
		reply := requestBasket(t, h.nc, req)
		require.Equal(t, domainrpc.CodeInvalid, reply.Code)
		require.Empty(t, h.lookups)
		require.Empty(t, h.calls)
	}
}

func TestCheckoutRPCSubscriptionUsesOnlyTheTwitchID(t *testing.T) {
	h := newCheckoutHarness(t, 7, nil)
	msg, err := h.nc.Request("checkout.basket_create", []byte(`{"user_id":"7","username":"previous_login","package_type":"subscription"}`), 3*time.Second)
	require.NoError(t, err)
	require.Contains(t, string(msg.Data), "checkout_url")
	created, added := checkoutCalls(t, h.calls)
	require.Equal(t, map[string]any{"user_id": "7"}, created["custom"])
	require.Equal(t, "subscription", added["type"])
}

func TestCheckoutLeaseReleasePreservesNewOwner(t *testing.T) {
	ctx := context.Background()
	db := enttest.Open(t, testdb.Driver, testdb.MemDSN(testdb.Name(t.Name())))
	t.Cleanup(func() { _ = db.Close() })
	lease := entCheckoutLease{db: db}
	firstRelease, err := lease.AcquireUserLease(ctx, 7)
	require.NoError(t, err)
	_, err = lease.AcquireUserLease(ctx, 7)
	require.EqualError(t, err, "user checkout already in progress")
	firstRelease()
	secondRelease, err := lease.AcquireUserLease(ctx, 7)
	require.NoError(t, err)
	defer secondRelease()
	current, err := db.GiveawayUserLease.Get(ctx, "user:7")
	require.NoError(t, err)
	firstRelease()
	afterStaleRelease, err := db.GiveawayUserLease.Get(ctx, "user:7")
	require.NoError(t, err)
	require.Equal(t, current.Owner, afterStaleRelease.Owner)
	require.Equal(t, current.LeaseUntil, afterStaleRelease.LeaseUntil, "an old cleanup must not expire a newer owner's lease")
	_, err = lease.AcquireUserLease(ctx, 7)
	require.EqualError(t, err, "user checkout already in progress")
}
