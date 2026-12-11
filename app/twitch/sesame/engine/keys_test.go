// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"testing"

	"ItsBagelBot/internal/domain/event/data"
)

func TestKeyLiterals(t *testing.T) {
	const id uint64 = 12345
	got := map[string]string{
		"greet":           greetKey(id),
		"queue_open":      (&ValkeyQueueStore{}).queue(id).Open,
		"queue_line":      (&ValkeyQueueStore{}).queue(id).Line,
		"loyalty_tick":    loyaltyTickKey(id),
		"recent":          recentChannelKey(channelID(id)),
		"songqueue_doc":   string(songQueueDocKey(id)),
		"emoteplay":       emoteplayKey(id),
		"personality":     personalityKey("fact", id),
		"counter_channel": counterRef{id, "hydrate"}.channelKey(),
		"counter_viewer":  counterRef{id, "hydrate"}.viewerKey(),
		"counter_scope":   counterRef{id, "hydrate"}.scopeKey(),
		"balance":         balanceKey(id, 678),
		"timer":           timerRef{id, "t1"}.scheduleKey(),
		"campaign":        campaignKey(id, 255),
		"entry_command":   entryField(data.CounterScopeCommand, 0, "raid"),
		"entry_viewer_cm": entryField(data.CounterScopeViewerCommand, 7, "raid"),
		"entry_viewer":    entryField(data.CounterScopeViewer, 7, ""),
	}
	want := map[string]string{
		"greet":           "bagel:greeted:12345",
		"queue_open":      "queue:open:12345",
		"queue_line":      "queue:line:12345",
		"loyalty_tick":    "loyaltick:12345",
		"recent":          "am:recent:12345",
		"songqueue_doc":   "songqueue:doc:12345",
		"emoteplay":       "emoteplay:v1:12345",
		"personality":     "personality:fact:12345",
		"counter_channel": "loyal:cnt:c:12345:hydrate",
		"counter_viewer":  "loyal:cnt:v:12345:hydrate",
		"counter_scope":   "scope:12345:hydrate",
		"balance":         "loyal:bal:12345:678",
		"timer":           "timer:12345:t1",
		"campaign":        "am:tmpl:12345:ff",
		"entry_command":   "raid:0",
		"entry_viewer_cm": "raid:7",
		"entry_viewer":    "7",
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s key = %q, want %q", name, got[name], w)
		}
	}
}
