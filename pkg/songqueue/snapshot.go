// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/valkey"
)

type queueHead struct {
	Settlements   []valkey.SongSettlement `json:"settlements"`
	ChangingUntil int64                   `json:"changing_until"`
	Current       *SongEntry              `json:"current"`
	Up            [1]*SongEntry           `json:"up"`
	Waiting       [1]*SongEntry           `json:"waiting"`
}

func (raw rawDoc) head() (queueHead, error) {
	if raw == "" {
		return queueHead{}, nil
	}
	var head queueHead
	err := codec.UnmarshalFromString(string(raw), &head)
	return head, err
}

func (h queueHead) stable(current string) bool {
	if h.Up[0] != nil {
		return false
	}
	if h.Current == nil {
		return true
	}
	return current != "" && h.Current.TrackID == current
}

func (h queueHead) snapshot(depth int) SongQueueSnapshot {
	doc := songQueueDoc{Current: h.Current, Settlements: h.Settlements}
	if h.Up[0] != nil {
		doc.Up = []SongEntry{*h.Up[0]}
	}
	if h.Waiting[0] != nil {
		doc.Waiting = []SongEntry{*h.Waiting[0]}
	}
	return songSnapshot(doc, depth)
}

func (s *ValkeySongQueueStore) Snapshot(ctx context.Context, broadcasterID uint64, upNext int) (SongQueueSnapshot, error) {
	raw, err := s.readDoc(ctx, songQueueDocKey(broadcasterID))
	if err != nil || raw == "" {
		return SongQueueSnapshot{}, err
	}
	if upNext == 0 || upNext == 1 {
		head, err := raw.head()
		if err != nil {
			return SongQueueSnapshot{}, err
		}
		return head.snapshot(upNext), nil
	}
	var doc songQueueDoc
	if err := codec.UnmarshalFromString(string(raw), &doc); err != nil {
		return SongQueueSnapshot{}, err
	}
	return songSnapshot(doc, upNext), nil
}

func songSnapshot(doc songQueueDoc, depth int) SongQueueSnapshot {
	sent := len(doc.Up)
	ready := sent == 0 && len(doc.Waiting) > 0
	total := sent + len(doc.Waiting)
	if depth < 0 || depth > total {
		depth = total
	}
	snap := SongQueueSnapshot{Settlements: doc.Settlements, Ready: ready, Sent: min(sent, depth), Current: doc.Current}
	if depth > 0 {
		snap.UpNext = make([]SongEntry, depth)
		copied := copy(snap.UpNext, doc.Up)
		copy(snap.UpNext[copied:], doc.Waiting)
	}
	if len(doc.Waiting) > 0 {
		snap.WaitingSince = doc.Waiting[0].EnqueuedAt
	}
	for i := range snap.UpNext {
		snap.UpNext[i].Position = i + 1
	}
	return snap
}
