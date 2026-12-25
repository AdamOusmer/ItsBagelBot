// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"ItsBagelBot/app/db/transactions/tebex"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func giftCase(id, kind, subject string) string {
	return `{"id":"` + id + `","type":"` + kind + `","date":"2026-07-02T00:00:00Z","subject":` + subject + `}`
}

func signedGift(t *testing.T, userID uint64, note string) string {
	t.Helper()
	custom := tebex.BasketSpec{UserID: userID, GiftedByID: 804932984, GiftMessage: note}.Attribution(testSecret)

	raw, err := codec.Marshal(custom)
	require.NoError(t, err)
	return string(raw)
}

func TestUntrustedGiftKeepsRecipient(t *testing.T) {
	signed := signedGift(t, 111, "hi")
	for _, tc := range []struct {
		name, fields, reason string
		claimed              uint64
	}{
		{"conflicting senders", `"custom":{"user_id":111,"gifted_by":5},"products":[{"custom":{"gifted_by":"6"}}]`, "unsigned", 5},
		{"malformed sender", `"custom":{"user_id":111,"gifted_by":"login"}`, "invalid_gifter", 0},
		{"unsigned sender", `"custom":{"user_id":"111","gifted_by":"804932984","gifted_by_login":"spoof","gift_message":"hi"}`, "unsigned", 804932984},
		{"changed recipient", `"custom":` + strings.Replace(signedGift(t, 222, "hi"), `"222"`, `"111"`, 1), "bad_sig", 804932984},
		{"changed sender", `"custom":` + strings.Replace(signed, "804932984", "111222", 1), "bad_sig", 111222},
		{"changed message", `"custom":` + strings.Replace(signed, "hi", "bye", 1), "bad_sig", 804932984},
		{"mixed products", `"custom":` + signed + `,"products":[{"custom":{"gifted_by":"7"}}]`, "missing_user_id", 7},
		{"conflicting signed notes", `"custom":` + signed + `,"products":[{"custom":` + signedGift(t, 111, "other") + `}]`, "conflict", 804932984},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			core, logs := observer.New(zap.WarnLevel)
			app := New(store, Config{WebhookSecret: testSecret, ApplyBilling: applyFor(store), NotifyGift: func(context.Context, GiftNotice) error { t.Error("sent unverified gift notification"); return nil }}, zap.New(core))
			body := webhookEvent("payment.completed", `{"transaction_id":"gift",`+tc.fields+`}`)
			require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			require.Len(t, store.changes, 1)
			change := store.changes[0]
			assert.Equal(t, [2]uint64{111, 0}, [2]uint64{change.UserID, change.GifterID})
			entries := logs.FilterMessage("discarded unverified gift attribution").All()
			require.Len(t, entries, 1)
			assert.Equal(t, map[string]any{"webhook_id": "evt-1", "transaction_id": "gift", "user_id": uint64(111), "claimed_gifted_by": tc.claimed, "reason": tc.reason}, entries[0].ContextMap())
		})
	}
}

func TestGiftNotifications(t *testing.T) {
	idsOnly := giftCase("evt-ids", "payment.completed", `{"transaction_id":"tbx-gift-0","custom":`+signedGift(t, 111, "hi")+`}`)
	forgedLogin := strings.Replace(signedGift(t, 111, "happy streaming!"), "{", `{"gifted_by_login":"forged",`, 1)
	gift := giftCase("evt-gift", "payment.completed", `{"transaction_id":"tbx-gift-1","custom":`+forgedLogin+`}`)
	renewal := giftCase("evt-renew", "recurring-payment.renewed", `{"reference":"sub-1","last_payment":{"transaction_id":"tbx-gift-2","custom":`+signedGift(t, 111, "")+`}}`)
	self := giftCase("evt-self", "payment.completed", `{"transaction_id":"tbx-3","custom":{"user_id":"222"}}`)
	selfGift := giftCase("evt-selfgift", "payment.completed", `{"transaction_id":"tbx-4","custom":{"user_id":"333","gifted_by":"333","gifted_by_login":"me"}}`)
	failing := giftCase("evt-gift-fail", "payment.completed", `{"transaction_id":"tbx-5","custom":`+signedGift(t, 111, "")+`}`)
	refunded := giftCase("evt-gift-refund", "payment.refunded", `{"transaction_id":"tbx-6","custom":`+signedGift(t, 111, "")+`}`)
	for _, tc := range []struct {
		name        string
		bodies      []string
		notifyErr   error
		wantChanges int
		wantGifter  uint64
		wantNotices []GiftNotice
	}{
		{
			name: "accepts IDs without names", bodies: []string{idsOnly}, wantChanges: 1, wantGifter: 804932984,
			wantNotices: []GiftNotice{{WebhookID: "evt-ids", RecipientID: 111, GiftedByID: 804932984, GiftMessage: "hi"}},
		},
		{
			name: "notifies the recipient once", bodies: []string{gift}, wantChanges: 1, wantGifter: 804932984,
			wantNotices: []GiftNotice{{WebhookID: "evt-gift", RecipientID: 111, GiftedByID: 804932984, GiftMessage: "happy streaming!"}},
		},
		{name: "skips renewals and self purchases", bodies: []string{renewal, self, selfGift}, wantChanges: 3},
		{name: "keeps the sender on a refunded gift", bodies: []string{refunded}, wantChanges: 1, wantGifter: 804932984},
		{name: "does not fail the webhook when the notification fails", bodies: []string{failing}, notifyErr: context.DeadlineExceeded, wantChanges: 1, wantGifter: 804932984},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			var notices []GiftNotice
			app := New(store, Config{
				WebhookSecret: testSecret,
				ApplyBilling:  applyFor(store),
				NotifyGift: func(_ context.Context, n GiftNotice) error {
					if tc.notifyErr == nil {
						notices = append(notices, n)
					}
					return tc.notifyErr
				},
			}, nil)

			for _, body := range tc.bodies {
				assert.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			}

			require.Len(t, store.changes, tc.wantChanges)
			for _, change := range store.changes {
				assert.Equal(t, tc.wantGifter, change.GifterID)
			}
			assert.Equal(t, tc.wantNotices, notices)
		})
	}
}
