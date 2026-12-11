// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview

import (
	"cmp"
	"math"
	"slices"
	"strconv"
)

const (
	horizon        = 8
	conversionWeek = 12
	builtInLimit   = 30
	retentionWeeks = 12
	minVisibleSize = 5
)

var (
	funnelDims       = []string{"signup", "onboarded", "bot_enabled"}
	planColumns      = []string{"accounts", "accountShare", "botEnabled", "botEnabledShare"}
	breadthColumns   = []string{"channels", "share"}
	conversionColumn = []string{"accounts", "paid", "conversion"}
	moduleColumns    = []string{"on", "adoption", "activeWeek", "activation", "outputs", "turnedOn", "turnedOff", "net"}
	builtInColumns   = []string{"uses", "usesWeek", "channelsWeek", "usesPerChannel"}
)

func (c ctx) dimensionTable(rows []Row, columns []string, group enumGroup) DataTable {
	ids := enums[group]
	if group == "" {
		ids = sortedKeys(byDim(rows, 0))
	}
	out := make([]TableRow, len(ids))
	for i, id := range ids {
		values := byDim(withDim(rows, dimValue(id), 0), 1)
		texts := make([]string, len(columns))
		for j, column := range columns {
			texts[j] = fmtCount(countNum(values[column]))
		}
		out[i] = tableRow(rowID(id), enumName(id, group), texts...)
	}
	return DataTable{Columns: columns, Rows: out}
}

func (c ctx) accountFacts(metric metricName, key string) []Fact {
	count := countNum(sum(c.level(metric)))
	accounts := countNum(sum(c.level("accounts.total")))
	return facts(key, fmtCount(count), key+"Share", pct(count, accounts))
}

func stepOf(values []int64) func(int64, int, string) *Phrase {
	return func(value int64, index int, _ string) *Phrase {
		if index == 0 {
			return nil
		}
		return &Phrase{Key: "admin.analytics.funnel.step", Params: map[string]string{
			"ofSignups": pct(countNum(value), countNum(values[0])), "ofPrevious": pct(countNum(value), countNum(values[index-1])),
		}}
	}
}

func (c ctx) growth() Growth {
	life := byDim(c.counter("lifecycle"), 0)
	presets := byDim(c.counter("onboarding.preset"), 0)
	bot := snapshots(inRange(pick(c.r.levels, "accounts.bot_enabled"), c.cur))
	funnelValues := make([]int64, len(funnelDims))
	for i, id := range funnelDims {
		funnelValues[i] = life[id]
	}
	funnel := newBarSpec(funnelDims, "lifecycle", orderKeep)
	funnel.secondary = stepOf(funnelValues)
	presetSpec := newBarSpec(nil, "preset", orderValue)
	presetSpec.secondary = ofShare("ofTotal", countNum(presets.total()))
	return Growth{
		Signups:       c.daily(withDim(pick(c.r.counters, "lifecycle"), "signup", 0)),
		GainLoss:      gainLoss(c.r.counters, c.cur),
		Stops:         c.stopFlow(),
		Inactive:      c.inactiveFlow(),
		Dormant:       c.dormantFlow(),
		Funnel:        bars(life, funnel),
		Churn:         bars(life, newBarSpec(churnDims, "lifecycle", orderKeep)),
		ChurnFacts:    facts("netAccounts", signed(countNum(life["signup"]-life["account_deleted"])), "netBot", signed(countNum(sum(bot.last)-sum(bot.first)))),
		Presets:       bars(presets, presetSpec),
		ActivationAge: bars(byDim(c.weekly("activation.age"), 0), newBarSpec(enums["age"], "age", orderKeep)),
		Onboarding:    bars(byDim(c.counter("onboarding.steps"), 0), newBarSpec(enums["onboard"], "onboard", orderKeep)),
		Imports:       c.dimensionTable(c.counter("import.runs"), []string{"preview_ok", "preview_failed", "committed", "commit_failed"}, ""),
		SignupSources: c.dimensionTable(c.counter("signup.via"), []string{"started", "signup"}, ""),
		Onboarded:     c.accountFacts("accounts.onboarded", "onboarded"),
		Login:         bars(byDim(c.counter("auth.login"), 0), newBarSpec(enums["login"], "login", orderKeep)),
		Trials:        facts("trialPromoted", fmtCount(countNum(life["trial_promoted"]))),
	}
}

