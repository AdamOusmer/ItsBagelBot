// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"cmp"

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
	return overlaysrpc.Usage{Section: overlaysrpc.SectionSystem, Kind: overlaysrpc.UsageKind(doc.Template), Variant: systemVariant(doc)}
}

func systemVariant(doc Document) overlaysrpc.UsageVariant {
	switch doc.Template {
	case TemplateSongs:
		songs := cmp.Or(doc.Songs, &overlaysrpc.SongsConfig{})
		return styleVariant(songs.Style, overlaysrpc.DefaultSongsConfig().Style)
	case TemplatePowered:
		config := cmp.Or(doc.Config, &overlaysrpc.PoweredConfig{})
		return styleVariant(config.Style, overlaysrpc.PoweredClassic)
	default:
		return overlaysrpc.NoVariant
	}
}

func styleVariant[S ~string](style, fallback S) overlaysrpc.UsageVariant {
	return overlaysrpc.UsageVariant(cmp.Or(style, fallback))
}

func starterVariant(id string, starters Starters) overlaysrpc.UsageVariant {
	if starters != nil && starters(id) {
		return overlaysrpc.UsageVariant(id)
	}
	return overlaysrpc.NoVariant
}

func styleNames[S ~string](styles []S) []string {
	names := make([]string, len(styles))
	for i, style := range styles {
		names[i] = string(style)
	}
	return names
}

func UsageVariants(starters []string) []string {
	variants := append([]string{string(overlaysrpc.NoVariant)}, styleNames(overlaysrpc.SongStyles())...)
	variants = append(variants, styleNames(overlaysrpc.PoweredStyles())...)
	return append(variants, starters...)
}
