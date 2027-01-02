// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"maps"
	"os"
	"slices"
	"testing"

	domain "ItsBagelBot/internal/domain/overlays"
	"ItsBagelBot/internal/domain/overlays/feed"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/codec"
)

type gatewayProtocol struct {
	Feed             []feed.Frame                   `json:"feed"`
	Templates        map[domain.Template]feed.Frame `json:"templates"`
	TtsRevokedPrefix string                         `json:"tts_revoked_prefix"`
}

func readGatewayProtocol(t *testing.T) gatewayProtocol {
	t.Helper()
	data, err := os.ReadFile("protocol.json")
	if err != nil {
		t.Fatal(err)
	}
	var protocol gatewayProtocol
	if err = codec.Unmarshal(data, &protocol); err != nil {
		t.Fatal(err)
	}
	return protocol
}

func TestGatewayFeedContract(t *testing.T) {
	protocol := readGatewayProtocol(t)
	want := []feed.Frame{feed.FrameSongs, feed.FrameRanked, "chat", "pet"}
	slices.Sort(want)
	slices.Sort(protocol.Feed)
	if !slices.Equal(want, protocol.Feed) {
		t.Fatalf("gateway feed %v, expected browser frames %v", protocol.Feed, want)
	}
}

func TestGatewayTemplateAndRevocationContract(t *testing.T) {
	protocol := readGatewayProtocol(t)
	want := map[domain.Template]feed.Frame{
		domain.TemplatePowered: "",
		domain.TemplateSongs:   feed.FrameSongs,
		domain.TemplateMCSR:    feed.FrameRanked,
		domain.TemplatePet:     "pet",
	}
	if !maps.Equal(want, protocol.Templates) {
		t.Fatalf("gateway templates %v, expected %v", protocol.Templates, want)
	}
	if protocol.TtsRevokedPrefix != overlaysrpc.TtsRevokedPrefix {
		t.Fatalf("gateway revocation prefix %q, expected %q", protocol.TtsRevokedPrefix, overlaysrpc.TtsRevokedPrefix)
	}
}
