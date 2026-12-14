// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/codec"
)

type Starters func(id string) bool

func UsageOf(document codec.RawMessage, starters Starters) overlaysrpc.Usage {
	var doc Document
	_ = codec.Unmarshal(document, &doc)
	return classify(doc, starters)
}

func classify(doc Document, starters Starters) overlaysrpc.Usage {
	if doc.Kind == KindCustom {
		return overlaysrpc.Usage{Section: overlaysrpc.SectionCustom, Kind: overlaysrpc.UsageCustom, Variant: starterVariant(doc.ID, starters)}
	}
	usage := overlaysrpc.Usage{Section: overlaysrpc.SectionSystem, Kind: overlaysrpc.UsageKind(doc.Template), Variant: overlaysrpc.NoVariant}
	if doc.Template == TemplateSongs {
		usage.Variant = overlaysrpc.UsageVariant(songStyle(doc.Songs))
	}
	return usage
}

func starterVariant(id string, starters Starters) overlaysrpc.UsageVariant {
	if starters != nil && starters(id) {
		return overlaysrpc.UsageVariant(id)
	}
	return overlaysrpc.NoVariant
}

func songStyle(songs *overlaysrpc.SongsConfig) overlaysrpc.SongStyle {
	if songs == nil || songs.Style == "" {
		return overlaysrpc.DefaultSongsConfig().Style
	}
	return songs.Style
}

func UsageVariants(starters []string) []string {
	variants := []string{string(overlaysrpc.NoVariant)}
	for _, style := range overlaysrpc.SongStyles {
		variants = append(variants, string(style))
	}
	return append(variants, starters...)
}
