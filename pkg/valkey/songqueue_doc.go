// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"

	"ItsBagelBot/pkg/codec"

	valkey_go "github.com/valkey-io/valkey-go"
)

const songQueueDocPrefix = "songqueue:doc:"

type SongQueueEntry struct {
	TrackID       string   `json:"tid"`
	Title         string   `json:"title"`
	Artists       []string `json:"artists,omitempty"`
	DurationMS    int64    `json:"dur"`
	ArtworkURL    string   `json:"art,omitempty"`
	URL           string   `json:"url,omitempty"`
	RequesterID   string   `json:"req_id"`
	RequesterName string   `json:"req_name"`
	EnqueuedAt    int64    `json:"at"`
	Position      int      `json:"-"`
}

type SongQueueDoc struct {
	Current *SongQueueEntry  `json:"current,omitempty"`
	Up      []SongQueueEntry `json:"up,omitempty"`
}

func SongQueueDocument(broadcasterID string) CASDocument {
	return CASDocument{Key: songQueueDocPrefix + broadcasterID}
}

func ReadSongQueueDoc(ctx context.Context, client valkey_go.Client, broadcasterID string) (SongQueueDoc, error) {
	raw, err := SongQueueDocument(broadcasterID).Read(ctx, client)
	if err != nil || raw == "" {
		return SongQueueDoc{}, err
	}
	var doc SongQueueDoc
	err = codec.Unmarshal([]byte(raw), &doc)
	return doc, err
}
