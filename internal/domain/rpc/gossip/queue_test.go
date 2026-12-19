// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gossiprpc

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlaybackCloneIsIndependent(t *testing.T) {
	track := SpotifyTrack{ID: "a", Artists: []string{"artist"}}
	shared := SpotifyQueueReply{Current: &track, UpNext: []SpotifyTrack{track}}
	first, second := shared.Clone(), shared.Clone()
	first.Current.ID = "changed"
	first.Current.Artists[0] = "current artist"
	first.UpNext[0].ID = "next"
	first.UpNext[0].Artists[0] = "next artist"
	require.Equal(t, SpotifyTrack{ID: "a", Artists: []string{"artist"}}, *shared.Current)
	require.Equal(t, shared, second)
	require.Equal(t, "current artist", first.Current.Artists[0])
}

func TestPlaybackCloneArtistBoundaries(t *testing.T) {
	source := SpotifyQueueReply{UpNext: []SpotifyTrack{{Artists: []string{"first"}}, {Artists: []string{"second"}}, {Artists: []string{}}, {}}}
	copy := source.Clone()
	require.Equal(t, source, copy)
	copy.UpNext[0].Artists = append(copy.UpNext[0].Artists, "extra")
	require.Equal(t, "second", copy.UpNext[1].Artists[0])
	require.Len(t, source.UpNext[0].Artists, 1)
}
