// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"

	"ItsBagelBot/pkg/songqueue"
)

type SongEntry = songqueue.SongEntry
type SongReward = songqueue.SongReward
type SongQueueSnapshot = songqueue.SongQueueSnapshot
type SongQueueLimits = songqueue.SongQueueLimits

var ErrSongQuotaReached = songqueue.ErrSongQuotaReached
var ErrSongQueueFull = songqueue.ErrSongQueueFull
var ErrSongArtistLimit = songqueue.ErrSongArtistLimit
var ErrSongDuplicate = songqueue.ErrSongDuplicate

type SongWatcher interface {
	Wake(context.Context, uint64) error
}

type SongQueueStore interface {
	songqueue.Requests
	ResolveAdmission(context.Context, songqueue.AdmissionKey) (int, error)
}
