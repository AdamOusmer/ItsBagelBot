// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"ItsBagelBot/pkg/importer"
	"reflect"
	"slices"
	"testing"
)

func checkActionPrefixDropped(t *testing.T, res importer.ParseResult) {
	if got := responsesOf(res); !reflect.DeepEqual(got, [][]string{{"waves at {user}"}}) {
		t.Errorf("responses = %q", got)
	}
	wantCodes(t, res.Diagnostics, []string{codeActionPrefixDropped})
}

func isBuiltinSkip(d importer.Diagnostic) bool {
	if d.ItemIndex != -1 {
		return false
	}
	return d.Code == codeBuiltinSkipped
}

func checkBuiltinSkipped(t *testing.T, res importer.ParseResult) {
	first := res.Diagnostics[0]
	if len(res.Manifest.Commands) != 1 || !isBuiltinSkip(first) {
		t.Errorf("commands=%d first=%+v", len(res.Manifest.Commands), first)
	}
}

func isDisabledNote(diags []importer.Diagnostic) bool {
	if len(diags) != 1 {
		return false
	}
	return diags[0].ItemIndex == 0 && diags[0].Severity == importer.SeverityWarn
}

func checkDisabledImported(t *testing.T, res importer.ParseResult) {
	if got := namesOf(res); !slices.Equal(got, []string{"hello", "other"}) {
		t.Errorf("names = %v", got)
	}
	if !res.Manifest.Commands[0].Disabled || res.Manifest.Commands[1].Disabled {
		t.Errorf("disabled flags = %+v", res.Manifest.Commands)
	}
	if !isDisabledNote(res.Diagnostics) {
		t.Errorf("diagnostics = %+v", res.Diagnostics)
	}
	wantCodes(t, res.Diagnostics, []string{codeDisabledImported})
}

func checkOnlineOnly(t *testing.T, res importer.ParseResult) {
	got := []bool{res.Manifest.Commands[0].OnlineOnly, res.Manifest.Commands[1].OnlineOnly}
	if namesOf(res)[0] != "live" || !slices.Equal(got, []bool{true, false}) {
		t.Errorf("names=%v online_only=%v", namesOf(res), got)
	}
}

func checkAliasDropped(t *testing.T, res importer.ParseResult) {
	if got := res.Manifest.Commands[0].Aliases; !slices.Equal(got, []string{"ok"}) {
		t.Errorf("aliases = %v", got)
	}
	wantCodes(t, res.Diagnostics, []string{importer.CodeAliasInvalid})
}

func checkEmptyResponseErrors(t *testing.T, res importer.ParseResult) {
	if got := errorCodes(res.Diagnostics); !slices.Equal(got, []string{importer.CodeResponseInvalid}) {
		t.Errorf("error codes = %v", got)
	}
}

func checkNameOrder(t *testing.T, res importer.ParseResult) {
	if got := namesOf(res); !slices.Equal(got, []string{"apple", "mango", "zebra"}) {
		t.Errorf("names = %v", got)
	}
}

func checkCooldowns(t *testing.T, res importer.ParseResult) {
	got := []float64{res.Manifest.Commands[0].CooldownSeconds, res.Manifest.Commands[1].CooldownSeconds}
	if !slices.Equal(got, []float64{20, 86400}) {
		t.Errorf("cooldowns = %v", got)
	}
}

func TestCommandHandling(t *testing.T) {
	cases := []struct {
		name  string
		rows  []doc
		check func(t *testing.T, res importer.ParseResult)
	}{
		{
			"a chat-action prefix is dropped and the text kept",
			[]doc{fbRow(doc{"response": ".me waves at $(user)"})},
			checkActionPrefixDropped,
		},
		{
			"a built-in command is skipped, not imported as a description",
			[]doc{fbRow(doc{"type": "default", "name": "dadjoke", "response": "Tells an unfunny dad joke."}), fbRow(nil)},
			checkBuiltinSkipped,
		},
		{
			"a command disabled online and offline is imported turned off",
			[]doc{fbRow(doc{"enabled_online": false, "enabled_offline": false}), fbRow(doc{"name": "other"})},
			checkDisabledImported,
		},
		{
			"live-only carries online_only, offline-only comes over always on",
			[]doc{fbRow(doc{"name": "live", "enabled_offline": false}), fbRow(doc{"name": "offline", "enabled_online": false})},
			checkOnlineOnly,
		},
		{
			"an alias that cannot be a command name is dropped with a note",
			[]doc{fbRow(doc{"aliases": []string{"ok", "bad alias"}})},
			checkAliasDropped,
		},
		{
			"an empty response errors so commit skips it",
			[]doc{fbRow(doc{"response": "   "})},
			checkEmptyResponseErrors,
		},
		{
			"rows are emitted in name order regardless of feed order",
			[]doc{fbRow(doc{"name": "zebra"}), fbRow(doc{"name": "apple"}), fbRow(doc{"name": "Mango"})},
			checkNameOrder,
		},
		{
			"cooldowns are taken at their widest and clamped when present",
			[]doc{fbRow(doc{"name": "a", "user_cooldown": 5, "global_cooldown": 20}), fbRow(doc{"name": "b", "cooldown": 999999})},
			checkCooldowns,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.check(t, mustParse(t, feed(tc.rows...)))
		})
	}
}
