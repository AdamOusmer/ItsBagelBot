// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"math/big"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/handlers/public/stats"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
)

const (
	statsURL     = "https://stats.itsbagelbot.com/"
	commandsSite = "https://commands.itsbagelbot.com/user/"
	crewSize     = 5
	trioSize     = 3
	minShare     = 0.04
)

var statsPalettes = []kit.Palette{"green", "tan", "pale"}

type statsTile struct {
	ID, Label, Value, Unit, Detail, Rate, Average, RateLabel, Tone string
	RatePending                                                    bool
}

type statsRow struct {
	Rank                    int
	Label, Href, Value, Art string
	Share                   float64
	Muted, Tan              bool
}

type statsView struct {
	kit.Frame
	Banner       string
	Tiles        []statsTile
	Crew         []kit.Face
	TrafficFaces []kit.Face
	FeedFaces    []kit.Face
	Traffic      []statsRow
	Feed         []statsRow
	Blank        statsRow
	BlankTan     statsRow
	RankOptions  []map[string]any
	RankValue    string
	FeedTotal    string
	FeedNote     string
	T            map[string]string
	Donors       []kit.Face
	Config       any
}

type statsBuilder struct {
	r      *web.Request
	locale kit.Locale
}

func (b statsBuilder) t(key msgKey, pairs ...string) string {
	return middleware.Translate(b.r, "stats."+string(key), pairs...)
}

func rateText(rate *float64, locale kit.Locale) (string, bool) {
	if rate == nil {
		return "", false
	}
	return kit.FormatRate(*rate, locale), true
}

type (
	faceSeed       string
	faceExpression string
)

type tileSpec struct {
	id           msgKey
	total, tone  string
	now, average *float64
}

func (b statsBuilder) tile(spec tileSpec) statsTile {
	id, total, now, average, tone := spec.id, spec.total, spec.now, spec.average, spec.tone
	compact, unit := kit.FormatCompact(total, b.locale)
	rate, ok := rateText(now, b.locale)
	if !ok {
		rate = b.t("rateNa")
	}
	rightNow := b.t("rightNow")
	if text, ok := rateText(average, b.locale); ok {
		rightNow += " · " + b.t("minuteAverage", "rate", text)
	}
	return statsTile{
		ID: string(id), Label: b.t(id + "ShortLabel"), Value: compact, Unit: unit,
		Detail: b.t("processedTotal", "count", kit.FormatCount(total, b.locale)),
		Rate:   rate, RatePending: !ok, Average: rightNow, RateLabel: b.t(msgKey(strings.TrimSuffix(string(id), "s")) + "RateLabel"), Tone: tone,
	}
}

func preferred(now, average *float64) *float64 {
	if now != nil {
		return now
	}
	return average
}

func counterOf(raw string) *big.Int {
	value, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		return new(big.Int)
	}
	return value
}

func shareOf(value *big.Int, top *big.Int) float64 {
	if top.Sign() <= 0 {
		return 0
	}
	ratio, _ := new(big.Rat).SetFrac(value, top).Float64()
	return max(minShare, ratio)
}

func commandsHref(row stats.ChannelTraffic) string {
	if isLogin(strings.ToLower(row.Name)) {
		return commandsSite + row.Name
	}
	return commandsSite + row.ID
}

func (b statsBuilder) ranking(channels []stats.ChannelTraffic, byEvents bool) []statsRow {
	value := func(row stats.ChannelTraffic) *big.Int {
		if byEvents {
			return counterOf(row.Events)
		}
		return counterOf(row.Messages)
	}
	sorted := slices.Clone(channels)
	slices.SortStableFunc(sorted, func(a, c stats.ChannelTraffic) int {
		if diff := value(c).Cmp(value(a)); diff != 0 {
			return diff
		}
		return counterOf(c.Messages).Cmp(counterOf(a.Messages))
	})
	rows := make([]statsRow, 0, len(sorted))
	var top *big.Int
	for i, row := range sorted {
		if top == nil {
			top = value(row)
		}
		item := statsRow{Rank: i + 1, Label: row.Name, Value: kit.FormatCount(value(row).String(), b.locale), Art: cmpOr(row.Name, row.ID), Share: shareOf(value(row), top)}
		if row.Name == "" {
			item.Label, item.Muted = b.t("unknownChannel"), true
		} else {
			item.Href = commandsHref(row)
		}
		rows = append(rows, item)
	}
	return rows
}

func cmpOr(first, second string) string {
	if first != "" {
		return first
	}
	return second
}

func (b statsBuilder) feedRows(entries []stats.FeedEntry) []statsRow {
	rows := make([]statsRow, 0, len(entries))
	var top *big.Int
	for i, entry := range entries {
		count := counterOf(entry.Count)
		if top == nil {
			top = count
		}
		item := statsRow{Rank: i + 1, Label: entry.Name, Value: kit.FormatCount(count.String(), b.locale), Art: cmpOr(entry.Name, entry.ID), Share: shareOf(count, top), Tan: true}
		if entry.Name == "" {
			item.Label, item.Muted = b.t("unknownChannel"), true
		} else {
			item.Href = commandsHref(stats.ChannelTraffic{ID: entry.ID, Name: entry.Name})
		}
		rows = append(rows, item)
	}
	return rows
}

