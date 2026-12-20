// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"os"
	"slices"
	"testing"

	"ItsBagelBot/internal/domain/overlays/feed"
	"ItsBagelBot/pkg/codec"
)

func TestGatewayFeedContract(t *testing.T) {
	data, err := os.ReadFile("protocol.json")
	if err != nil {
		t.Fatal(err)
	}
	var protocol struct {
		Feed []feed.Frame `json:"feed"`
	}
	if err = codec.Unmarshal(data, &protocol); err != nil {
		t.Fatal(err)
	}
	want := []feed.Frame{feed.FrameSongs, feed.FrameRanked, "chat"}
	slices.Sort(want)
	slices.Sort(protocol.Feed)
	if !slices.Equal(want, protocol.Feed) {
		t.Fatalf("gateway feed %v, expected browser frames %v", protocol.Feed, want)
	}
}
