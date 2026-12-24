// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays_test

import (
	"testing"

	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsageOfClassifiesSectionKindAndVariant(t *testing.T) {
	starters := func(id string) bool { return id == "alerts" }
	songs := func(style overlaysrpc.SongStyle) *overlaysrpc.SongsConfig {
		return &overlaysrpc.SongsConfig{Style: style}
	}
	for _, tc := range []struct {
		name     string
		doc      overlays.Document
		starters overlays.Starters
		want     overlaysrpc.Usage
	}{
		{"powered without settings", overlays.Document{Kind: overlays.KindSystem, Template: overlays.TemplatePowered}, starters, overlaysrpc.Usage{Section: "system", Kind: "powered", Variant: "classic"}},
		{"powered without style", overlays.Document{Kind: overlays.KindSystem, Template: overlays.TemplatePowered, Config: &overlaysrpc.PoweredConfig{}}, starters, overlaysrpc.Usage{Section: "system", Kind: "powered", Variant: "classic"}},
		{"powered badge style", overlays.Document{Kind: overlays.KindSystem, Template: overlays.TemplatePowered, Config: &overlaysrpc.PoweredConfig{Style: overlaysrpc.PoweredInk}}, starters, overlaysrpc.Usage{Section: "system", Kind: "powered", Variant: "ink"}},
		{"song style", overlays.Document{Kind: overlays.KindSystem, Template: overlays.TemplateSongs, Songs: songs(overlaysrpc.SongStyleStrip)}, starters, overlaysrpc.Usage{Section: "system", Kind: "songqueue", Variant: "strip"}},
		{"song without style", overlays.Document{Kind: overlays.KindSystem, Template: overlays.TemplateSongs, Songs: songs("")}, starters, overlaysrpc.Usage{Section: "system", Kind: "songqueue", Variant: "glass"}},
		{"song without settings", overlays.Document{Kind: overlays.KindSystem, Template: overlays.TemplateSongs}, starters, overlaysrpc.Usage{Section: "system", Kind: "songqueue", Variant: "glass"}},
		{"starter copy", overlays.Document{Kind: overlays.KindCustom, ID: "alerts"}, starters, overlaysrpc.Usage{Section: "custom", Kind: "custom", Variant: "alerts"}},
		{"own custom", overlays.Document{Kind: overlays.KindCustom, ID: "my scene"}, starters, overlaysrpc.Usage{Section: "custom", Kind: "custom", Variant: "-"}},
		{"starters unknown", overlays.Document{Kind: overlays.KindCustom, ID: "alerts"}, nil, overlaysrpc.Usage{Section: "custom", Kind: "custom", Variant: "-"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := codec.Marshal(tc.doc)
			require.NoError(t, err)
			assert.Equal(t, tc.want, overlays.UsageOf(raw, tc.starters))
		})
	}
}

func TestUsageVariantsListEveryStyleAndStarter(t *testing.T) {
	variants := overlays.UsageVariants([]string{"alerts"})
	assert.Len(t, variants, len(overlaysrpc.SongStyles())+len(overlaysrpc.PoweredStyles())+2)
	assert.Subset(t, variants, []string{"-", "glass", "ticker", "classic", "ink", "alerts"})
}
