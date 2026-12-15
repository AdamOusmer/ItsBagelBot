// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"ItsBagelBot/internal/domain/overlays/feed"
)

func TestGatewayFeedContract(t *testing.T) {
	data, err := os.ReadFile("protocol.json")
	if err != nil {
		t.Fatal(err)
	}
	var protocol struct {
		Feed []feed.Frame `json:"feed"`
	}
	if err = json.Unmarshal(data, &protocol); err != nil {
		t.Fatal(err)
	}
	want := []feed.Frame{"snapshot", feed.FrameStats, feed.FrameCredits, feed.FrameCreditsReplace, feed.FrameSubathon, feed.FrameControl, feed.FrameSongs}
	slices.Sort(want)
	slices.Sort(protocol.Feed)
	if !slices.Equal(want, protocol.Feed) {
		t.Fatalf("gateway feed %v, producers %v", protocol.Feed, want)
	}
}
