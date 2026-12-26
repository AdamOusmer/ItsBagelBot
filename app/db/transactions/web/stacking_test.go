// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
)

func oneTimeEvent(kind, transaction, created, at string) string {
	return `{"id":"` + kind + transaction + `","type":"` + kind + `","date":"` + at + `T00:00:00Z","subject":{"transaction_id":"` + transaction +
		`","created_at":"` + created + `T00:00:00Z",` + subjectCustom + `}}`
}

func TestPurchasesAtTheSameTimeStack(t *testing.T) {
	first := oneTimeEvent("payment.completed", "tbx-a", "2026-07-01", "2026-07-01")
	second := oneTimeEvent("payment.completed", "tbx-b", "2026-07-02", "2026-07-02")
	opened := oneTimeEvent("payment.dispute.opened", "tbx-a", "2026-07-01", "2026-07-03")
	for _, tc := range []struct {
		name  string
		posts []string
		want  string
	}{
		{"one purchase", []string{first}, "2026-08-01"},
		{"the second adds its whole month", []string{first, second}, "2026-09-01"},
		{"delivered swapped", []string{second, first}, "2026-09-01"},
		{"a purchase after the first one ended starts on its own day", []string{first, oneTimeEvent("payment.completed", "tbx-c", "2026-09-10", "2026-09-10")}, "2026-10-10"},
		{"the first is refunded", []string{first, second, oneTimeEvent("payment.refunded", "tbx-a", "2026-07-01", "2026-07-05")}, "2026-08-02"},
		{"the second is refunded in its own month", []string{first, second, oneTimeEvent("payment.refunded", "tbx-b", "2026-07-02", "2026-08-10")}, "2026-08-01"},
		{"the first is refunded after its month", []string{first, second, oneTimeEvent("payment.refunded", "tbx-a", "2026-07-01", "2026-08-10")}, "2026-09-01"},
		{"a dispute of the first is won after its month", []string{first, second, opened, oneTimeEvent("payment.dispute.won", "tbx-a", "2026-07-01", "2026-08-10")}, "2026-09-01"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			app := newTestApp(store)
			for _, body := range tc.posts {
				require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			}
			sent := store.changes[len(store.changes)-1]
			end := sent.ExpiresAt
			if sent.Action == billingrpc.ActionRevoke {
				end = sent.OtherPaidUntil
			}
			assert.Equal(t, tc.want, end.Format(time.DateOnly))
		})
	}
}