func (c ctx) engagement() Engagement {
	series := func(metric metricName) Series { return c.daily(pick(c.r.counters, metric)) }
	count := func(metric metricName) int64 { return sum(c.counter(metric)) }
	messages, answered := count("chat.messages"), count("chat.answered")
	return Engagement{
		Active: series("channels.active"), Live: series("channels.live"),
		Messages: series("chat.messages"), Answered: series("chat.answered"),
		Facts: facts(
			"messages", fmtCount(countNum(messages)),
			"answered", fmtCount(countNum(answered)),
			"answerRate", pct(countNum(answered), countNum(messages)),
			"liveStarts", fmtCount(countNum(count("live.starts"))),
			"timerFires", fmtCount(countNum(count("timer.fires"))),
			"liveWeek", fmtCount(countNum(sum(c.weekly("channels.live")))),
		),
	}
}

func cohortLine(line cohortRow) CohortLine {
	cells := make([]*CohortCell, len(line.cells))
	for i, active := range line.cells {
		if active != nil {
			heat := math.Min(1, math.Max(0, float64(*active)/float64(line.size)))
			cells[i] = &CohortCell{Percent: pct(countNum(*active), countNum(line.size)), Count: fmtCount(countNum(*active)), Heat: heat}
		}
	}
	return CohortLine{Week: line.week, Size: fmtCount(countNum(line.size)), Cells: cells}
}

func (c ctx) retention() Retention {
	from := c.r.end
	if first, _, ok := bounds(c.r.cohortDays); ok {
		from = first
	}
	lines := cohorts(c.r.cohortWeeks, c.r.cohortDays, dateRange{from, c.r.end}, horizon)
	lines = lines[:min(len(lines), retentionWeeks)]
	rows := make([]CohortLine, len(lines))
	for i, line := range lines {
		rows[i] = cohortLine(line)
	}
	return Retention{Horizon: horizon, Rows: rows}
}

func (c ctx) plans() DataTable {
	accounts, bot := byDim(c.level("accounts.total"), 0), byDim(c.level("accounts.bot_enabled"), 0)
	all := countNum(accounts.total())
	rows := make([]TableRow, len(enums["tier"]))
	for i, id := range enums["tier"] {
		a, b := countNum(accounts[id]), countNum(bot[id])
		rows[i] = tableRow(rowID(id), enumName(id, "tier"), fmtCount(a), pct(a, all), fmtCount(b), pct(b, a))
	}
	return DataTable{Columns: planColumns, Rows: rows}
}

func (c ctx) conversion() DataTable {
	accounts, paid := byDim(c.level("accounts.by_signup_week"), 0), byDim(c.level("accounts.paid_by_signup_week"), 0)
	weeks := sortedKeys(accounts)
	slices.Reverse(weeks)
	weeks = weeks[:min(len(weeks), conversionWeek)]
	rows := make([]TableRow, len(weeks))
	for i, week := range weeks {
		a, p := countNum(accounts[week]), countNum(paid[week])
		rows[i] = tableRow(rowID(week), textName(week), fmtCount(a), fmtCount(p), pct(p, a))
	}
	return DataTable{Columns: conversionColumn, Rows: rows}
}

func (c ctx) checkoutFacts() []Fact {
	redirected := countNum(sum(withDim(c.counter("billing.checkout"), "redirected", 1)))
	activated := countNum(sum(withDim(c.counter("billing.events"), "activate", 0)))
	return facts("redirected", fmtCount(redirected), "activated", fmtCount(activated), "checkoutActivation", pct(activated, redirected))
}

func (c ctx) revenue() Revenue {
	sources := byDim(c.level("accounts.paid_source"), 0)
	sourceSpec := newBarSpec(nil, "source", orderValue)
	sourceSpec.secondary = ofShare("ofTotal", countNum(sources.total()))
	return Revenue{
		Plans:         c.plans(),
		Sources:       bars(sources, sourceSpec),
		Billing:       bars(byDim(c.counter("billing.events"), 0), newBarSpec(enums["billing"], "billing", orderValue)),
		BillingFacts:  facts("cancelPending", fmtCount(countNum(sum(c.level("accounts.cancel_pending")))), "paymentFailed", fmtCount(countNum(sum(c.level("accounts.payment_failed"))))),
		Conversion:    c.conversion(),
		Checkout:      c.dimensionTable(c.counter("billing.checkout"), []string{"redirected", "blocked", "unavailable", "rejected"}, "plan"),
		CheckoutFacts: c.checkoutFacts(),
	}
}

