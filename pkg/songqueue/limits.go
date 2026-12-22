// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"errors"
	"slices"
)

var (
	ErrSongQuotaReached = errors.New("requester is at their song quota")
	ErrSongQueueFull    = errors.New("song queue is at its depth cap")
	ErrSongArtistLimit  = errors.New("song queue holds enough songs by this artist")
	ErrSongDuplicate    = errors.New("song is already in the queue")
)

var admissionRefusals = map[string]error{
	"quota":        ErrSongQuotaReached,
	"full":         ErrSongQueueFull,
	"artist_limit": ErrSongArtistLimit,
	"duplicate":    ErrSongDuplicate,
}

func refusalCode(err error) string {
	for code, refusal := range admissionRefusals {
		if errors.Is(err, refusal) {
			return code
		}
	}
	return ""
}

type SongQueueLimits struct {
	MaxDepth         int
	PerRequester     int
	PerArtist        int
	RefuseDuplicates bool
}

func (l SongQueueLimits) Check(queue SongQueueSnapshot, wanted SongEntry) error {
	switch {
	case l.refusesDuplicate(queue, wanted):
		return ErrSongDuplicate
	case atLimit(queue.UpNext, l.PerRequester, func(e SongEntry) bool { return e.RequesterID == wanted.RequesterID }):
		return ErrSongQuotaReached
	case atLimit(queue.UpNext, l.PerArtist, func(e SongEntry) bool { return sharesArtist(e, wanted) }):
		return ErrSongArtistLimit
	case atLimit(queue.UpNext, l.MaxDepth, func(SongEntry) bool { return true }):
		return ErrSongQueueFull
	}
	return nil
}

func (l SongQueueLimits) refusesDuplicate(queue SongQueueSnapshot, wanted SongEntry) bool {
	if !l.RefuseDuplicates {
		return false
	}
	if queue.Current != nil && sameSong(*queue.Current, wanted) {
		return true
	}
	return slices.ContainsFunc(queue.UpNext, func(e SongEntry) bool { return sameSong(e, wanted) })
}

func atLimit(up []SongEntry, limit int, counts func(SongEntry) bool) bool {
	if limit <= 0 {
		return false
	}
	matched := 0
	for _, e := range up {
		if counts(e) {
			matched++
		}
	}
	return matched >= limit
}

func sameSong(a, b SongEntry) bool {
	if a.TrackID == b.TrackID {
		return true
	}
	return a.Title == b.Title && sharesArtist(a, b)
}

func sharesArtist(a, b SongEntry) bool {
	return slices.ContainsFunc(a.Artists, func(name string) bool { return slices.Contains(b.Artists, name) })
}
