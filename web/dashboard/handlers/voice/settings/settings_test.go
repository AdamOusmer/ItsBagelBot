// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings_test

import (
	"testing"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/domain/rpc/projection"

	"ItsBagelBot/web/dashboard/handlers/voice/settings"
	"ItsBagelBot/web/dashboard/services"
)

var validAlerts = settings.Fields{
	"ttsLiveOnly": "true", "ttsMinBits": "100", "subTts": "false", "subTtsStyle": "hype", "subTtsVoice": "Charon",
	"cheerTts": "true", "cheerTtsStyle": "calm", "cheerTtsVoice": "",
}

func merged(base, extra settings.Fields) settings.Fields {
	out := settings.Fields{}
	for key, value := range base {
		out[key] = value
	}
	for key, value := range extra {
		out[key] = value
	}
	return out
}

func TestParseVoiceRefusals(t *testing.T) {
	account := settings.Fields{"voice": "Kore", "enabled": "true", "max_seconds": "120", "expected_rev": "9"}
	cases := []struct {
		name   string
		fields settings.Fields
		want   settings.ErrKey
	}{
		{"empty body", settings.Fields{}, settings.InvalidInput},
		{"only unknown fields", settings.Fields{"actor_id": "97", "expected_rev": "9"}, settings.InvalidInput},
		{"alert keys without a revision", settings.Fields{"ttsLiveOnly": "true"}, settings.InvalidInput},
		{"malformed revision", settings.Fields{"voice": "Kore", "expected_rev": "x"}, settings.InvalidInput},
		{"negative revision", merged(account, settings.Fields{"expected_rev": "-1"}), settings.InvalidInput},
		{"wrong voice casing", merged(account, settings.Fields{"voice": "kore"}), "voice.invalidVoice"},
		{"missing voice", merged(account, settings.Fields{"voice": ""}), "voice.invalidVoice"},
		{"invalid switch", merged(account, settings.Fields{"enabled": "yes"}), settings.InvalidInput},
		{"below the minimum", merged(account, settings.Fields{"max_seconds": "4"}), "voice.invalidMaxLength"},
		{"above the maximum", merged(account, settings.Fields{"max_seconds": "121"}), "voice.invalidMaxLength"},
		{"fractional seconds", merged(account, settings.Fields{"max_seconds": "5.5"}), "voice.invalidMaxLength"},
		{"empty limit", merged(account, settings.Fields{"max_seconds": ""}), "voice.invalidMaxLength"},
		{"invalid override", merged(merged(account, validAlerts), settings.Fields{"subTtsVoice": "Unknown"}), "voice.invalidVoice"},
		{"invalid style", merged(merged(account, validAlerts), settings.Fields{"subTtsStyle": "toString"}), "voice.invalidStyle"},
		{"negative bits", merged(merged(account, validAlerts), settings.Fields{"ttsMinBits": "-1"}), "voice.invalidMinBits"},
		{"fractional bits", merged(merged(account, validAlerts), settings.Fields{"ttsMinBits": "1.5"}), "voice.invalidMinBits"},
		{"missing bits", merged(merged(account, validAlerts), settings.Fields{"ttsMinBits": ""}), "voice.invalidMinBits"},
		{"unsafe bits", merged(merged(account, validAlerts), settings.Fields{"ttsMinBits": "9007199254740992"}), "voice.invalidMinBits"},
	}
	for _, c := range cases {
		if _, got := settings.ParseVoice(c.fields); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

type voiceShape struct {
	alerts     int
	hasRev     bool
	accountSet bool
}

func TestParseVoiceAccepts(t *testing.T) {
	cases := []struct {
		name       string
		fields     settings.Fields
		alerts     int
		hasRev     bool
		accountSet bool
	}{
		{"voice only, no revision", settings.Fields{"voice": "Charon"}, 0, false, true},
		{"switch with revision", settings.Fields{"enabled": "false", "expected_rev": "9"}, 0, true, true},
		{"limit with revision", settings.Fields{"max_seconds": "60", "expected_rev": "7"}, 0, true, true},
		{"only sent alert keys", settings.Fields{"ttsMinBits": "100", "cheerTtsStyle": "calm", "expected_rev": "9"}, 2, true, false},
		{"alerts and settings", settings.Fields{"ttsLiveOnly": "true", "voice": "Zephyr", "expected_rev": "9"}, 1, true, true},
		{"unpermitted fields are dropped", merged(validAlerts, settings.Fields{"followMessage": "x", "expected_rev": "9"}), len(validAlerts), true, false},
	}
	for _, c := range cases {
		save, bad := settings.ParseVoice(c.fields)
		got := voiceShape{alerts: len(save.Alerts), hasRev: save.ExpectedRev != nil, accountSet: !save.Account.Empty()}
		if bad != "" || got != (voiceShape{c.alerts, c.hasRev, c.accountSet}) {
			t.Errorf("%s: got %+v, %q", c.name, save, bad)
		}
	}
}

func TestAccountPatchKeepsTheRestOfTheSettings(t *testing.T) {
	save, _ := settings.ParseVoice(settings.Fields{"enabled": "false", "expected_rev": "9"})
	stored := overlaysrpc.TtsSettings{Enabled: true, Voice: "Puck", MaxSeconds: 45}
	got := save.Account.Apply(stored)
	want := overlaysrpc.TtsSettings{Voice: "Puck", MaxSeconds: 45}
	if got.Voice != want.Voice || got.MaxSeconds != want.MaxSeconds {
		t.Errorf("got %+v", got)
	}
	if got.Enabled {
		t.Errorf("enabled stayed on: %+v", got)
	}
}

func TestParseCommand(t *testing.T) {
	cases := []struct {
		name   string
		fields settings.Fields
		want   settings.ErrKey
	}{
		{"max chars zero", settings.Fields{"maxChars": "0", "expected_rev": "0"}, "voice.invalidMaxChars"},
		{"max chars over", settings.Fields{"maxChars": "501", "expected_rev": "0"}, "voice.invalidMaxChars"},
		{"negative user cooldown", settings.Fields{"userCooldown": "-1", "expected_rev": "0"}, "voice.invalidCooldown"},
		{"cooldown over a day", settings.Fields{"cooldown": "86401", "expected_rev": "0"}, "voice.invalidCooldown"},
		{"unknown permission", settings.Fields{"permission": "owner", "expected_rev": "0"}, settings.InvalidInput},
		{"unknown style", settings.Fields{"style": "loud", "expected_rev": "0"}, "voice.invalidStyle"},
		{"unknown voice", settings.Fields{"voice": "Nobody", "expected_rev": "0"}, "voice.invalidVoice"},
		{"no revision", settings.Fields{"maxChars": "10"}, settings.InvalidInput},
		{"no fields", settings.Fields{"expected_rev": "0"}, settings.InvalidInput},
		{"valid", settings.Fields{"maxChars": " 10 ", "permission": "mod", "voice": "", "expected_rev": "3"}, ""},
	}
	for _, c := range cases {
		if _, got := settings.ParseCommand(c.fields); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestParseCommandSplitsEnabledFromTheConfig(t *testing.T) {
	save, bad := settings.ParseCommand(settings.Fields{"enabled": "true", "maxChars": " 10 ", "expected_rev": "3"})
	if bad != "" || save.ExpectedRev != 3 {
		t.Fatalf("got %+v, %q", save, bad)
	}
	if save.Enabled == nil || !*save.Enabled {
		t.Errorf("enabled = %v, want true", save.Enabled)
	}
	if _, kept := save.Partial["enabled"]; kept {
		t.Errorf("enabled stayed in the partial %v", save.Partial)
	}
	if save.Partial["maxChars"] != "10" {
		t.Errorf("partial %v", save.Partial)
	}
}

func TestEditStateIgnoresInternalRevisionAndPrefersTheRowRevision(t *testing.T) {
	row := &projection.ModuleView{Name: "alerts", Revision: 9, Configs: []byte(`{"__rev":4,"cheerTtsStyle":"calm","n":3,"flag":true,"gone":null}`)}
	config, revision := services.ModuleEditState(row)
	want := map[string]string{"cheerTtsStyle": "calm", "n": "3", "flag": "true", "gone": ""}
	if revision != 9 || len(config) != len(want) {
		t.Fatalf("got %v, %d", config, revision)
	}
	for key, value := range want {
		if config[key] != value {
			t.Errorf("%s = %q, want %q", key, config[key], value)
		}
	}
	legacy := &projection.ModuleView{Name: "alerts", Configs: []byte(`{"__rev":4}`)}
	if _, revision := services.ModuleEditState(legacy); revision != 4 {
		t.Errorf("legacy revision %d", revision)
	}
	if config, revision := services.ModuleEditState(nil); len(config) != 0 || revision != 0 {
		t.Errorf("missing row gave %v, %d", config, revision)
	}
}

func TestConfigsFillDefaults(t *testing.T) {
	alerts := settings.AlertConfig(map[string]string{"cheerTtsStyle": "calm", "followMessage": "x"})
	wantAlerts := map[string]string{
		"ttsLiveOnly": "true", "ttsMinBits": "100", "subTts": "true", "subTtsStyle": "hype", "subTtsVoice": "",
		"cheerTts": "true", "cheerTtsStyle": "calm", "cheerTtsVoice": "",
	}
	command := settings.CommandConfig(nil)
	wantCommand := map[string]string{
		"cooldown": "0", "userCooldown": "30", "maxChars": "200", "prefixName": "true", "voice": "", "style": "warm", "replyDenied": "false",
	}
	for name, pair := range map[string][2]map[string]string{"alerts": {alerts, wantAlerts}, "command": {command, wantCommand}} {
		if len(pair[0]) != len(pair[1]) {
			t.Errorf("%s: got %v", name, pair[0])
		}
		for key, value := range pair[1] {
			if pair[0][key] != value {
				t.Errorf("%s.%s = %q, want %q", name, key, pair[0][key], value)
			}
		}
	}
}