func (c ctx) dashboardViews() []Bar {
	rows := c.counter("dashboard.views")
	owners, delegates := byDim(withDim(rows, "owner", 1), 0), byDim(withDim(rows, "delegate", 1), 0)
	spec := newBarSpec(enums["section"], "section", orderValue)
	spec.secondary = func(_ int64, _ int, id string) *Phrase {
		return &Phrase{Key: "admin.analytics.share.roles", Params: map[string]string{"owner": fmtCount(countNum(owners[id])), "delegate": fmtCount(countNum(delegates[id]))}}
	}
	return bars(byDim(rows, 0), spec)
}

type moduleStats struct{ on, active, outputs, up, down counts }

func (c ctx) moduleTable() DataTable {
	switches := c.level("modules.rows")
	toggles := c.counter("module.toggles")
	accounts := sum(c.level("accounts.total"))
	on, off := byDim(withDim(switches, "on", 1), 0), byDim(withDim(switches, "off", 1), 0)
	for name := range byDim(c.level("modules.defaults"), 0) {
		on[name] = max(on[name], accounts-off[name])
	}
	stats := moduleStats{
		on: on, active: byDim(c.weekly("module.active"), 0), outputs: byDim(c.counter("module.events"), 0),
		up: byDim(withDim(toggles, "on", 1), 0), down: byDim(withDim(toggles, "off", 1), 0),
	}
	names := map[string]bool{}
	for _, source := range []counts{byDim(switches, 0), on, stats.active, stats.outputs, byDim(toggles, 0)} {
		for name := range source {
			names[name] = true
		}
	}
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	slices.SortStableFunc(ordered, func(a, b string) int {
		if stats.on[a] != stats.on[b] {
			return int(stats.on[b] - stats.on[a])
		}
		return localeCompare(a, b)
	})
	rows := make([]TableRow, len(ordered))
	for i, name := range ordered {
		rows[i] = moduleLine(name, stats, accounts)
	}
	return DataTable{Columns: moduleColumns, Rows: rows}
}

func moduleLine(name string, s moduleStats, accounts int64) TableRow {
	on, active, up, down := countNum(s.on[name]), countNum(s.active[name]), countNum(s.up[name]), countNum(s.down[name])
	return tableRow(rowID(name), textName(name),
		fmtCount(on), pct(on, countNum(accounts)), fmtCount(active), pct(active, on), fmtCount(countNum(s.outputs[name])),
		fmtCount(up), fmtCount(down), signed(up-down))
}

type rank struct {
	modules  float64
	channels int64
}

func valueAtRank(ranks []rank, at int64) float64 {
	var seen int64
	for _, r := range ranks {
		seen += r.channels
		if seen >= at {
			return r.modules
		}
	}
	return 0
}

func breadthFacts(breadth counts) []Fact {
	channels := breadth.total()
	if channels == 0 {
		return facts("avgModules", "-", "medianModules", "-")
	}
	ranks := make([]rank, 0, len(breadth))
	var weighted float64
	for id, n := range breadth {
		ranks = append(ranks, rank{parseNumber(id), n})
		weighted += parseNumber(id) * float64(n)
	}
	slices.SortFunc(ranks, func(a, b rank) int { return cmp.Compare(a.modules, b.modules) })
	median := (valueAtRank(ranks, (channels+1)/2) + valueAtRank(ranks, channels/2+1)) / 2
	return facts("avgModules", decimal(jsFloat(weighted/float64(channels))), "medianModules", strconv.FormatFloat(median, 'f', -1, 64))
}

func breadthTable(breadth counts) DataTable {
	whole := countNum(breadth.total())
	entries := entriesOf(breadth, nil)
	sortEntries(entries, orderNumeric)
	rows := make([]TableRow, len(entries))
	for i, e := range entries {
		rows[i] = tableRow(rowID(e.id), textName(e.id), fmtCount(countNum(e.value)), pct(countNum(e.value), whole))
	}
	return DataTable{Columns: breadthColumns, Rows: rows}
}

