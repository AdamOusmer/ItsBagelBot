// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview_test

import (
	"reflect"
	"testing"

	"ItsBagelBot/web/admin/analyticsview"
	"ItsBagelBot/web/admin/services"
)

func TestOverlaysRankByWeeklyChannelsThenMinutes(t *testing.T) {
	const day, week = "2026-11-14", "2026-11-09"
	powered := []string{"system", "powered", "-"}
	glass := []string{"system", "songqueue", "glass"}
	alerts := []string{"custom", "custom", "alerts"}
	v := analyticsview.Build(services.AnalyticsReads{
		End: "2026-11-16", Days: 7,
		Counters: services.AnalyticsRows{
			{Start: day, Metric: "overlay.seconds", Dims: powered, Value: 600},
			{Start: day, Metric: "overlay.seconds", Dims: glass, Value: 1800},
			{Start: day, Metric: "overlay.seconds", Dims: alerts, Value: 1200},
			{Start: day, Metric: "overlay.opens", Dims: glass, Value: 3},
			{Start: day, Metric: "overlay.shows", Dims: powered, Value: 4},
			{Start: day, Metric: "overlay.adds", Dims: alerts, Value: 2},
			{Start: day, Metric: "overlay.restyles", Dims: glass, Value: 1},
		},
		Week: services.AnalyticsRows{
			{Start: week, Metric: "overlay.channels", Dims: powered, Value: 5},
			{Start: week, Metric: "overlay.channels", Dims: glass, Value: 2},
			{Start: week, Metric: "overlay.channels", Dims: alerts, Value: 2},
		},
	})

	want := [][]string{
		{"system / powered / -", "5", "10", "0", "4", "0", "0", "0"},
		{"system / songqueue / glass", "2", "30", "3", "0", "0", "0", "1"},
		{"custom / custom / alerts", "2", "20", "0", "0", "2", "0", "0"},
	}
	if got := cells(v.Overlays.Usage); !reflect.DeepEqual(got, want) {
		t.Errorf("usage = %v, want %v", got, want)
	}
	ranked := map[string][]string{
		"sections": barIDs(v.Overlays.Sections),
		"kinds":    barIDs(v.Overlays.Kinds),
		"variants": barIDs(v.Overlays.Variants),
	}
	wantRanked := map[string][]string{
		"sections": {"system", "custom", "tts"},
		"kinds":    {"songqueue", "custom", "powered", "chatbox", "mcsr", "pet", "tts"},
		"variants": {"glass", "alerts", "-"},
	}
	if !reflect.DeepEqual(ranked, wantRanked) {
		t.Errorf("rankings = %v, want %v", ranked, wantRanked)
	}
}

func barIDs(bars []analyticsview.Bar) []string {
	ids := make([]string, len(bars))
	for i, bar := range bars {
		ids[i] = bar.ID
	}
	return ids
}
