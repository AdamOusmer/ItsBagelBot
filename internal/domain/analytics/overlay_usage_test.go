// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analytics_test

import (
	"testing"

	catalog "ItsBagelBot/internal/domain/analytics"
	"github.com/stretchr/testify/require"
)

func TestOverlayMetricsAcceptOnlyCatalogedDimensions(t *testing.T) {
	reg := catalog.NewRegistry(map[catalog.Kind][]string{catalog.KindOverlayVariant: {"-", "glass", "alerts"}})
	for _, tc := range []struct {
		name   string
		metric catalog.Metric
		typ    catalog.Type
		dims   []string
		valid  bool
	}{
		{"opens", catalog.OverlayOpens, catalog.Counter, []string{"system", "powered", "-"}, true},
		{"seconds", catalog.OverlaySeconds, catalog.Counter, []string{"system", "songqueue", "glass"}, true},
		{"shows", catalog.OverlayShows, catalog.Counter, []string{"tts", "tts", "-"}, true},
		{"closes", catalog.OverlayCloses, catalog.Counter, []string{"system", "powered", "-"}, true},
		{"channels", catalog.OverlayChannels, catalog.Distinct, []string{"custom", "custom", "alerts"}, true},
		{"adds", catalog.OverlayAdds, catalog.Counter, []string{"custom", "custom", "-"}, true},
		{"removes", catalog.OverlayRemoves, catalog.Counter, []string{"system", "songqueue", "glass"}, true},
		{"restyles", catalog.OverlayRestyles, catalog.Counter, []string{"system", "songqueue", "glass"}, true},
		{"dashboard overlays page", catalog.DashboardViews, catalog.Counter, []string{"overlays", "owner"}, true},
		{"unknown section", catalog.OverlayOpens, catalog.Counter, []string{"page", "powered", "-"}, false},
		{"unknown kind", catalog.OverlayOpens, catalog.Counter, []string{"system", "vinyl", "-"}, false},
		{"unregistered variant", catalog.OverlayOpens, catalog.Counter, []string{"system", "songqueue", "vinyl"}, false},
		{"free text variant", catalog.OverlayAdds, catalog.Counter, []string{"custom", "custom", "My Scene"}, false},
		{"channels as a counter", catalog.OverlayChannels, catalog.Counter, []string{"system", "powered", "-"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.valid, catalog.Valid(tc.metric, tc.typ, tc.dims, reg))
		})
	}
}
