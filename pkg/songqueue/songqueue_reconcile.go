// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"slices"
	"time"
)

// Spotify may expose only the first part of its upcoming queue. A later
// matching request proves older unmatched requests were skipped; with a short
// queue, aged absent requests can also be retired. The grace interval protects
// a newly accepted POST while Spotify's read endpoint catches up.
func reconcileSongQueue(d *songQueueDoc, player PlayerQueueIDs, now time.Time) bool {
	if !allowSongObservation(d, player, now) {
		return false
	}
	if player.CurrentID == "" && len(player.UpcomingIDs) == 0 {
		return retirePlayedThrough(d, now)
	}
	currentChanged := reconcileCurrentSong(d, player)
	if currentChanged && d.Current != nil {
		d.Current.PlayingAt = player.ObservedAt
	}
	upcomingChanged := reconcileUpcomingSongs(d, player, now)
	return currentChanged || upcomingChanged
}

func allowSongObservation(d *songQueueDoc, player PlayerQueueIDs, now time.Time) bool {
	if d.Current != nil && stalePlayback(*d.Current, player.ObservedAt) {
		return false
	}
	if len(d.Up) == 0 {
		return true
	}
	h := &d.Up[0]
	if h.InFlight {
		if !h.NeedsReview(now.UnixMilli()) {
			return false
		}
		h.InFlight = false
	}
	return h.CompletedAt == 0 || player.ObservedAt > h.CompletedAt
}

func stalePlayback(current SongEntry, observed int64) bool {
	return observed > 0 && observed < current.PlayingAt
}

const idleRetireSlack = 5 * time.Minute
const absenceGrace = 15 * time.Second

// A private session also reads as an empty player, so an empty snapshot may
// only retire entries that have finished even if nothing was ever paused:
// enqueue time plus every duration ahead of them, plus slack.
func retirePlayedThrough(d *songQueueDoc, now time.Time) bool {
	cutoff := now.Add(-idleRetireSlack).UnixMilli()
	aheadMS := currentDurationMS(d.Current)
	currentRetired := retireCurrentIfPlayed(d, aheadMS, cutoff)
	waiting := len(d.Up)
	d.Up = slices.DeleteFunc(d.Up, func(entry SongEntry) bool {
		aheadMS += entry.DurationMS
		return playedThrough(entry, aheadMS, cutoff)
	})
	return currentRetired || len(d.Up) != waiting
}

func currentDurationMS(current *SongEntry) int64 {
	if current == nil {
		return 0
	}
	return current.DurationMS
}

func retireCurrentIfPlayed(d *songQueueDoc, aheadMS, cutoffMS int64) bool {
	if d.Current == nil || !playedThrough(*d.Current, aheadMS, cutoffMS) {
		return false
	}
	d.Current = nil
	return true
}

func playedThrough(entry SongEntry, aheadMS, cutoffMS int64) bool {
	at := max(entry.EnqueuedAt, entry.SentAt)
	return !entry.Unverified && at > 0 && at+aheadMS < cutoffMS
}

func reconcileCurrentSong(d *songQueueDoc, player PlayerQueueIDs) bool {
	currentID := player.CurrentID
	if len(d.Up) > 0 && d.Up[0].Repeat {
		return reconcileRepeat(d, player)
	}

	if currentID == "" {
		return clearCurrentSong(d)
	}
	if d.Current != nil && d.Current.TrackID == currentID {
		return false
	}
	i := queuedSongIndex(d.Up, currentID)
	if i < 0 {
		return clearCurrentSong(d)
	}
	entry := d.Up[i]
	d.Settle(&entry, true)
	entry.Unverified = false
	d.Current = &entry
	d.Up = remainingSongs(d.Up, i, player.UpcomingIDs)
	return true
}

func remainingSongs(up []SongEntry, index int, upcoming []string) []SongEntry {
	if index == 0 {
		return up[1:]
	}
	kept := up[:0]
	for _, e := range up[:index] {
		if e.Unverified || slices.Contains(upcoming, e.TrackID) {
			kept = append(kept, e)
		}
	}
	return append(kept, up[index+1:]...)
}

