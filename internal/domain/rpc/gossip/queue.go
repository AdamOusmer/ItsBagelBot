// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gossiprpc

import (
	"slices"
	"strconv"
)

const (
	SpotifyRequests = "spotify.requests"
	SpotifyUnqueue  = "spotify.unqueue"
)

type SpotifyUnqueueRequest struct {
	ChannelID string   `json:"channel_id"`
	IDs       []string `json:"request_ids"`
}

type SpotifyUnqueueReply struct {
	Removed int    `json:"removed"`
	Error   string `json:"error,omitempty"`
}

func ParseSongChannel(channel string) (uint64, bool) {
	id, err := strconv.ParseUint(channel, 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return id, strconv.FormatUint(id, 10) == channel
}

func (r SpotifyUnqueueRequest) ValidSelection() bool {
	seen := make(map[string]bool, len(r.IDs))
	for _, id := range r.IDs {
		if id == "" || seen[id] {
			return false
		}
		seen[id] = true
	}
	return len(seen) > 0
}

func (r SpotifyQueueReply) Clone() SpotifyQueueReply {
	if r.Current != nil {
		current := *r.Current
		current.Artists = slices.Clone(current.Artists)
		r.Current = &current
	}
	r.UpNext = slices.Clone(r.UpNext)
	total := 0
	for i := range r.UpNext {
		total += len(r.UpNext[i].Artists)
	}
	artists := make([]string, total)
	for i := range r.UpNext {
		if r.UpNext[i].Artists == nil {
			continue
		}
		n := copy(artists, r.UpNext[i].Artists)
		r.UpNext[i].Artists = artists[:n:n]
		artists = artists[n:]
	}
	return r
}
