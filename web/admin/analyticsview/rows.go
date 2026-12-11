// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"
)

const (
	dayLayout = "2006-01-02"
	dayMillis = 86_400_000
	weekDays  = 7
)

type Row = usersrpc.AdminAnalyticsRow

type unit int

const (
	unitDay unit = iota
	unitWeek
	unitMonth
)

type dayKey string
type weekKey string
type metricName string
type dimValue string

type dateRange struct{ from, to dayKey }

type counts map[string]int64

var collator = collate.New(language.English)

func localeCompare(a, b string) int { return collator.CompareString(a, b) }

func parseDay(day dayKey) time.Time {
	parsed, err := time.Parse(dayLayout, string(day))
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func addDays(day dayKey, n int) dayKey {
	return dayKey(parseDay(day).AddDate(0, 0, n).Format(dayLayout))
}

func daysBetween(from, to dayKey) int {
	return int(jsRound(jsFloat(float64(parseDay(to).Sub(parseDay(from)).Milliseconds()) / dayMillis)))
}

func dayMs(day dayKey) int64 { return parseDay(day).UnixMilli() }

func daysIn(r dateRange) []string {
	count := max(daysBetween(r.from, r.to)+1, 0)
	out := make([]string, count)
	for i := range out {
		out[i] = string(addDays(r.from, i))
	}
	return out
}

func windowsOf(end dayKey, days int) (cur, prev dateRange) {
	return dateRange{addDays(end, 1-days), end}, dateRange{addDays(end, 1-2*days), addDays(end, -days)}
}

func monthRange(start dayKey) dateRange {
	first := parseDay(start)
	next := time.Date(first.Year(), first.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	return dateRange{start, dayKey(next.AddDate(0, 0, -1).Format(dayLayout))}
}

func previousStart(start dayKey, u unit) dayKey {
	switch u {
	case unitMonth:
		return dayKey(parseDay(start).AddDate(0, -1, 0).Format(dayLayout))
	case unitWeek:
		return addDays(start, -weekDays)
	}
	return addDays(start, -1)
}

func lastClosedStart(end dayKey, u unit) dayKey {
	if u == unitDay {
		return addDays(end, -1)
	}
	start := end[:7] + "-01"
	if u == unitWeek {
		start = weekStart(isoWeek(end))
	}
	return previousStart(start, u)
}

func mondayOf(date time.Time) time.Time {
	day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
}

func isoWeek(day dayKey) weekKey {
	thursday := mondayOf(parseDay(day)).AddDate(0, 0, 3)
	jan1 := time.Date(thursday.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	week := int(thursday.Sub(jan1).Milliseconds()/(weekDays*dayMillis)) + 1
	return weekKey(fmt.Sprintf("%d-W%02d", thursday.Year(), week))
}

func weekStart(label weekKey) dayKey {
	yearText, weekText, _ := strings.Cut(string(label), "-W")
	year, _ := strconv.Atoi(yearText)
	week, _ := strconv.Atoi(weekText)
	jan4 := time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC)
	return dayKey(mondayOf(jan4).AddDate(0, 0, (week-1)*weekDays).Format(dayLayout))
}

func pick(rows []Row, metric metricName) []Row {
	return slices.DeleteFunc(slices.Clone(rows), func(r Row) bool { return r.Metric != string(metric) })
}

func dimAt(r Row, at int) (string, bool) {
	if at >= len(r.Dims) {
		return "", false
	}
	return r.Dims[at], true
}

func withDim(rows []Row, dim dimValue, at int) []Row {
	return slices.DeleteFunc(slices.Clone(rows), func(r Row) bool {
		got, ok := dimAt(r, at)
		return !ok || got != string(dim)
	})
}

func inRange(rows []Row, r dateRange) []Row {
	return slices.DeleteFunc(slices.Clone(rows), func(row Row) bool { return dayKey(row.Start) < r.from || dayKey(row.Start) > r.to })
}

func sum(rows []Row) int64 {
	var total int64
	for _, r := range rows {
		total += r.Value
	}
	return total
}

func (c counts) total() int64 {
	var all int64
	for _, n := range c {
		all += n
	}
	return all
}

func byDim(rows []Row, at int) counts {
	sums := counts{}
	for _, r := range rows {
		dim, _ := dimAt(r, at)
		sums[dim] += r.Value
	}
	return sums
}

func byDay(rows []Row) counts {
	sums := counts{}
	for _, r := range rows {
		sums[r.Start] += r.Value
	}
	return sums
}

func bounds(rows []Row) (first, last dayKey, ok bool) {
	if len(rows) == 0 {
		return "", "", false
	}
	first, last = dayKey(rows[0].Start), dayKey(rows[0].Start)
	for _, r := range rows {
		d := dayKey(r.Start)
		first, last = min(first, d), max(last, d)
	}
	return first, last, true
}

func rowsAt(rows []Row, start dayKey) []Row {
	return slices.DeleteFunc(slices.Clone(rows), func(r Row) bool { return dayKey(r.Start) != start })
}

func valueAt(rows []Row, start dayKey) int64 { return sum(rowsAt(rows, start)) }

func latest(rows []Row) []Row {
	if _, last, ok := bounds(rows); ok {
		return rowsAt(rows, last)
	}
	return nil
}

type snapshotSet struct {
	first, last []Row
	days        int
}

func snapshots(rows []Row) snapshotSet {
	first, last, ok := bounds(rows)
	if !ok {
		return snapshotSet{}
	}
	return snapshotSet{first: rowsAt(rows, first), last: rowsAt(rows, last), days: daysBetween(first, last)}
}

type Series struct {
	Values  []int64  `json:"values"`
	Labels  []string `json:"labels"`
	Ticks   []int    `json:"ticks"`
	Average string   `json:"average"`
	Peak    string   `json:"peak"`
}

const monthlyTicksFrom = 365

func isTick(day dayKey, monthly bool) bool {
	if monthly {
		return strings.HasSuffix(string(day), "-01")
	}
	return parseDay(day).Weekday() == time.Monday
}

func averageText(n float64) string {
	if n < 10 {
		return toFixed(jsFloat(n), 1)
	}
	return fmtFloat(jsFloat(n))
}

func averaged(r dateRange, tracked dayKey) dateRange {
	from := max(tracked, r.from)
	complete := dateRange{from, addDays(r.to, -1)}
	if len(daysIn(complete)) > 0 {
		return complete
	}
	return dateRange{from, r.to}
}

func dailySeries(rows []Row, r dateRange, tracked dayKey) Series {
	inside := inRange(rows, r)
	if len(inside) == 0 {
		return Series{Values: []int64{}, Labels: []string{}, Ticks: []int{}, Average: "-", Peak: "-"}
	}
	sums := byDay(inside)
	days := daysIn(r)
	values := make([]int64, len(days))
	for i, day := range days {
		values[i] = sums[day]
	}
	monthly := len(days) >= monthlyTicksFrom
	ticks := []int{}
	for i, day := range days {
		if isTick(dayKey(day), monthly) {
			ticks = append(ticks, i)
		}
	}
	basis := averaged(r, tracked)
	return Series{
		Values: values, Labels: days, Ticks: ticks,
		Average: averageText(averageOf(sum(inRange(inside, basis)), len(daysIn(basis)))),
		Peak:    fmtCount(countNum(slices.Max(values))),
	}
}

func averageOf(total int64, days int) float64 {
	if days == 0 {
		return math.NaN()
	}
	return float64(total) / float64(days)
}

type cohortRow struct {
	week  string
	size  int64
	cells []*int64
}

func cohortSizes(dayRows []Row) counts {
	sizes := counts{}
	for _, r := range withDim(pick(dayRows, "lifecycle"), "signup", 0) {
		sizes[string(isoWeek(dayKey(r.Start)))] += r.Value
	}
	return sizes
}

func coveredWeek(start dayKey, coverage dateRange) bool {
	return start >= coverage.from && addDays(start, 7) <= coverage.to
}

func cohortCells(rows []Row, start dayKey, coverage dateRange, horizon int) []*int64 {
	cells := make([]*int64, horizon)
	for offset := range cells {
		day := addDays(start, 7*offset)
		if coveredWeek(day, coverage) {
			value := valueAt(rows, day)
			cells[offset] = &value
		}
	}
	return cells
}

func cohorts(weekRows, dayRows []Row, coverage dateRange, horizon int) []cohortRow {
	sizes := cohortSizes(dayRows)
	active := pick(weekRows, "cohort.active")
	cells := dateRange{from: coverage.from, to: coverage.to}
	if tracked, _, ok := bounds(active); ok && tracked > coverage.from {
		cells.from = tracked
	}
	out := []cohortRow{}
	for week, size := range sizes {
		start := weekStart(weekKey(week))
		if size > 0 && coveredWeek(start, coverage) {
			out = append(out, cohortRow{week, size, cohortCells(withDim(active, dimValue(week), 0), start, cells, horizon)})
		}
	}
	slices.SortFunc(out, func(a, b cohortRow) int { return localeCompare(b.week, a.week) })
	return out
}
