// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"bagel.local/policy/ranking"
)

type searchCatalog map[string]gossiprpc.SpotifyTrack

func (c searchCatalog) rank(found searchItems) []ranking.Item {
	items := make([]ranking.Item, len(found.Items))
	for i, item := range found.Items {
		track := *shapeTrack(item)
		c[track.ID] = track
		items[i] = ranking.Item{
			Track: ranking.Track{
				ID: track.ID, Name: track.Name, Artists: track.Artists, Album: track.Album,
				DurationMS: track.DurationMS, ImageURL: track.ImageURL, URL: track.URL,
			},
			ISRC: item.ExternalIDs.ISRC, Compilation: item.Album.Type == "compilation", Playable: item.Playable,
		}
	}
	return items
}

func (c searchCatalog) restore(ranked ranking.Track) gossiprpc.SpotifyTrack {
	known := c[ranked.ID]
	return gossiprpc.SpotifyTrack{
		ID: ranked.ID, Name: ranked.Name, Artists: ranked.Artists, ArtistIDs: known.ArtistIDs,
		Album: ranked.Album, AlbumID: known.AlbumID, Explicit: known.Explicit,
		DurationMS: ranked.DurationMS, ImageURL: ranked.ImageURL, URL: ranked.URL,
	}
}
