// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/web/admin/services"
)

type enumGroup string
type rowID string
type shareKey string
type kpiKey string

var enums = map[enumGroup][]string{
	"size":           {"v0_9", "v10_49", "v50_199", "v200_999", "v1kp"},
	"tick":           {"fired", "gated", "stopped", "floor", "blank", "refused"},
	"opt":            {"plain", "gated", "capped", "ends", "offline"},
	"rule":           {"ip_logger", "scam", "phish", "heuristic", "block_term", "lex_hate", "lex_harassment", "lex_sexual", "lex_profanity", "council_campaign", "repeat", "campaign", "shield_mode", "other"},
	"runtime":        {"active", "dormant", "blocked", "disabled", "recovering", "degraded"},
	"game":           {"raffle", "mraffle", "duel", "gamble"},
	"flow":           {"gamble", "duel_stake", "transfer", "adjust", "reward_grant", "raffle_payout"},
	"feature":        {"channelpoints", "govee", "hue"},
	"login":          {"started", "ok", "declined", "oauth", "state", "bot", "scope", "link", "retry", "banned"},
	"platform":       {"macos", "windows", "linux"},
	"lifecycle":      {"signup", "onboarded", "bot_enabled", "bot_disabled", "revoked", "chat_banned", "dormant", "account_deleted", "access_restored", "unbanned", "woke"},
	"billing":        {"activate", "cancel_requested", "cancel_aborted", "revoke", "payment_failed", "expired"},
	"tier":           {"free", "paid", "vip"},
	"source":         {"tebex", "admin", "giveaway", "vip"},
	"preset":         {"start-new", "integrate", "quiet", "import", "songs"},
	"link":           {"spotify", "govee", "hue", "fetch_key"},
	"page":           {"commands", "leaderboard", "songqueue"},
	"perm":           {"everyone", "sub", "vip", "mod", "lead_mod", "broadcaster"},
	"flag":           {"online_only", "aliased", "cooldown", "counter"},
	"trigger":        {"command", "event", "timer", "reward", "manual", "countdown"},
	"age":            {"d0", "d1", "d2_6", "d7_13", "d14_29", "d30p"},
	"block":          {"perm", "offline", "cooldown"},
	"song":           {"queued", "off", "perm", "offline", "not_found", "queue_full", "player_refused", "blocked", "banned"},
	"send":           {"chat", "helix"},
	"drop":           {"auth", "rejected", "exhausted", "chat_dropped"},
	"plan":           {"monthly", "single", "gift"},
	"onboard":        {"viewed", "consent_missing", "save_failed"},
	"overlaySection": catalog.Enum(catalog.KindOverlaySection),
	"overlayKind":    catalog.Enum(catalog.KindOverlayKind),
	"section":        {"overview", "commands", "flows", "automations", "modules", "timers", "loyalty", "counters", "quotes", "songqueue", "channelpoints", "govee", "hue", "voice", "overlays", "billing", "settings", "access"},
}

var roadmapEnums = []enumGroup{"tick", "opt", "rule", "runtime", "game", "flow", "feature", "login", "platform"}

type order int

const (
	orderValue order = iota
	orderNumeric
	orderKeep
)

type entry struct {
	id    string
	value int64
}

type barSpec struct {
	ids       []string
	enum      enumGroup
	order     order
	limit     int
	name      func(string) Name
	secondary func(value int64, index int, id string) *Phrase
}

type ctx struct {
	end                           dayKey
	days                          int
	cur, prev                     dateRange
	prevComplete                  bool
	tracked                       dayKey
	counters, levels, week, month map[metricName][]Row
	cohortWeeks, cohortDays       []Row
}

func byMetric(rows []Row) map[metricName][]Row {
	groups := make(map[metricName][]Row)
	for _, row := range rows {
		key := metricName(row.Metric)
		groups[key] = append(groups[key], row)
	}
	return groups
}

func trackingStart(counters []Row, fallback dayKey) dayKey {
	first, found := fallback, false
	for _, row := range counters {
		if row.Metric == "lifecycle" {
			continue
		}
		if !found || dayKey(row.Start) < first {
			first, found = dayKey(row.Start), true
		}
	}
	return first
}

