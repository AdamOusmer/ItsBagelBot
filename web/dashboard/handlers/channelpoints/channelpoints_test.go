// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package channelpoints_test

import (
	"testing"

	"ItsBagelBot/web/dashboard/handlers/channelpoints"
)

func TestParseRewardCore(t *testing.T) {
	cases := []struct {
		name   string
		values map[string]string
		want   string
	}{
		{"valid", map[string]string{"title": "Hydrate", "cost": "100"}, ""},
		{"blank title", map[string]string{"title": " ", "cost": "100"}, "Title is required (max 45 characters)."},
		{"zero cost", map[string]string{"title": "a", "cost": "0"}, "Enter a valid point cost."},
		{"bad colour", map[string]string{"title": "a", "cost": "5", "color": "red"}, "Pick a valid colour."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, refusal := channelpoints.ParseRewardCore(func(name string) string { return c.values[name] })
			if refusal != c.want {
				t.Fatalf("refusal = %q, want %q", refusal, c.want)
			}
		})
	}
}
