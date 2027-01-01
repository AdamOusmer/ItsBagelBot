// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"slices"
	"strings"
)

func songName(title string, artists []string) string {
	if title == "" || len(artists) == 0 {
		return ""
	}
	return strings.ToLower(title + "\n" + artists[0])
}

// Spotify can list a song under another track ID; resending it would play it twice.
func (p PlayerQueueIDs) shows(entry SongEntry) bool {
	if slices.Contains(p.UpcomingIDs, entry.TrackID) {
		return true
	}
	name := songName(entry.Title, entry.Artists)
	return name != "" && slices.Contains(p.Songs, name)
}

func neverArrived(entry SongEntry) bool {
	if entry.Unverified || entry.Listed {
		return false
	}
	if entry.Resent || entry.CancelRetry {
		return false
	}
	return entry.SentAt > 0 && entry.MissingAt-entry.SentAt < handoffLead.Milliseconds()
}

func retireSubmission(d *songQueueDoc, entry SongEntry) {
	if !neverArrived(entry) {
		d.Settle(&entry, false)
		return
	}
	entry.Resent = true
	entry.SentAt = 0
	entry.CompletedAt = 0
	entry.MissingAt = 0
	entry.SkipUntil = 0
	d.Waiting = slices.Insert(d.Waiting, 0, entry)
}