func newCtx(r services.AnalyticsReads) ctx {
	end := dayKey(r.End)
	cur, prev := windowsOf(end, r.Days)
	first, _, hasRows := bounds(r.Counters)
	return ctx{
		end: end, days: r.Days, cur: cur, prev: prev,
		prevComplete: hasRows && first <= prev.from, tracked: trackingStart(r.Counters, cur.from),
		counters: byMetric(r.Counters), levels: byMetric(r.Levels),
		week: byMetric(r.Week), month: byMetric(r.Month),
		cohortWeeks: r.CohortWeeks, cohortDays: r.CohortDays,
	}
}

func (c ctx) since(rows []Row) dayKey {
	if first, _, ok := bounds(rows); ok && first < c.tracked {
		return first
	}
	return c.tracked
}

func (c ctx) daily(rows []Row) Series { return dailySeries(rows, c.cur, c.since(rows)) }

func (c ctx) counter(metric metricName) []Row { return inRange(c.counters[metric], c.cur) }

func (c ctx) level(metric metricName) []Row { return latest(c.levels[metric]) }

func (c ctx) weekly(metric metricName) []Row {
	return rowsAt(c.week[metric], lastClosedStart(c.end, unitWeek))
}

func facts(pairs ...string) []Fact {
	out := make([]Fact, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Fact{Key: pairs[i], Value: pairs[i+1]})
	}
	return out
}

func tableRow(id rowID, name Name, texts ...string) TableRow {
	cells := make([]TableCell, len(texts))
	for i, text := range texts {
		cells[i] = TableCell{Text: text}
	}
	return TableRow{ID: string(id), Name: name, Cells: cells}
}

func enumName(id string, group enumGroup) Name {
	if group == "" || !slices.Contains(enums[group], id) {
		return textName(id)
	}
	catalog := "dim"
	if slices.Contains(roadmapEnums, group) {
		catalog = "roadmap"
	}
	return keyName("admin.analytics." + catalog + "." + string(group) + "." + id)
}

func ofShare(name shareKey, whole countNum) func(int64, int, string) *Phrase {
	return func(value int64, _ int, _ string) *Phrase {
		return &Phrase{Key: "admin.analytics.share." + string(name), Params: map[string]string{"share": pct(countNum(value), whole)}}
	}
}

func sortEntries(entries []entry, by order) {
	switch by {
	case orderValue:
		slices.SortStableFunc(entries, byValue)
	case orderNumeric:
		slices.SortStableFunc(entries, func(a, b entry) int { return cmp.Compare(parseNumber(a.id), parseNumber(b.id)) })
	}
}

func byValue(a, b entry) int {
	if a.value != b.value {
		if b.value > a.value {
			return 1
		}
		return -1
	}
	return localeCompare(a.id, b.id)
}

func parseNumber(text string) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0
	}
	return n
}

func entriesOf(totals counts, ids []string) []entry {
	if ids == nil {
		out := make([]entry, 0, len(totals))
		for id, value := range totals {
			out = append(out, entry{id, value})
		}
		return out
	}
	out := make([]entry, len(ids))
	for i, id := range ids {
		out[i] = entry{id, totals[id]}
	}
	return out
}

func newBarSpec(ids []string, group enumGroup, by order) barSpec {
	return barSpec{ids: ids, enum: group, order: by, limit: -1}
}

func bars(totals counts, spec barSpec) []Bar {
	entries := entriesOf(totals, spec.ids)
	sortEntries(entries, spec.order)
	if spec.limit >= 0 && spec.limit < len(entries) {
		entries = entries[:spec.limit]
	}
	out := make([]Bar, len(entries))
	for i, e := range entries {
		out[i] = Bar{ID: e.id, Name: spec.nameOf(e.id), Value: e.value, ValueText: fmtCount(countNum(e.value)), Secondary: spec.secondaryOf(e, i)}
	}
	return out
}

func (s barSpec) nameOf(id string) Name {
	if s.name != nil {
		return s.name(id)
	}
	return enumName(id, s.enum)
}

func (s barSpec) secondaryOf(e entry, index int) *Phrase {
	if s.secondary == nil {
		return nil
	}
	return s.secondary(e.value, index, e.id)
}

type deltaSpec struct {
	name string
	days *int
}

type kpiSpec struct {
	key, value string
	unit       *Phrase
	change     *change
	delta      deltaSpec
}

func deltaPhrase(spec deltaSpec, c *change) Phrase {
	if c == nil {
		return Phrase{Key: "admin.analytics.delta.none"}
	}
	params := map[string]string{"delta": c.text}
	if spec.days != nil {
		params["days"] = strconv.Itoa(*spec.days)
	}
	return Phrase{Key: "admin.analytics.delta." + spec.name, Params: params}
}