func artNames(names []string, seed faceSeed, count int) []string {
	out := make([]string, count)
	for i := range out {
		out[i] = "ItsBagelBot-" + string(seed) + "-" + strconv.Itoa(i)
		if i < len(names) && names[i] != "" {
			out[i] = names[i]
		}
	}
	return out
}

func channelNames(channels []stats.ChannelTraffic) []string {
	names := make([]string, len(channels))
	for i, row := range channels {
		names[i] = cmpOr(row.Name, row.ID)
	}
	return names
}

func crewFaces(names []string) []kit.Face {
	faces := make([]kit.Face, crewSize)
	for i, name := range artNames(names, "crew", crewSize) {
		size := 82
		switch {
		case i == 2:
			size = 150
		case i%2 == 1:
			size = 96
		}
		faces[i] = kit.IdleFace(name, size, statsPalettes[i%len(statsPalettes)])
		faces[i].Follow = true
	}
	return faces
}

func trioFaces(names []string, seed faceSeed, offset int, expression faceExpression) []kit.Face {
	faces := make([]kit.Face, trioSize)
	for i, name := range artNames(names, seed, trioSize) {
		size := 62
		if i == 1 {
			size = 84
		}
		faces[i] = kit.IdleFace(name, size, statsPalettes[(i+offset)%len(statsPalettes)])
		faces[i].Expression = string(expression)
	}
	return faces
}

func donorFaces() []kit.Face {
	donors := []kit.Face{kit.IdleFace("oven_mitt", 64, "pale"), kit.IdleFace("glazed_val", 88, "green"), kit.IdleFace("caramel_cass", 64, "tan")}
	for i := range donors {
		donors[i].Expression = "excited"
	}
	return donors
}

func (b statsBuilder) banner(totals stats.Stats, boards stats.Boards) string {
	switch {
	case totals.Degraded:
		return b.t("degraded")
	case boards.Degraded:
		return b.t("boardsUnavailable")
	}
	return ""
}

func (b statsBuilder) config(totals stats.Stats, boards stats.Boards) map[string]any {
	texts := map[string]string{
		"rateNa": b.t("rateNa"), "processedTotal": b.t("processedTotal", "count", "{count}"), "rightNow": b.t("rightNow"),
		"minuteAverage": b.t("minuteAverage", "rate", "{rate}"), "unknownChannel": b.t("unknownChannel"),
		"feedRankedNote": b.t("feedRankedNote", "count", "{count}"), "degraded": b.t("degraded"), "boardsUnavailable": b.t("boardsUnavailable"),
	}
	return map[string]any{"locale": string(b.locale), "stats": totals, "boards": boards, "texts": texts}
}

func rowArt(rows []statsRow) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Art
	}
	return names
}

func (b statsBuilder) view(totals stats.Stats, boards stats.Boards) statsView {
	traffic := b.ranking(boards.Channels, false)
	return statsView{
		Frame:  kit.Frame{Page: "stats"},
		Banner: b.banner(totals, boards),
		Tiles: []statsTile{
			b.tile(tileSpec{id: "messages", total: totals.MessagesTotal, now: preferred(totals.MsgRateNow, totals.MsgRate), average: totals.MsgRate, tone: "green"}),
			b.tile(tileSpec{id: "events", total: totals.EventsTotal, now: preferred(totals.EventRateNow, totals.EventRate), average: totals.EventRate, tone: "tan"}),
		},
		Crew:         crewFaces(channelNames(boards.Channels)),
		Traffic:      traffic,
		TrafficFaces: trioFaces(rowArt(traffic), "traffic", 0, ""),
		Feed:         b.feedRows(boards.Feed.Entries),
		FeedFaces:    trioFaces(entryNames(boards.Feed.Entries), "feed", 1, "excited"),
		Blank:        statsRow{Share: minShare},
		BlankTan:     statsRow{Share: minShare, Tan: true},
		RankOptions:  []map[string]any{{"Value": b.t("colMessages"), "Label": b.t("colMessages")}, {"Value": b.t("colEvents"), "Label": b.t("colEvents")}},
		RankValue:    b.t("colMessages"),
		FeedTotal:    kit.FormatCount(boards.Feed.Total, b.locale),
		FeedNote:     b.t("feedRankedNote", "count", kit.FormatCount(boards.Feed.Ranked, b.locale)),
		Donors:       donorFaces(),
		Config:       kit.ConfigJSON(b.config(totals, boards)),
	}
}

func entryNames(entries []stats.FeedEntry) []string {
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = cmpOr(entry.Name, entry.ID)
	}
	return names
}