func (c ctx) features() Features {
	breadth := byDim(c.level("modules.breadth"), 0)
	accounts := countNum(sum(c.level("accounts.total")))
	links := newBarSpec(enums["link"], "link", orderValue)
	links.secondary = ofShare("ofAccounts", accounts)
	pages := newBarSpec(enums["page"], "page", orderValue)
	pages.secondary = ofShare("ofAccounts", accounts)
	return Features{
		Modules:      c.moduleTable(),
		Breadth:      breadthTable(breadth),
		BreadthFacts: breadthFacts(breadth),
		Integrations: bars(byDim(c.level("integrations.connected"), 0), links),
		PagesHidden:  bars(byDim(c.level("accounts.pages_hidden"), 0), pages),
		Dashboard:    c.dashboardViews(),
	}
}

func (c ctx) builtIn() DataTable {
	uses := pick(c.r.counters, "command.uses")
	window := byDim(inRange(uses, c.cur), 0)
	delete(window, "custom")
	start := lastClosedStart(c.r.end, unitWeek)
	week := byDim(inRange(uses, dateRange{start, addDays(start, 6)}), 0)
	channels := byDim(c.weekly("command.channels"), 0)
	entries := entriesOf(window, nil)
	sortEntries(entries, orderValue)
	entries = entries[:min(len(entries), builtInLimit)]
	rows := make([]TableRow, len(entries))
	for i, e := range entries {
		used, reach := week[e.id], channels[e.id]
		perChannel := "-"
		if reach != 0 {
			perChannel = decimal(jsFloat(float64(used) / float64(reach)))
		}
		rows[i] = tableRow(rowID(e.id), textName(e.id), fmtCount(countNum(e.value)), fmtCount(countNum(used)), fmtCount(countNum(reach)), perChannel)
	}
	return DataTable{Columns: builtInColumns, Rows: rows}
}

func (c ctx) customFacts() []Fact {
	library, state := byDim(c.counter("custom.commands"), 0), byDim(c.level("custom.total"), 0)
	created, deleted := countNum(library["created"]), countNum(library["deleted"])
	return facts(
		"customCreated", fmtCount(created),
		"customDeleted", fmtCount(deleted),
		"customNet", signed(created-deleted),
		"customUses", fmtCount(countNum(sum(withDim(c.counter("command.uses"), "custom", 0)))),
		"customChannelsWeek", fmtCount(countNum(sum(withDim(c.weekly("command.channels"), "custom", 0)))),
		"customChannels", fmtCount(countNum(sum(c.level("custom.channels")))),
		"customActive", fmtCount(countNum(state["active"])),
		"customInactive", fmtCount(countNum(state["inactive"])),
	)
}

func (c ctx) commands() Commands {
	secondary := ofShare("ofCommands", countNum(byDim(c.level("custom.total"), 0).total()))
	perms := newBarSpec(enums["perm"], "perm", orderValue)
	perms.secondary = secondary
	flags := newBarSpec(enums["flag"], "flag", orderValue)
	flags.secondary = secondary
	return Commands{
		BuiltIn: c.builtIn(),
		Custom:  c.customFacts(),
		Perms:   bars(byDim(c.level("custom.perm"), 0), perms),
		Flags:   bars(byDim(c.level("custom.flags"), 0), flags),
	}
}

func visibleSizes(raw counts) counts {
	visible := counts{}
	for _, id := range enums["size"] {
		if raw[id] >= minVisibleSize {
			visible[id] = raw[id]
		} else {
			visible[id] = 0
		}
	}
	return visible
}

func maskSmallSizes(result []Bar, raw counts) {
	for i, bar := range result {
		if raw[bar.ID] < minVisibleSize {
			result[i].ValueText, result[i].Secondary = "<5", nil
		}
	}
}

func (c ctx) audienceSizes() []Bar {
	raw := byDim(c.weekly("channels.size"), 0)
	visible := visibleSizes(raw)
	spec := newBarSpec(enums["size"], "size", orderKeep)
	spec.secondary = ofShare("ofTotal", countNum(visible.total()))
	result := bars(visible, spec)
	maskSmallSizes(result, raw)
	return result
}