func kpi(spec kpiSpec) Kpi {
	trend := flat
	if spec.change != nil {
		trend = spec.change.trend
	}
	return Kpi{Key: spec.key, Value: spec.value, Unit: spec.unit, Delta: deltaPhrase(spec.delta, spec.change), Trend: trend}
}

var unitDelta = map[unit]string{unitDay: "day", unitWeek: "week", unitMonth: "month"}

func (c ctx) distinctKpi(rows []Row, key kpiKey, u unit) Kpi {
	last := lastClosedStart(c.end, u)
	now := valueAt(rows, last)
	before := valueAt(rows, previousStart(last, u))
	return kpi(kpiSpec{key: string(key), value: fmtCount(countNum(now)), change: relativeChange(countNum(now), countNum(before)), delta: deltaSpec{name: unitDelta[u]}})
}

func (c ctx) stickiness(month dayKey) *float64 {
	full := monthRange(month)
	covered := dateRange{from: max(c.tracked, full.from), to: full.to}
	active := valueAt(c.month["channels.active"], month)
	value, ok := ratio(countNum(sum(inRange(c.counters["channels.active"], covered))), countNum(int64(len(daysIn(covered)))*active))
	if !ok {
		return nil
	}
	return &value
}

func (c ctx) stickinessKpi() Kpi {
	last := lastClosedStart(c.end, unitMonth)
	now := c.stickiness(last)
	before := c.stickiness(previousStart(last, unitMonth))
	value := "-"
	if now != nil {
		value = pctText(jsFloat(*now))
	}
	return kpi(kpiSpec{key: "stickiness", value: value, change: pointsChange(now, before), delta: deltaSpec{name: "month"}})
}

func ratioPtr(part, whole countNum) *float64 {
	value, ok := ratio(part, whole)
	if !ok {
		return nil
	}
	return &value
}

func (c ctx) levelKpis() []Kpi {
	accounts := snapshots(c.levels["accounts.total"])
	bot := snapshots(c.levels["accounts.bot_enabled"])
	now, before := countNum(sum(accounts.last)), countNum(sum(accounts.first))
	botNow, botBefore := countNum(sum(bot.last)), countNum(sum(bot.first))
	paidNow, paidBefore := countNum(sum(withDim(accounts.last, "paid", 0))), countNum(sum(withDim(accounts.first, "paid", 0)))
	span := accounts.days
	delta := deltaSpec{name: "since", days: &span}
	if span == 1 {
		delta.name = "day"
	}
	gate := func(c *change) *change {
		if span > 0 {
			return c
		}
		return nil
	}
	share := &Phrase{Key: "admin.analytics.kpi.paidShare", Params: map[string]string{"share": pct(paidNow, now)}}
	return []Kpi{
		kpi(kpiSpec{key: "accounts", value: fmtCount(now), change: gate(relativeChange(now, before)), delta: delta}),
		kpi(kpiSpec{
			key: "botShare", value: pct(botNow, now), delta: delta,
			change: gate(pointsChange(ratioPtr(botNow, now), ratioPtr(botBefore, before))),
		}),
		kpi(kpiSpec{key: "paid", value: fmtCount(paidNow), unit: share, change: gate(relativeChange(paidNow, paidBefore)), delta: delta}),
	}
}

func (c ctx) signupsKpi() Kpi {
	rows := withDim(c.counters["lifecycle"], "signup", 0)
	now, before := countNum(sum(inRange(rows, c.cur))), countNum(sum(inRange(rows, c.prev)))
	var delta *change
	if c.prevComplete {
		delta = relativeChange(now, before)
	}
	name := "window"
	if c.days == 1 {
		name = "day"
	}
	return kpi(kpiSpec{key: "signups", value: fmtCount(now), change: delta, delta: deltaSpec{name: name, days: &c.days}})
}

func (c ctx) kpis() []Kpi {
	out := []Kpi{
		c.distinctKpi(c.counters["channels.active"], "dau", unitDay),
		c.distinctKpi(c.week["channels.active"], "wau", unitWeek),
		c.distinctKpi(c.month["channels.active"], "mau", unitMonth),
		c.stickinessKpi(),
	}
	out = append(out, c.levelKpis()...)
	return append(out, c.signupsKpi())
}

func localeName(code string) Name {
	tag, err := language.Parse(code)
	if err != nil {
		return textName(code)
	}
	label := display.English.Tags().Name(tag)
	if label == "" || label == code {
		return textName(code)
	}
	return textName(label + " (" + code + ")")
}
