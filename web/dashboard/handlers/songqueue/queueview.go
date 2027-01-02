// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"slices"
	"strings"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	songs "ItsBagelBot/pkg/songqueue"
	pkgvalkey "ItsBagelBot/pkg/valkey"
)

const (
	playerWindow     = 20
	recentWriteGrace = 15_000
)

type QueueRow struct {
	RequestID   string `json:"requestId"`
	Delivery    string `json:"delivery"`
	TID         string `json:"tid"`
	Title       string `json:"title"`
	Artists     string `json:"artists"`
	Requester   string `json:"requester"`
	RequesterID string `json:"requesterId"`
}

type QueueProgress struct {
	PositionMS int64 `json:"positionMs"`
	DurationMS int64 `json:"durationMs"`
	Playing    bool  `json:"playing"`
}

type QueueView struct {
	Current  *QueueRow      `json:"current"`
	Up       []QueueRow     `json:"up"`
	Progress *QueueProgress `json:"progress,omitempty"`
}

type queueEntries struct {
	current *pkgvalkey.SongQueueEntry
	up      []pkgvalkey.SongQueueEntry
}

type playerIDs struct {
	currentID string
	upcoming  []string
	progress  int64
	timed     bool
}

func rowOf(entry pkgvalkey.SongQueueEntry) QueueRow {
	return QueueRow{RequestID: pkgvalkey.SongRequestID(entry), TID: entry.TrackID, Title: entry.Title, Artists: strings.Join(entry.Artists, ", "), Requester: entry.RequesterName, RequesterID: entry.RequesterID}
}

func ShapeQueue(doc pkgvalkey.SongQueueDoc, live *gossiprpc.SpotifyQueueReply, now int64) QueueView {
	visible := queueEntries{current: doc.Current, up: doc.Up}
	player := playerItems(live, len(doc.Up) > 0)
	if player != nil {
		visible = reconcile(visible, *player, now)
	}
	view := renderQueue(visible, len(doc.Waiting), now)
	for _, entry := range doc.Waiting {
		row := rowOf(entry)
		row.Delivery = "waiting"
		view.Up = append(view.Up, row)
	}
	if player != nil {
		view.Progress = progressOf(live, view, player.currentID)
	}
	return view
}

func playerItems(live *gossiprpc.SpotifyQueueReply, needUpcoming bool) *playerIDs {
	if live == nil {
		return nil
	}
	currentID := ""
	if live.Current != nil {
		currentID = live.Current.ID
	}
	var upcoming []string
	if needUpcoming || currentID == "" {
		upcoming = songs.PlayerQueueIDsOf(*live).UpcomingIDs
	}
	if currentID == "" && len(upcoming) == 0 {
		return nil
	}
	return &playerIDs{currentID: currentID, upcoming: upcoming, progress: live.ProgressMS, timed: live.DurationMS > 0}
}

func playingTrack(view QueueView, currentID string) bool {
	return view.Current != nil && view.Current.TID == currentID
}

func progressOf(live *gossiprpc.SpotifyQueueReply, view QueueView, currentID string) *QueueProgress {
	if !playingTrack(view, currentID) || live.DurationMS <= 0 {
		return nil
	}
	position := min(max(live.ProgressMS, 0), live.DurationMS)
	return &QueueProgress{PositionMS: position, DurationMS: live.DurationMS, Playing: live.Playing}
}

func renderQueue(visible queueEntries, waiting int, now int64) QueueView {
	view := QueueView{Up: make([]QueueRow, 0, len(visible.up)+waiting)}
	if visible.current != nil {
		row := rowOf(*visible.current)
		view.Current = &row
	}
	for _, entry := range visible.up {
		row := rowOf(entry)
		row.Delivery = deliveryOf(entry, now)
		view.Up = append(view.Up, row)
	}
	return view
}

func deliveryOf(entry pkgvalkey.SongQueueEntry, now int64) string {
	switch {
	case entry.NeedsReview(now):
		return "review"
	case entry.Unverified:
		return "checking"
	default:
		return "sent"
	}
}

func reconcile(entries queueEntries, player playerIDs, now int64) queueEntries {
	if len(entries.up) > 0 && repeatStarted(entries.up[0], player) {
		entries.current = &entries.up[0]
		entries.up = entries.up[1:]
	}
	playing := alignCurrent(entries, player.currentID)
	return queueEntries{current: playing.current, up: filterUpcoming(playing.up, player.upcoming, now)}
}

func repeatStarted(head pkgvalkey.SongQueueEntry, player playerIDs) bool {
	if head.InFlight || !player.timed {
		return false
	}
	if slices.Contains(player.upcoming, head.TrackID) {
		return false
	}
	return head.TrackID == player.currentID && player.progress < head.RepeatAfterMS
}

func alignCurrent(entries queueEntries, currentID string) queueEntries {
	if currentID == "" {
		return queueEntries{up: entries.up}
	}
	if entries.current != nil && entries.current.TrackID == currentID {
		return entries
	}
	index := slices.IndexFunc(entries.up, func(entry pkgvalkey.SongQueueEntry) bool {
		if entry.InFlight || entry.Repeat {
			return false
		}
		return entry.TrackID == currentID && entry.RepeatAfterMS == 0
	})
	if index < 0 {
		return queueEntries{up: entries.up}
	}
	return queueEntries{current: &entries.up[index], up: entries.up[index+1:]}
}

type unmatchedWindow struct {
	lastMatch int
	fill      int
	cutoff    int64
}

func filterUpcoming(up []pkgvalkey.SongQueueEntry, upcoming []string, now int64) []pkgvalkey.SongQueueEntry {
	if len(up) == 0 {
		return nil
	}
	matched, last := songs.MatchUpcoming(up, upcoming)
	window := unmatchedWindow{lastMatch: last, fill: len(upcoming), cutoff: now - recentWriteGrace}
	kept := make([]pkgvalkey.SongQueueEntry, 0, len(up))
	for index, entry := range up {
		if matched[index] && !entry.InFlight {
			entry.Unverified = false
		}
		if matched[index] || keepUnmatched(entry, index, window) {
			kept = append(kept, entry)
		}
	}
	return kept
}

func keepUnmatched(entry pkgvalkey.SongQueueEntry, index int, window unmatchedWindow) bool {
	if entry.Unverified {
		return true
	}
	if index < window.lastMatch {
		return false
	}
	if window.fill >= playerWindow {
		return true
	}
	if entry.SentAt > 0 {
		return entry.SentAt >= window.cutoff
	}
	return entry.EnqueuedAt <= 0 || entry.EnqueuedAt >= window.cutoff
}
