// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

const secondsPerMinute = 60

var (
	overlayColumns = []string{"channelsWeek", "minutes", "opens", "shows", "adds", "removes", "restyles"}
	overlayMetrics = map[string]metricName{
		"minutes": "overlay.seconds", "opens": "overlay.opens", "shows": "overlay.shows",
		"adds": "overlay.adds", "removes": "overlay.removes", "restyles": "overlay.restyles",
	}
)

func byOverlay(rows []Row) counts {
	sums := counts{}
	for _, r := range rows {
		sums[strings.Join(r.Dims, " / ")] += r.Value
	}
	return sums
}

func minutes(seconds counts) counts {
	out := counts{}
	for id, value := range seconds {
		out[id] = value / secondsPerMinute
	}
	return out
}

func (c ctx) overlayValues() map[string]counts {
	values := map[string]counts{"channelsWeek": byOverlay(c.weekly("overlay.channels"))}
	for column, metric := range overlayMetrics {
		values[column] = byOverlay(c.counter(metric))
	}
	values["minutes"] = minutes(values["minutes"])
	return values
}

func overlayIDs(values map[string]counts) []string {
	ids := map[string]bool{}
	for _, column := range values {
		for id := range column {
			ids[id] = true
		}
	}
	return slices.Collect(maps.Keys(ids))
}

func (c ctx) overlayTable() DataTable {
	values := c.overlayValues()
	channels, played := values["channelsWeek"], values["minutes"]
	ids := overlayIDs(values)
	slices.SortStableFunc(ids, func(a, b string) int {
		return cmp.Or(cmp.Compare(channels[b], channels[a]), cmp.Compare(played[b], played[a]), localeCompare(a, b))
	})
	rows := make([]TableRow, len(ids))
	for i, id := range ids {
		texts := make([]string, len(overlayColumns))
		for j, column := range overlayColumns {
			texts[j] = fmtCount(countNum(values[column][id]))
		}
		rows[i] = tableRow(rowID(id), textName(id), texts...)
	}
	return DataTable{Columns: overlayColumns, Rows: rows}
}

func overlayRanking(seconds []Row, at int, group enumGroup) []Bar {
	played := minutes(byDim(seconds, at))
	spec := newBarSpec(enums[group], group, orderValue)
	spec.secondary = ofShare("ofTotal", countNum(played.total()))
	return bars(played, spec)
}

func (c ctx) overlays() Overlays {
	seconds := c.counter("overlay.seconds")
	return Overlays{
		Usage:    c.overlayTable(),
		Sections: overlayRanking(seconds, 0, "overlaySection"),
		Kinds:    overlayRanking(seconds, 1, "overlayKind"),
		Variants: overlayRanking(seconds, 2, ""),
	}
}
