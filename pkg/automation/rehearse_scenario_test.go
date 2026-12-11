// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"fmt"
	"strings"
	"testing"

	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type rawJSON string

func act(kind string, params rawJSON) rawJSON {
	return rawJSON(fmt.Sprintf(`{"type":%q,"params":%s}`, kind, params))
}

func chat(text string) rawJSON { return act("chat", rawJSON(fmt.Sprintf(`{"text":%q}`, text))) }

func list(items ...rawJSON) rawJSON {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = string(item)
	}
	return rawJSON("[" + strings.Join(parts, ",") + "]")
}

func definitionOf(t *testing.T, trigger, conditions, actions rawJSON) Definition {
	t.Helper()
	raw := `{"version":1,"trigger":` + trigger + `,"conditions":` + conditions + `,"actions":` + actions + `}`
	var def Definition
	require.NoError(t, codec.Unmarshal([]byte(raw), &def))
	return def
}

func eventTrigger(kind string, filters rawJSON) rawJSON {
	return rawJSON(fmt.Sprintf(`{"type":"event","params":{"kind":%q,"filters":%s}}`, kind, filters))
}

func triggerOnly(t *testing.T, trigger rawJSON) Definition {
	t.Helper()
	return definitionOf(t, trigger, "[]", list(chat("never")))
}

func TestDefaultScenarioMatchesItsTrigger(t *testing.T) {
	cases := []struct {
		name    string
		trigger rawJSON
		check   func(*testing.T, Scenario)
	}{
		{"command", `{"type":"command","params":{"name":"!hello"}}`, func(t *testing.T, s Scenario) {
			assert.Equal(t, "!hello @Lotti good luck", s.Message)
			assert.Equal(t, "@Lotti good luck", s.Args)
		}},
		{"exact command", `{"type":"command","params":{"name":"!Hello","match":"exact","case_sensitive":true}}`, func(t *testing.T, s Scenario) {
			assert.Equal(t, "!Hello", s.Message)
			assert.Empty(t, s.Args)
		}},
		{"anywhere word", `{"type":"command","params":{"name":"a\\1","match":"anywhere"}}`, func(t *testing.T, s Scenario) {
			assert.Equal(t, `I love a\1`, s.Message)
		}},
		{"regex word", `{"type":"command","params":{"name":"(?:^|[^\\p{L}\\p{N}_])cafe(?:$|[^\\p{L}\\p{N}_])","match":"regex"}}`, func(t *testing.T, s Scenario) {
			assert.Equal(t, "I love cafe", s.Message)
		}},
		{"cheer threshold", eventTrigger("channel.cheer", `{"amount":"1000"}`), func(t *testing.T, s Scenario) {
			assert.InDelta(t, 1000, *s.Bits, 0)
		}},
		{"raid threshold", eventTrigger("channel.raid", `{"viewers":"100"}`), func(t *testing.T, s Scenario) {
			assert.InDelta(t, 100, *s.Viewers, 0)
		}},
		{"gifted sub", eventTrigger("channel.subscribe", `{"tier":"2000","is_gift":"true"}`), func(t *testing.T, s Scenario) {
			assert.Equal(t, "2000", s.Tier)
			assert.True(t, *s.IsGift)
		}},
		{"stream online", eventTrigger("stream.online", `{}`), func(t *testing.T, s Scenario) {
			assert.Equal(t, "A cozy stream", s.Title)
			assert.True(t, s.Live)
		}},
		{"stream offline", eventTrigger("stream.offline", `{}`), func(t *testing.T, s Scenario) { assert.False(t, s.Live) }},
		{"reward", `{"type":"reward","params":{"reward_id":"r","title":"Highlight","cost":250}}`, func(t *testing.T, s Scenario) {
			assert.Equal(t, "r", s.RewardID)
			assert.Equal(t, "Highlight", s.Reward)
			assert.InDelta(t, 250, *s.Cost, 0)
		}},
		{"countdown", `{"type":"countdown","params":{"name":"timer"}}`, func(t *testing.T, s Scenario) {
			assert.Equal(t, "timer", s.Name)
		}},
		{"manual", `{"type":"manual"}`, func(t *testing.T, s Scenario) { assert.Empty(t, s.Args) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			def := triggerOnly(t, tc.trigger)
			scenario := DefaultScenario(def)
			tc.check(t, scenario)
			starts, reason := matchTrigger(def, scenario)
			assert.True(t, starts, "%+v", reason)
		})
	}
}