func reconcileRepeat(d *songQueueDoc, player PlayerQueueIDs) bool {
	head := d.Up[0]
	if player.CurrentID != head.TrackID {
		d.Up[0].Repeat = false
		d.Up[0].RepeatAfterMS = 0
		clearCurrentSong(d)
		return true
	}
	if player.Timed && slices.Contains(player.UpcomingIDs, head.TrackID) {
		d.Up[0].RepeatAfterMS = player.ProgressMS
		return false
	}
	if !player.Timed || player.ProgressMS >= head.RepeatAfterMS {
		d.Up[0].RepeatAfterMS = max(head.RepeatAfterMS, player.ProgressMS)
		return false
	}
	d.Settle(&head, true)
	head.Unverified = false
	head.Repeat = false
	head.RepeatAfterMS = 0
	d.Current = &head
	d.Up = d.Up[1:]
	return true
}

func clearCurrentSong(d *songQueueDoc) bool {
	if d.Current == nil {
		return false
	}
	d.Current = nil
	return true
}

func queuedSongIndex(up []SongEntry, trackID string) int {
	for i := range up {
		if up[i].TrackID == trackID {
			return i
		}
	}
	return -1
}

// Match duplicate track IDs from the tail: if one of two identical
// requests remains in Spotify, the older occurrence is the one that left.
func MatchUpcoming(up []SongEntry, upcomingIDs []string) ([]bool, int) {
	if len(up) == 0 {
		return nil, -1
	}
	if len(up) == 1 && slices.Contains(upcomingIDs, up[0].TrackID) {
		return []bool{true}, 0
	}
	if len(up) == 1 {
		return []bool{false}, -1
	}
	available := make(map[string]int, len(upcomingIDs))
	for _, id := range upcomingIDs {
		available[id]++
	}
	matched := make([]bool, len(up))
	lastMatch := -1
	for i := len(up) - 1; i >= 0; i-- {
		if available[up[i].TrackID] == 0 {
			continue
		}
		available[up[i].TrackID]--
		matched[i] = true
		lastMatch = max(lastMatch, i)
	}
	return matched, lastMatch
}

type songRetention struct {
	observedMS int64
	matched    []bool
	lastMatch  int
	shortQueue bool
	cutoff     int64
}

func (r songRetention) keep(entry SongEntry, index int) bool {
	if r.matched[index] {
		return true
	}
	if entry.Unverified {
		return r.recentlyMissing(entry) || !entry.NeedsReview(r.observedMS)
	}
	if index < r.lastMatch {
		return false
	}
	if !r.shortQueue {
		return r.recentlyMissing(entry)
	}
	if entry.SentAt > 0 {
		return entry.SentAt >= r.cutoff
	}
	return entry.EnqueuedAt <= 0 || entry.EnqueuedAt >= r.cutoff
}

func (r songRetention) recentlyMissing(entry SongEntry) bool {
	return !r.shortQueue && entry.MissingAt > r.cutoff
}

func missingSince(entry SongEntry, matched bool, now time.Time) int64 {
	if matched {
		return 0
	}
	if entry.MissingAt > 0 {
		return entry.MissingAt
	}
	return now.UnixMilli()
}

func reconcileUpcomingSongs(d *songQueueDoc, player PlayerQueueIDs, now time.Time) bool {
	upcomingIDs := player.UpcomingIDs
	if len(d.Up) == 0 {
		return false
	}
	matched, lastMatch := MatchUpcoming(d.Up, upcomingIDs)
	retention := songRetention{
		matched:    matched,
		lastMatch:  lastMatch,
		shortQueue: len(upcomingIDs) < 20,
		cutoff:     now.Add(-absenceGrace).UnixMilli(),
	}
	if player.CurrentID != "" {
		retention.observedMS = player.ObservedAt / 1_000_000
	}
	kept := d.Up[:0]
	changed := false
	for i, entry := range d.Up {
		entry.MissingAt = missingSince(entry, matched[i], now)
		entry.Listed = entry.Listed || player.shows(entry)
		if !retention.keep(entry, i) {
			retireSubmission(d, entry)
			changed = true
			continue
		}
		if matched[i] && entry.Unverified {
			d.Settle(&entry, true)
			entry.Unverified = false
			changed = true
		}
		kept = append(kept, entry)
	}
	d.Up = kept
	return changed
}