func (c ctx) audience() Audience {
	accounts := countNum(sum(c.level("accounts.total")))
	locales := newBarSpec(nil, "", orderValue)
	locales.name = localeName
	locales.secondary = ofShare("ofAccounts", accounts)
	return Audience{
		Sizes:      c.audienceSizes(),
		Locales:    bars(byDim(c.level("accounts.locale"), 0), locales),
		Delegating: c.accountFacts("accounts.delegating", "delegating"),
		Runtime:    bars(byDim(c.level("accounts.runtime"), 0), newBarSpec(enums["runtime"], "runtime", orderKeep)),
		Desktop:    bars(byDim(c.level("desktop.grants"), 0), newBarSpec(enums["platform"], "platform", orderKeep)),
	}
}

func (c ctx) recipeOutcomes(rows []Row) DataTable {
	out := make([]TableRow, len(enums["trigger"]))
	for i, trigger := range enums["trigger"] {
		runs := withDim(rows, dimValue(trigger), 0)
		out[i] = tableRow(rowID(trigger), enumName(trigger, "trigger"),
			fmtCount(countNum(sum(runs))), fmtCount(countNum(sum(withDim(runs, "ok", 1)))), pct(countNum(sum(withDim(runs, "failed", 1))), countNum(sum(runs))))
	}
	return DataTable{Columns: []string{"runs", "ok", "failedShare"}, Rows: out}
}

func (c ctx) recipes() Recipes {
	runs := c.counter("recipe.runs")
	return Recipes{
		Runs:     bars(byDim(runs, 0), newBarSpec(enums["trigger"], "trigger", orderValue)),
		Outcomes: c.recipeOutcomes(runs),
		Channels: c.distinctKpi(c.r.week, "recipe.channels", "recipeChannelsWeek", unitWeek),
		Totals:   c.dimensionTable(c.level("recipes.total"), []string{"on", "off"}, "trigger"),
	}
}

func (c ctx) providers() DataTable {
	rows := c.counter("provider.calls")
	entries := entriesOf(byDim(rows, 0), nil)
	sortEntries(entries, orderValue)
	out := make([]TableRow, len(entries))
	for i, e := range entries {
		ok := sum(withDim(withDim(rows, dimValue(e.id), 0), "ok", 1))
		out[i] = tableRow(rowID(e.id), textName(e.id), fmtCount(countNum(e.value)), pct(countNum(e.value-ok), countNum(e.value)))
	}
	return DataTable{Columns: []string{"calls", "errorShare"}, Rows: out}
}

func (c ctx) reliability() Reliability {
	songs := c.counter("songs.requests")
	blocked := byDim(c.counter("command.blocked"), 0)
	attempts := sum(c.counter("command.uses")) + blocked.total()
	songSpec := newBarSpec(enums["song"], "song", orderValue)
	songSpec.secondary = ofShare("ofTotal", countNum(sum(songs)))
	blockSpec := newBarSpec(enums["block"], "block", orderValue)
	blockSpec.secondary = ofShare("ofAttempts", countNum(attempts))
	return Reliability{
		Drops:      c.dimensionTable(c.counter("outgress.dropped"), enums["drop"], "send"),
		DailyDrops: c.daily(pick(c.r.counters, "outgress.dropped")),
		Providers:  c.providers(),
		Songs:      bars(byDim(songs, 0), songSpec),
		SongFacts:  facts("songSuccess", pct(countNum(sum(withDim(songs, "queued", 0))), countNum(sum(songs)))),
		Blocked:    bars(blocked, blockSpec),
		Flags:      c.dimensionTable(c.counter("automod.flags"), []string{"shadow", "enforced"}, "rule"),
	}
}

func (c ctx) community() Community {
	game := func(metric metricName, columns []string, group enumGroup) DataTable {
		return c.dimensionTable(c.counter(metric), columns, group)
	}
	return Community{
		Ticks:    bars(byDim(c.counter("timers.ticks"), 0), newBarSpec(enums["tick"], "tick", orderKeep)),
		Timers:   bars(byDim(c.level("timers.total"), 0), newBarSpec(enums["opt"], "opt", orderKeep)),
		Rounds:   game("games.rounds", []string{"drawn", "empty", "cancelled", "declined", "no_show", "won", "lost"}, "game"),
		Entrants: game("games.entrants", []string{"1", "2_4", "5_19", "20_99", "100p"}, "game"),
		Points:   bars(byDim(c.counter("points.flows"), 0), newBarSpec(enums["flow"], "flow", orderValue)),
		Rewards:  game("rewards.redeems", []string{"ok", "offline", "bad_input", "setup", "busy", "unreachable"}, "feature"),
	}
}
