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

	"ItsBagelBot/web/admin/analyticsview"
	"ItsBagelBot/web/admin/services"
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

func TestClosedPeriodsAndLiveSeries(t *testing.T) {
	for _, tc := range []struct{ end, day, week, month string }{
		{"2027-01-01", "2026-12-31", "2026-12-21", "2026-12-01"},
		{"2027-03-01", "2027-02-28", "2027-02-22", "2027-02-01"},
	} {
		t.Run(tc.end, func(t *testing.T) {
			reads := services.AnalyticsReads{
				End: tc.end, Days: 7,
				Counters: services.AnalyticsRows{
					{Start: tc.end, Metric: "channels.active", Value: 95},
					{Start: tc.day, Metric: "channels.active", Value: 12},
					{Start: tc.end, Metric: "lifecycle", Dims: []string{"signup"}, Value: 6},
				},
				Week:  services.AnalyticsRows{{Start: tc.week, Metric: "channels.active", Value: 30}},
				Month: services.AnalyticsRows{{Start: tc.month, Metric: "channels.active", Value: 40}},
			}
			v := analyticsview.Build(reads)
			got := []string{v.Kpis[0].Value, v.Kpis[1].Value, v.Kpis[2].Value, v.Kpis[7].Value, v.Kpis[7].Delta.Key, v.Engagement.Active.Average, v.Engagement.Active.Peak}
			want := []string{"12", "30", "40", "6", "admin.analytics.delta.none", "12", "95"}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("closed periods and live data = %v, want %v", got, want)
			}
		})
	}
}

func TestAudienceMasksSmallGroupsBeforeCalculatingShares(t *testing.T) {
	const week = "2026-11-02"
	rows := services.AnalyticsRows{
		{Start: week, Metric: "channels.size", Dims: []string{"v10_49"}, Value: 4},
		{Start: week, Metric: "channels.size", Dims: []string{"v50_199"}, Value: 5},
		{Start: week, Metric: "channels.size", Dims: []string{"v200_999"}, Value: 15},
		{Start: "2026-11-09", Metric: "channels.size", Dims: []string{"v50_199"}, Value: 1000},
	}
	for _, days := range []int{1, 7, 30, 90, 365} {
		v := analyticsview.Build(services.AnalyticsReads{End: "2026-11-09", Days: days, Week: rows})
		got := make([]string, len(v.Audience.Sizes))
		for i, b := range v.Audience.Sizes {
			got[i] = b.ValueText
			if b.Secondary != nil {
				got[i] += " " + b.Secondary.Params["share"]
			}
		}
		want := []string{"<5", "<5", "5 25%", "15 75%", "<5"}
		if !reflect.DeepEqual(got, want) || v.Audience.Sizes[1].Value != 0 {
			t.Fatalf("%d days exposed sizes %+v", days, v.Audience.Sizes)
		}
	}
}

func TestRetentionSeparatesEmptyAndIncompleteWeeks(t *testing.T) {
	reads := services.AnalyticsReads{
		End: "2026-11-09", Days: 30,
		CohortDays: services.AnalyticsRows{
			{Start: "2026-10-07", Metric: "lifecycle", Dims: []string{"signup"}, Value: 30},
			{Start: "2026-10-12", Metric: "lifecycle", Dims: []string{"signup"}, Value: 12},
			{Start: "2026-10-14", Metric: "lifecycle", Dims: []string{"signup"}, Value: 8},
			{Start: "2026-10-15", Metric: "lifecycle", Dims: []string{"onboarded"}, Value: 9},
			{Start: "2026-11-09", Metric: "lifecycle", Dims: []string{"signup"}, Value: 5},
		},
		CohortWeeks: services.AnalyticsRows{
			{Start: "2026-10-12", Metric: "cohort.active", Dims: []string{"2026-W42"}, Value: 18},
			{Start: "2026-10-19", Metric: "cohort.active", Dims: []string{"2026-W42"}, Value: 10},
		},
	}
	want := []analyticsview.CohortLine{{Week: "2026-W42", Size: "20", Cells: []*analyticsview.CohortCell{
		{Percent: "90%", Count: "18", Heat: 0.9}, {Percent: "50%", Count: "10", Heat: 0.5},
		{Percent: "0%", Count: "0"}, {Percent: "0%", Count: "0"}, nil, nil, nil, nil,
	}}}
	if got := analyticsview.Build(reads).Retention.Rows; !reflect.DeepEqual(got, want) {
		t.Fatalf("retention = %+v", got)
	}
}

func TestLifecycleCoverageAndDormancy(t *testing.T) {
	const end = "2026-11-21"
	reads := services.AnalyticsReads{End: end, Days: 7}
	for _, event := range []struct {
		day, kind string
		n         int64
	}{
		{"2026-11-17", "bot_disabled", 5}, {"2026-11-18", "revoked", 2}, {"2026-11-18", "dormant", 1},
		{"2026-11-19", "unbanned", 1}, {"2026-11-20", "woke", 1}, {"2026-11-20", "bot_enabled", 1},
		{"2026-11-20", "account_deleted", 1}, {"2026-11-20", "signup", 9},
	} {
		reads.Counters = append(reads.Counters, analyticsview.Row{Start: event.day, Metric: "lifecycle", Dims: []string{event.kind}, Value: event.n})
	}
	growth := analyticsview.Build(reads).Growth
	want := []analyticsview.Fact{{Key: "stopped", Value: "3"}, {Key: "restarted", Value: "2"}, {Key: "netStops", Value: "-1"}}
	if len(growth.Stops.Points) != 4 || !reflect.DeepEqual(growth.Stops.Facts, want) {
		t.Fatalf("stops = %+v", growth.Stops)
	}
	if growth.GainLoss.Net != 6 || growth.Dormant.Facts[2].Value != "1" {
		t.Fatalf("growth = %+v", growth)
	}
}