func TestEventFiltersApplyPerField(t *testing.T) {
	cases := []struct {
		kind, field, expected string
		passes, fails         func(*Scenario)
	}{
		{"channel.subscribe", "is_gift", "FALSE", func(s *Scenario) { s.IsGift = flag(false) }, func(s *Scenario) { s.IsGift = flag(true) }},
		{"channel.subscribe", "tier", "1000", func(s *Scenario) { s.Tier = "1000" }, func(s *Scenario) { s.Tier = "2000" }},
		{"channel.subscription.message", "months", "12", func(s *Scenario) { s.Months = num(14) }, func(s *Scenario) { s.Months = num(11) }},
		{"channel.subscription.message", "message", "welcome", func(s *Scenario) { s.Message = "WELCOME" }, func(s *Scenario) { s.Message = "welcome back" }},
		{"channel.subscription.gift", "amount", "5", func(s *Scenario) { s.GiftCount = num(5) }, func(s *Scenario) { s.GiftCount = num(4) }},
		{"channel.subscription.gift", "total", "20", func(s *Scenario) { s.Total = num(25) }, func(s *Scenario) { s.Total = num(19) }},
		{"channel.cheer", "amount", "1000", func(s *Scenario) { s.Bits = num(1000) }, func(s *Scenario) { s.Bits = num(1) }},
		{"channel.raid", "viewers", "100", func(s *Scenario) { s.Viewers = num(120) }, func(s *Scenario) { s.Viewers = num(42) }},
		{"channel.update", "category", "Chess", func(s *Scenario) { s.Category = "chess" }, func(s *Scenario) { s.Category = "Music" }},
		{"channel.ad_break.begin", "seconds", "90", func(s *Scenario) { s.Seconds = num(120) }, func(s *Scenario) { s.Seconds = num(89) }},
		{"channel.ad_break.begin", "seconds", "60", func(s *Scenario) { s.Seconds = num(60) }, func(s *Scenario) { s.Seconds = num(60.5) }},
		{"channel.ad_break.begin", "automatic", "true", func(s *Scenario) { s.Automatic = flag(true) }, func(s *Scenario) { s.Automatic = flag(false) }},
	}
	for _, tc := range cases {
		t.Run(tc.kind+" "+tc.field+" "+tc.expected, func(t *testing.T) {
			def := triggerOnly(t, eventTrigger(tc.kind, rawJSON(fmt.Sprintf(`{%q:%q}`, tc.field, tc.expected))))
			pass, miss := Scenario{Live: true}, Scenario{Live: true}
			tc.passes(&pass)
			tc.fails(&miss)
			starts, _ := matchTrigger(def, pass)
			assert.True(t, starts)
			starts, reason := matchTrigger(def, miss)
			assert.False(t, starts)
			require.NotNil(t, reason)
			assert.Equal(t, "trigger_filter", reason.Reason)
			assert.Equal(t, tc.field, reason.Values["field"])
			assert.Equal(t, tc.expected, reason.Values["expected"])
		})
	}
}

func TestTimerHonoursOfflineSetting(t *testing.T) {
	cases := []struct{ live, offlineOK, starts bool }{{true, false, true}, {false, false, false}, {false, true, true}}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("live=%v offline_ok=%v", tc.live, tc.offlineOK), func(t *testing.T) {
			def := triggerOnly(t, rawJSON(fmt.Sprintf(`{"type":"timer","params":{"offline_ok":%v}}`, tc.offlineOK)))
			starts, _ := matchTrigger(def, Scenario{Live: tc.live})
			assert.Equal(t, tc.starts, starts)
		})
	}
}
