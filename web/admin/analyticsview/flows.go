// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview

import (
	"slices"
	"sort"
)

const comebacksRecordedFrom = "2026-11-18"

var (
	lostDims     = []string{"chat_banned", "revoked", "account_deleted"}
	churnDims    = []string{"bot_disabled", "revoked", "chat_banned", "account_deleted"}
	comebackDims = []string{"bot_enabled", "access_restored", "unbanned"}
)

type inactiveLine struct {
	key, tone string
	dashed    bool
}

var inactiveLines = []inactiveLine{
	{"banned", "danger", false},
	{"revoked", "warm", false},
	{"disabled", "accent", false},
	{"other", "accent", true},
}

func rowHasDim(dims []string) func(Row) bool {
	return func(r Row) bool {
		first, _ := dimAt(r, 0)
		return slices.Contains(dims, first)
	}
}

func filterRows(rows []Row, keep func(Row) bool) []Row {
	return slices.DeleteFunc(slices.Clone(rows), func(r Row) bool { return !keep(r) })
}

func gainLossPoints(r dateRange, gained, lost counts) []GainLossPoint {
	if len(gained)+len(lost) == 0 {
		return []GainLossPoint{}
	}
	days := daysIn(r)
	points := make([]GainLossPoint, len(days))
	for i, day := range days {
		points[i] = GainLossPoint{At: dayMs(dayKey(day)), Gained: gained[day], Lost: lost[day]}
	}
	return points
}

func countLossDays(points []GainLossPoint) int {
	lossDays := 0
	for _, p := range points {
		if p.Lost > p.Gained {
			lossDays++
		}
	}
	return lossDays
}

func gainLoss(counters []Row, r dateRange) GainLoss {
	inside := inRange(pick(counters, "lifecycle"), r)
	gained := byDay(withDim(inside, "signup", 0))
	lost := byDay(filterRows(inside, rowHasDim(lostDims)))
	points := gainLossPoints(r, gained, lost)
	return GainLoss{Points: points, Gained: gained.total(), Lost: lost.total(), Net: gained.total() - lost.total(), LossDays: countLossDays(points)}
}

type flowLineData struct {
	key    string
	values counts
}

func flowPoints(days []string, lines []flowLineData) []map[string]int64 {
	out := make([]map[string]int64, len(days))
	for i, day := range days {
		point := map[string]int64{"at": dayMs(dayKey(day))}
		for _, line := range lines {
			point[line.key] = line.values[day]
		}
		out[i] = point
	}
	return out
}

func sortedKeys(c counts) []string {
	keys := make([]string, 0, len(c))
	for key := range c {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (c ctx) stopFlow() Flow {
	from := dayKey(slices.Max([]string{string(c.cur.from), string(c.tracked), comebacksRecordedFrom}))
	r := dateRange{from, c.cur.to}
	inside := inRange(pick(c.r.counters, "lifecycle"), r)
	stops := byDay(filterRows(inside, rowHasDim(churnDims)))
	starts := byDay(filterRows(inside, rowHasDim(comebackDims)))
	return Flow{
		Lines: []FlowLine{
			{Key: "stopped", Tone: "danger", Name: Phrase{Key: "admin.analytics.chart.stopped"}},
			{Key: "restarted", Tone: "accent", Name: Phrase{Key: "admin.analytics.chart.restarted"}},
		},
		Points: flowPoints(daysIn(r), []flowLineData{{"stopped", stops}, {"restarted", starts}}),
		Facts: facts(
			"stopped", fmtCount(countNum(stops.total())),
			"restarted", fmtCount(countNum(starts.total())),
			"netStops", signed(countNum(starts.total()-stops.total())),
		),
	}
}

func changeOver(points []map[string]int64, value func(map[string]int64) int64) string {
	if len(points) <= 1 {
		return "-"
	}
	return signed(countNum(value(points[len(points)-1]) - value(points[0])))
}

func (c ctx) inactiveFlow() Flow {
	levels := inRange(pick(c.r.levels, "accounts.inactive"), c.cur)
	lines := make([]flowLineData, len(inactiveLines))
	flowLines := make([]FlowLine, len(inactiveLines))
	for i, line := range inactiveLines {
		lines[i] = flowLineData{line.key, byDay(withDim(levels, dimValue(line.key), 0))}
		flowLines[i] = FlowLine{Key: line.key, Tone: line.tone, Dashed: line.dashed, Name: Phrase{Key: "admin.analytics.chart." + line.key}}
	}
	points := flowPoints(sortedKeys(byDay(levels)), lines)
	inactive := func(point map[string]int64) int64 {
		var all int64
		for _, line := range inactiveLines {
			all += point[line.key]
		}
		return all
	}
	now, share := "-", "-"
	if len(points) > 0 {
		last := points[len(points)-1]
		accounts := sum(latest(inRange(pick(c.r.levels, "accounts.total"), c.cur)))
		now, share = fmtCount(countNum(inactive(last))), pct(countNum(inactive(last)), countNum(accounts))
	}
	return Flow{
		Lines:  flowLines,
		Points: points,
		Facts: facts(
			"inactiveNow", now,
			"inactiveShare", share,
			"inactiveChange", changeOver(points, inactive),
			"deletedWindow", fmtCount(countNum(sum(withDim(c.counter("lifecycle"), "account_deleted", 0)))),
		),
	}
}

func (c ctx) dormantFlow() Flow {
	runtime := inRange(pick(c.r.levels, "accounts.runtime"), c.cur)
	points := flowPoints(sortedKeys(byDay(runtime)), []flowLineData{{"dormant", byDay(withDim(runtime, "dormant", 0))}})
	now, share := "-", "-"
	if len(points) > 0 {
		last := points[len(points)-1]["dormant"]
		now, share = fmtCount(countNum(last)), pct(countNum(last), countNum(sum(latest(runtime))))
	}
	return Flow{
		Lines:  []FlowLine{{Key: "dormant", Tone: "warm", Name: Phrase{Key: "admin.analytics.roadmap.runtime.dormant"}}},
		Points: points,
		Facts: facts(
			"dormantNow", now,
			"dormantShare", share,
			"wentDormant", fmtCount(countNum(sum(withDim(c.counter("lifecycle"), "dormant", 0)))),
		),
	}
}
