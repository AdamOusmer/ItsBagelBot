// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/laravel-admin/analyticsview"
	"ItsBagelBot/web/laravel-admin/services"
)

func cells(table analyticsview.DataTable) [][]string {
	out := [][]string{}
	for _, row := range table.Rows {
		line := []string{row.ID}
		for _, cell := range row.Cells {
			line = append(line, cell.Text)
		}
		out = append(out, line)
	}
	return out
}

// Original: web/admin/src/lib/donations-view.test.ts.
func TestBuildDonationsFormatsMoneyAndKinds(t *testing.T) {
	last := time.Date(2026, 11, 15, 23, 10, 0, 0, time.UTC)
	view := analyticsview.BuildDonations(transactionsrpc.DonationsReply{
		Totals: []transactionsrpc.DonationTotal{
			{Currency: "USD", GrossCents: 123_450, Payments: 3, RecurringCents: 30_000, FirstSubscriptions: 1, PreviousGrossCents: 100_000},
			{Currency: "EUR", GrossCents: 500, Payments: 1, FirstSubscriptions: 2},
		},
		Months:        []transactionsrpc.DonationMonth{{Month: "2026-11", Currency: "JPY", GrossCents: 50_000, Payments: 1}},
		Kinds:         []transactionsrpc.DonationKind{{Kind: "donation", Payments: 3}, {Kind: "subscription", Payments: 1}},
		LastPaymentAt: &last,
	})
	got := map[string]any{"totals": cells(view.Totals), "months": cells(view.Months), "facts": view.TotalFacts}
	want := map[string]any{
		"totals": [][]string{
			{"USD", "$1,234.50", "3", "$411.50", "$300.00", "24%", "$1,000.00", "+23%"},
			{"EUR", "€5.00", "1", "€5.00", "€0.00", "0%", "€0.00", "-"},
		},
		"months": [][]string{{"2026-11:JPY", "JPY", "¥500", "1"}},
		"facts":  []analyticsview.Fact{{Key: "newSubscribers", Value: "3"}, {Key: "lastDonation", Value: "Nov 15, 2026"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	kinds := view.Kinds
	if len(kinds) != 4 {
		t.Fatalf("kinds = %+v", kinds)
	}
	if kinds[0].Secondary.Params["share"] != "75%" || kinds[2].ValueText != "0" {
		t.Fatalf("kinds = %+v", kinds)
	}
}

func TestBuildDonationsRendersAnEmptyLedger(t *testing.T) {
	view := analyticsview.BuildDonations(transactionsrpc.DonationsReply{})
	if len(view.Totals.Rows) != 0 || len(view.Months.Rows) != 0 {
		t.Fatalf("view = %+v", view)
	}
	if view.TotalFacts[1].Value != "-" {
		t.Fatalf("view = %+v", view)
	}
}

func TestBuildAnalyticsOnNoRowsIsEmptyButComplete(t *testing.T) {
	window := services.NewAnalyticsWindow(30, time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC))
	view := analyticsview.Build(window.Empty())
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["empty"] != true || len(decoded["kpis"].([]any)) != 8 {
		t.Fatalf("view = %s", raw)
	}
	if period := decoded["period"].(map[string]any); period["start"] != "2026-11-11" {
		t.Fatalf("period = %v", period)
	}
}

func TestBuildAnalyticsSignupSeriesAndGainLoss(t *testing.T) {
	window := services.NewAnalyticsWindow(7, time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC))
	reads := window.Empty()
	reads.Counters = []usersrpc.AdminAnalyticsRow{
		{Start: "2026-12-08", Metric: "lifecycle", Dims: []string{"signup"}, Value: 4},
		{Start: "2026-12-09", Metric: "lifecycle", Dims: []string{"signup"}, Value: 2},
		{Start: "2026-12-09", Metric: "lifecycle", Dims: []string{"revoked"}, Value: 1},
	}
	view := analyticsview.Build(reads)
	gain := view.Growth.GainLoss
	if [4]int64{gain.Gained, gain.Lost, gain.Net, int64(len(gain.Points))} != [4]int64{6, 1, 5, 7} {
		t.Fatalf("gainLoss = %+v", gain)
	}
	if signups := view.Growth.Signups; signups.Peak != "4" || len(signups.Values) != 7 {
		t.Fatalf("signups = %+v", signups)
	}
	if view.Kpis[7].Key != "signups" || view.Kpis[7].Value != "6" {
		t.Fatalf("signups kpi = %+v", view.Kpis[7])
	}
}
