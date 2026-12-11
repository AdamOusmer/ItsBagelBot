// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"slices"
	"strings"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	pkgvalkey "ItsBagelBot/pkg/valkey"
)

const (
	visibleUpNext    = 10
	playerWindow     = 20
	recentWriteGrace = 15_000
)

type QueueRow struct {
	TID       string `json:"tid"`
	Title     string `json:"title"`
	Artists   string `json:"artists"`
	Requester string `json:"requester"`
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
}

func rowOf(entry pkgvalkey.SongQueueEntry) QueueRow {
	return QueueRow{TID: entry.TrackID, Title: entry.Title, Artists: strings.Join(entry.Artists, ", "), Requester: entry.RequesterName}
}

func ShapeQueue(doc pkgvalkey.SongQueueDoc, live *gossiprpc.SpotifyQueueReply, now int64) QueueView {
	visible := queueEntries{current: doc.Current, up: slices.Clone(doc.Up)}
	player := playerItems(live)
	if player != nil {
		visible = reconcile(visible, *player, now)
	}
	view := renderQueue(visible)
	if player != nil {
		view.Progress = progressOf(live, view, player.currentID)
	}
	return view
}

func playerItems(live *gossiprpc.SpotifyQueueReply) *playerIDs {
	if live == nil {
		return nil
	}
	var upcoming []string
	for _, track := range live.UpNext {
		if track.ID != "" {
			upcoming = append(upcoming, track.ID)
		}
	}
	currentID := ""
	if live.Current != nil {
		currentID = live.Current.ID
	}
	if currentID == "" && len(upcoming) == 0 {
		return nil
	}
	return &playerIDs{currentID: currentID, upcoming: upcoming}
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

func renderQueue(visible queueEntries) QueueView {
	view := QueueView{Up: []QueueRow{}}
	if visible.current != nil {
		row := rowOf(*visible.current)
		view.Current = &row
	}
	for _, entry := range visible.up[:min(len(visible.up), visibleUpNext)] {
		view.Up = append(view.Up, rowOf(entry))
	}
	return view
}

func reconcile(entries queueEntries, player playerIDs, now int64) queueEntries {
	playing := alignCurrent(entries, player.currentID)
	return queueEntries{current: playing.current, up: filterUpcoming(playing.up, player.upcoming, now)}
}

func alignCurrent(entries queueEntries, currentID string) queueEntries {
	if currentID == "" {
		return queueEntries{up: entries.up}
	}
	if entries.current != nil && entries.current.TrackID == currentID {
		return entries
	}
	index := slices.IndexFunc(entries.up, func(entry pkgvalkey.SongQueueEntry) bool { return entry.TrackID == currentID })
	if index < 0 {
		return queueEntries{up: entries.up}
	}
	return queueEntries{current: &entries.up[index], up: entries.up[index+1:]}
}

func matchUpcoming(up []pkgvalkey.SongQueueEntry, upcoming []string) map[int]bool {
	available := map[string]int{}
	for _, id := range upcoming {
		available[id]++
	}
	matched := map[int]bool{}
	for i := len(up) - 1; i >= 0; i-- {
		if available[up[i].TrackID] == 0 {
			continue
		}
		available[up[i].TrackID]--
		matched[i] = true
	}
	return matched
}

type unmatchedWindow struct {
	lastMatch int
	fill      int
	cutoff    int64
}

func filterUpcoming(up []pkgvalkey.SongQueueEntry, upcoming []string, now int64) []pkgvalkey.SongQueueEntry {
	matched := matchUpcoming(up, upcoming)
	window := unmatchedWindow{lastMatch: -1, fill: len(upcoming), cutoff: now - recentWriteGrace}
	for index := range matched {
		window.lastMatch = max(window.lastMatch, index)
	}
	kept := []pkgvalkey.SongQueueEntry{}
	for index, entry := range up {
		if matched[index] || keepUnmatched(entry, index, window) {
			kept = append(kept, entry)
		}
	}
	return kept
}

func keepUnmatched(entry pkgvalkey.SongQueueEntry, index int, window unmatchedWindow) bool {
	if index < window.lastMatch {
		return false
	}
	return window.fill >= playerWindow || entry.EnqueuedAt <= 0 || entry.EnqueuedAt >= window.cutoff
}
