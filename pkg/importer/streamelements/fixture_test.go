// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"fmt"
	"strings"
	"testing"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
)

func TestFullFixtureParse(t *testing.T) {
	res := parseDoc(t, string(readTestdata(t, "se-envelope-full.json")))
	m := res.Manifest
	cmds := m.Commands
	var disabled []string
	for _, c := range cmds {
		if c.Disabled {
			disabled = append(disabled, c.Name)
		}
	}
	var phrases, triggerResponses []string
	for _, tr := range m.Triggers {
		phrases = append(phrases, tr.Phrase)
		triggerResponses = append(triggerResponses, tr.Response)
	}
	hype := "{user} triggered the hype counter: $(count hype)"

	runChecks(t, []check{
		{"command count", len(cmds), 13},
		{"timer count", len(m.Timers), 3},
		{"trigger count", len(m.Triggers), 2},
		{"socials name", cmds[0].Name, "socials"},
		{"socials permission", cmds[0].Permission, catalog.PermEveryone},
		{"socials cooldown", cmds[0].CooldownSeconds, 10.0},
		{"socials aliases", cmds[0].Aliases, []string{"tw", "twitter"}},
		{"socials not online only", cmds[0].OnlineOnly, false},
		{"socials response", cmds[0].Responses[0], "Follow me on Twitter and Twitch!"},
		{"death counter permission", cmds[2].Permission, catalog.PermMod},
		{"death counter response", cmds[2].Responses[0], "{counter:deaths} deaths so far, blame {touser} this time"},
		{"roll permission", cmds[6].Permission, catalog.PermSub},
		{"roll random key", strings.Contains(cmds[6].Responses[0], "{random:5-10}"), true},
		{"roll choice key", strings.Contains(cmds[6].Responses[0], "{choice:pizza,pasta,garlic bread}"), true},
		{"permission tier command names", []string{cmds[8].Name, cmds[9].Name, cmds[10].Name, cmds[11].Name, cmds[12].Name},
			[]string{"gn", "dealwithit", "streamersecret", "lounge", "mystatus"}},
		{"permission tiers", []catalog.Perm{cmds[9].Permission, cmds[10].Permission, cmds[11].Permission, cmds[12].Permission},
			[]catalog.Perm{catalog.PermLeadMod, catalog.PermBroadcaster, catalog.PermEveryone, catalog.PermEveryone}},
		{"gn not online only", cmds[8].OnlineOnly, false},
		{"disabled upstream imported off", disabled, []string{"retired"}},
		{"keyword phrases", phrases, []string{"pog", "poggers"}},
		{"keyword responses", triggerResponses, []string{hype, hype}},
		{"first timer", m.Timers[0], importer.ManifestTimer{
			Message:           "Enjoying the stream? Follow {channel} so you never miss a live!",
			IntervalSeconds:   300,
			OnlineOnly:        new(false),
			MinChatLines:      5,
			ChatWindowMinutes: 5,
		}},
		{"second timer interval", m.Timers[1].IntervalSeconds, 900.0},
		{"second timer online only", *m.Timers[1].OnlineOnly, false},
		{"third timer message", m.Timers[2].Message, "Line one starring {user}\nLine two with a $(random.chatter) cameo"},
		{"warnings mirror onto the command", len(cmds[4].Warnings) >= 2, true},
	})
}

func TestFullFixtureDiagnosticCounts(t *testing.T) {
	res := parseDoc(t, string(readTestdata(t, "se-envelope-full.json")))
	counts := map[string]int{}
	for _, d := range res.Diagnostics {
		counts[fmt.Sprintf("%d|%s", d.ItemIndex, d.Code)]++
	}
	expected := map[string]int{
		"-1|command_regex_skipped":         1,
		"7|command_disabled_imported":      1,
		"-1|timer_disabled_skipped":        1,
		"1|command_type_reply":             1,
		"3|command_variable_unmapped":      1,
		"4|command_type_whisper":           1,
		"4|command_cost_unsupported":       1,
		"5|command_variable_unmapped":      1,
		"8|command_offline_only_widened":   1,
		"11|command_permission_unmapped":   1,
		"12|command_permission_unmapped":   1,
		"12|command_variable_unmapped":     2,
		"0|trigger_variable_unmapped":      1,
		"1|trigger_variable_unmapped":      1,
		"0|timer_offline_interval_dropped": 1,
		"1|timer_offline_only_widened":     1,
		"2|timer_offline_interval_dropped": 1,
		"2|timer_variable_unmapped":        1,
	}
	for key, want := range expected {
		if counts[key] != want {
			t.Errorf("%s: got %d, want %d", key, counts[key], want)
		}
	}
}
