// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package module_test

import (
	"testing"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/pkg/codec"
)

func TestIngressLanePreservesStoredPriority(t *testing.T) {
	for _, tc := range []struct {
		payload, name, stored string
	}{
		{`{"lane":"standard"}`, "standard", "0"},
		{`{"lane":"premium"}`, "premium", "1"},
		{`{"lane":"stream"}`, "stream", "2"},
		{`{"lane":"other"}`, "standard", "0"},
		{`{}`, "standard", "0"},
	} {
		var env lane.Envelope
		if err := codec.Unmarshal([]byte(tc.payload), &env); err != nil {
			t.Fatal(err)
		}
		priority := module.RegressFromLane(env.Lane)
		stored, err := codec.Marshal(priority)
		if err != nil {
			t.Fatal(err)
		}
		if string(stored) != tc.stored || priority.String() != tc.name {
			t.Errorf("%s: got %s stored as %s", tc.payload, priority, stored)
		}
	}
}