func TestAnalyticsKeepsMetricPopulationsSeparate(t *testing.T) {
	const end = "2026-11-09"
	const day = "2026-11-03"
	reads := services.AnalyticsReads{End: end, Days: 30, Counters: services.AnalyticsRows{
		{Start: day, Metric: "command.uses", Dims: []string{"!hello"}, Value: 40},
		{Start: day, Metric: "command.uses", Dims: []string{"custom"}, Value: 999},
		{Start: day, Metric: "provider.calls", Dims: []string{"weather", "ok"}, Value: 7},
		{Start: day, Metric: "provider.calls", Dims: []string{"weather", "timeout"}, Value: 2},
		{Start: day, Metric: "provider.calls", Dims: []string{"weather", "limited"}, Value: 4},
		{Start: day, Metric: "provider.calls", Dims: []string{"music", "ok"}, Value: 2},
		{Start: day, Metric: "recipe.runs", Dims: []string{"command", "ok"}, Value: 6},
		{Start: day, Metric: "recipe.runs", Dims: []string{"command", "failed"}, Value: 2},
		{Start: day, Metric: "recipe.runs", Dims: []string{"command", "partial"}, Value: 2},
		{Start: "2026-10-01", Metric: "recipe.runs", Dims: []string{"command", "failed"}, Value: 100},
		{Start: day, Metric: "dashboard.views", Dims: []string{"commands", "owner"}, Value: 8},
		{Start: day, Metric: "dashboard.views", Dims: []string{"commands", "delegate"}, Value: 2},
	}, Week: services.AnalyticsRows{
		{Start: "2026-11-02", Metric: "command.channels", Dims: []string{"!hello"}, Value: 20},
	}, Levels: services.AnalyticsRows{
		{Start: end, Metric: "accounts.total", Dims: []string{"free"}, Value: 100},
		{Start: end, Metric: "modules.defaults", Dims: []string{"music"}, Value: 1},
		{Start: end, Metric: "modules.rows", Dims: []string{"music", "off"}, Value: 4},
	}}
	view := analyticsview.Build(reads)
	for _, tc := range []struct {
		name      string
		got, want [][]string
	}{
		{"built-in", cells(view.Commands.BuiltIn), [][]string{{"!hello", "40", "40", "20", "2.0"}}},
		{"providers", cells(view.Reliability.Providers), [][]string{{"weather", "13", "46%"}, {"music", "2", "0%"}}},
		{"recipe outcomes", cells(view.Recipes.Outcomes)[:1], [][]string{{"command", "10", "6", "20%"}}},
		{"default modules", cells(view.Features.Modules), [][]string{{"music", "96", "96%", "0", "0%", "0", "0", "0", "0"}}},
	} {
		if !reflect.DeepEqual(tc.got, tc.want) {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
	bar := view.Features.Dashboard[0]
	if bar.Value != 10 || !reflect.DeepEqual(bar.Secondary.Params, map[string]string{"owner": "8", "delegate": "2"}) {
		t.Fatalf("dashboard = %+v", bar)
	}
}

func TestAnalyticsDoesNotReuseOlderPeriods(t *testing.T) {
	v := analyticsview.Build(services.AnalyticsReads{
		End: "2026-11-16", Days: 30,
		Counters: services.AnalyticsRows{{Start: "2026-11-14", Metric: "channels.active", Value: 10}},
		Week:     services.AnalyticsRows{{Start: "2026-11-02", Metric: "channels.active", Value: 12}},
		Month:    services.AnalyticsRows{{Start: "2026-09-01", Metric: "channels.active", Value: 20}},
	})
	for _, kpi := range v.Kpis[:3] {
		if kpi.Value != "0" || kpi.Delta.Params["delta"] != "-100%" {
			t.Errorf("missing closed period = %+v", kpi)
		}
	}
}

func TestAnalyticsCheckoutAndAccountShares(t *testing.T) {
	const day = "2026-11-09"
	empty := services.AnalyticsReads{End: day, Days: 7}
	reads := empty
	reads.Counters = services.AnalyticsRows{
		{Start: day, Metric: "billing.checkout", Dims: []string{"monthly", "redirected"}, Value: 10},
		{Start: day, Metric: "billing.checkout", Dims: []string{"monthly", "blocked"}, Value: 2},
		{Start: day, Metric: "billing.events", Dims: []string{"activate"}, Value: 4},
		{Start: day, Metric: "songs.requests", Dims: []string{"queued"}, Value: 8},
		{Start: day, Metric: "songs.requests", Dims: []string{"not_found"}, Value: 2},
	}
	reads.Levels = services.AnalyticsRows{
		{Start: day, Metric: "accounts.total", Value: 100},
		{Start: day, Metric: "accounts.delegating", Value: 12},
	}
	for _, tc := range []struct {
		reads services.AnalyticsReads
		want  []string
	}{
		{empty, []string{"-", "-", "-"}},
		{reads, []string{"40%", "12%", "80%"}},
	} {
		v := analyticsview.Build(tc.reads)
		got := []string{v.Revenue.CheckoutFacts[2].Value, v.Audience.Delegating[1].Value, v.Reliability.SongFacts[0].Value}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("shares = %v, want %v", got, tc.want)
		}
	}
}
