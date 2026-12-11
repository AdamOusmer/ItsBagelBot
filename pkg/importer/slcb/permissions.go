// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
)

type permKind int

const (
	permShared permKind = iota
	permAdjusted
	permUnmapped
)

type permOutcome struct {
	kind   permKind
	word   string
	perm   catalog.Perm
	reason func(raw string) string
}

func sharedWith(word string) permOutcome {
	return permOutcome{kind: permShared, word: word}
}

func adjustedTo(perm catalog.Perm, reason func(raw string) string) permOutcome {
	return permOutcome{kind: permAdjusted, perm: perm, reason: reason}
}

func gameWispReason(raw string) string {
	return "GameWisp subscriber permission " + importer.Quote(raw) + " imported as sub"
}

func editorReason(raw string) string {
	return "permission " + importer.Quote(raw) + " has no direct equivalent; mapped to lead_mod (both mean trusted staff above mods)"
}

func widenedRegulars() permOutcome {
	return permOutcome{kind: permUnmapped, reason: func(raw string) string {
		return "permission " + importer.Quote(raw) + " (channel regulars) has no tier here; widened to everyone, tighten it after import if needed"
	}}
}

func unknownSpelling() permOutcome {
	return permOutcome{kind: permUnmapped, reason: func(raw string) string {
		return "permission " + importer.Quote(raw) + " is not one this importer knows; defaulted to everyone"
	}}
}

var slcbPerms = map[string]permOutcome{
	"":                    sharedWith(""),
	"+a":                  sharedWith("everyone"),
	"everyone":            sharedWith("everyone"),
	"+s":                  sharedWith("subscriber"),
	"subscriber":          sharedWith("subscriber"),
	"subscribers":         sharedWith("subscriber"),
	"sub":                 sharedWith("subscriber"),
	"+gw":                 adjustedTo(catalog.PermSub, gameWispReason),
	"gamewisp subscriber": adjustedTo(catalog.PermSub, gameWispReason),
	"+m":                  sharedWith("moderator"),
	"moderator":           sharedWith("moderator"),
	"moderators":          sharedWith("moderator"),
	"mod":                 sharedWith("moderator"),
	"vip":                 sharedWith("vip"),
	"vips":                sharedWith("vip"),
	"streamer":            sharedWith("streamer"),
	"broadcaster":         sharedWith("streamer"),
	"owner":               sharedWith("streamer"),
	"caster":              sharedWith("streamer"),
	"+e":                  adjustedTo(catalog.PermLeadMod, editorReason),
	"editor":              adjustedTo(catalog.PermLeadMod, editorReason),
	"editors":             adjustedTo(catalog.PermLeadMod, editorReason),
	"+r":                  widenedRegulars(),
	"regular":             widenedRegulars(),
	"regulars":            widenedRegulars(),
}

func mapPermissionSLCB(raw string) (catalog.Perm, []importer.Diagnostic) {
	outcome, known := slcbPerms[importer.LowerJS(importer.TrimJS(raw))]
	if !known {
		outcome = unknownSpelling()
	}
	return applyPermOutcome(outcome, raw)
}

func applyPermOutcome(outcome permOutcome, raw string) (catalog.Perm, []importer.Diagnostic) {
	switch outcome.kind {
	case permShared:
		return sharedPerm(outcome.word)
	case permAdjusted:
		return outcome.perm, []importer.Diagnostic{importer.WarnDiag(-1, codePermissionAdjusted, outcome.reason(raw))}
	}
	return catalog.PermEveryone, []importer.Diagnostic{importer.WarnDiag(-1, importer.CodePermissionUnmapped, outcome.reason(raw))}
}

func sharedPerm(word string) (catalog.Perm, []importer.Diagnostic) {
	perm, recognized := importer.MapPermission(word)
	if recognized {
		return perm, nil
	}
	message := "permission " + importer.Quote(word) + " did not resolve against the shared permission table; defaulted to everyone"
	return perm, []importer.Diagnostic{importer.WarnDiag(-1, importer.CodePermissionUnmapped, message)}
}
