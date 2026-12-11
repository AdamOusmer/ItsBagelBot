// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview

import (
	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"

	"ItsBagelBot/web/laravel-admin/services"
)

type Panel[T any] struct {
	View     T    `json:"view"`
	Degraded bool `json:"degraded"`
}

func Build(r services.AnalyticsReads) View {
	c := newCtx(readSet{
		end: dayKey(r.End), days: r.Days, counters: r.Counters, levels: r.Levels, week: r.Week,
		month: r.Month, cohortWeeks: r.CohortWeeks, cohortDays: r.CohortDays,
	})
	return View{
		Empty:       c.isEmpty(),
		Period:      Period{Start: string(c.cur.from), End: string(c.cur.to)},
		Kpis:        c.kpis(),
		Growth:      c.growth(),
		Engagement:  c.engagement(),
		Retention:   c.retention(),
		Revenue:     c.revenue(),
		Features:    c.features(),
		Commands:    c.commands(),
		Audience:    c.audience(),
		Community:   c.community(),
		Recipes:     c.recipes(),
		Reliability: c.reliability(),
	}
}

func (c ctx) isEmpty() bool {
	r := c.r
	return len(r.counters)+len(r.levels)+len(r.week)+len(r.month)+len(r.cohortWeeks)+len(r.cohortDays) == 0
}

type DonationsView struct {
	Totals     DataTable `json:"totals"`
	TotalFacts []Fact    `json:"totalFacts"`
	Months     DataTable `json:"months"`
	Kinds      []Bar     `json:"kinds"`
}

var (
	donationKinds = []string{"donation", "subscription", "commission", "shop_order"}
	totalColumns  = []string{"gross", "payments", "average", "recurring", "recurringShare", "previousGross", "grossChange"}
	monthColumns  = []string{"currency", "gross", "payments"}
)

func totalRow(t transactionsrpc.DonationTotal) TableRow {
	cash := func(cents int64) string { return money(countNum(cents), currencyCode(t.Currency)) }
	average := "-"
	if t.Payments != 0 {
		average = cash(int64(jsRound(jsFloat(float64(t.GrossCents) / float64(t.Payments)))))
	}
	growth := "-"
	if c := relativeChange(countNum(t.GrossCents), countNum(t.PreviousGrossCents)); c != nil {
		growth = c.text
	}
	return tableRow(rowID(t.Currency), textName(t.Currency),
		cash(t.GrossCents), fmtCount(countNum(t.Payments)), average, cash(t.RecurringCents),
		pct(countNum(t.RecurringCents), countNum(t.GrossCents)), cash(t.PreviousGrossCents), growth)
}

func monthRow(m transactionsrpc.DonationMonth) TableRow {
	return tableRow(rowID(m.Month+":"+m.Currency), textName(m.Month), m.Currency, money(countNum(m.GrossCents), currencyCode(m.Currency)), fmtCount(countNum(m.Payments)))
}

func kindBars(kinds []transactionsrpc.DonationKind) []Bar {
	paid := counts{}
	var all int64
	for _, k := range kinds {
		paid[k.Kind] = int64(k.Payments)
		all += int64(k.Payments)
	}
	out := make([]Bar, len(donationKinds))
	for i, kind := range donationKinds {
		value := paid[kind]
		out[i] = Bar{
			ID: kind, Name: keyName("admin.analytics.dim.donation." + kind), Value: value, ValueText: fmtCount(countNum(value)),
			Secondary: &Phrase{Key: "admin.analytics.share.ofTotal", Params: map[string]string{"share": pct(countNum(value), countNum(all))}},
		}
	}
	return out
}

func BuildDonations(reply transactionsrpc.DonationsReply) DonationsView {
	var firstSubscriptions int64
	totals := make([]TableRow, len(reply.Totals))
	for i, t := range reply.Totals {
		firstSubscriptions += int64(t.FirstSubscriptions)
		totals[i] = totalRow(t)
	}
	months := make([]TableRow, len(reply.Months))
	for i, m := range reply.Months {
		months[i] = monthRow(m)
	}
	last := "-"
	if reply.LastPaymentAt != nil {
		last = dateLabel(dayKey(reply.LastPaymentAt.Format(dayLayout)))
	}
	return DonationsView{
		Totals:     DataTable{Columns: totalColumns, Rows: totals},
		TotalFacts: facts("newSubscribers", fmtCount(countNum(firstSubscriptions)), "lastDonation", last),
		Months:     DataTable{Columns: monthColumns, Rows: months},
		Kinds:      kindBars(reply.Kinds),
	}
}
