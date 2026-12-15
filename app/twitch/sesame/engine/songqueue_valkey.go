// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

var (
	ErrSongQueueNeedsSync = errors.New("existing song requests need reconciliation")
	ErrSongQuotaReached   = errors.New("requester is at their song quota")
	ErrSongQueueFull      = errors.New("song queue is at its depth cap")
	errSongQueueStale     = errors.New("song queue changed under us")
)

type SongEntry = pkg_valkey.SongQueueEntry

type SongQueueSnapshot struct {
	Current *SongEntry
	UpNext  []SongEntry
}

type PlayerQueueIDs struct {
	CurrentID   string
	UpcomingIDs []string
}

type SongQueueLimits struct {
	RequireEmpty bool
	MaxDepth     int
	PerRequester int
}

type SongQueueStore interface {
	Add(ctx context.Context, broadcasterID uint64, entry SongEntry, limits SongQueueLimits) (pos int, err error)
	RetractOwn(ctx context.Context, broadcasterID uint64, requesterID string) (SongEntry, bool, error)
	RemoveAt(ctx context.Context, broadcasterID uint64, position int) (SongEntry, bool, error)
	SyncPlaying(ctx context.Context, broadcasterID uint64, trackID string) (bool, error)
	// SyncQueue reconciles the local request list with a fresh Spotify queue
	// snapshot. The visible upcoming list can be truncated, so it must not
	// discard unseen requests beyond that window.
	SyncQueue(ctx context.Context, broadcasterID uint64, player PlayerQueueIDs, depth int) (SongQueueSnapshot, error)
	Advance(ctx context.Context, broadcasterID uint64) (finished, nowPlaying *SongEntry, err error)
	Clear(ctx context.Context, broadcasterID uint64) error
	Snapshot(ctx context.Context, broadcasterID uint64, upNext int) (SongQueueSnapshot, error)
}

type songQueueDoc = pkg_valkey.SongQueueDoc

const casRetries = 5

type ValkeySongQueueStore struct {
	client valkey.Client
	ttl    time.Duration
	log    *zap.Logger
}

func NewValkeySongQueueStore(client valkey.Client, ttl time.Duration, log *zap.Logger) *ValkeySongQueueStore {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	if log == nil {
		log = zap.NewNop()
	}
	return &ValkeySongQueueStore{client: pkg_valkey.Primary(client), ttl: ttl, log: log}
}

type (
	docKey string
	rawDoc string
)

func songQueueDocKey(id uint64) docKey {
	return docKey(pkg_valkey.SongQueueDocument(strconv.FormatUint(id, 10)).Key)
}

type docState struct {
	key docKey
	raw rawDoc
	doc songQueueDoc
}

func (s *ValkeySongQueueStore) readDoc(ctx context.Context, key docKey) (rawDoc, error) {
	raw, err := pkg_valkey.CASDocument{Key: string(key)}.Read(ctx, s.client)
	return rawDoc(raw), err
}

func (s *ValkeySongQueueStore) cas(ctx context.Context, st docState, newDoc rawDoc) (bool, error) {
	return pkg_valkey.CASDocument{Key: string(st.key), TTL: s.ttl}.Swap(ctx, s.client, string(st.raw), string(newDoc))
}

func (s *ValkeySongQueueStore) mutate(ctx context.Context, broadcasterID uint64, fn func(*songQueueDoc) error) error {
	for range casRetries {
		st, err := s.loadDoc(ctx, broadcasterID)
		if err != nil {
			return err
		}
		if err := fn(&st.doc); err != nil {
			return err
		}
		done, err := s.commit(ctx, st)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
	return errSongQueueStale
}

func (s *ValkeySongQueueStore) loadDoc(ctx context.Context, broadcasterID uint64) (docState, error) {
	st := docState{key: songQueueDocKey(broadcasterID)}
	raw, err := s.readDoc(ctx, st.key)
	if err != nil {
		return st, err
	}
	st.raw = raw
	if raw == "" {
		return st, nil
	}
	if err := codec.Unmarshal([]byte(raw), &st.doc); err != nil {
		s.log.Warn("songqueue: undecodable document, resetting",
			module.BIDField(broadcasterID), zap.Error(err))
		st.doc = songQueueDoc{}
	}
	return st, nil
}

func (s *ValkeySongQueueStore) commit(ctx context.Context, st docState) (bool, error) {
	newB, err := codec.Marshal(st.doc)
	if err != nil {
		return false, err
	}
	newDoc := rawDoc(newB)
	if newDoc == st.raw {
		return true, nil
	}
	return s.cas(ctx, st, newDoc)
}

func (s *ValkeySongQueueStore) Add(ctx context.Context, broadcasterID uint64, entry SongEntry, limits SongQueueLimits) (int, error) {
	var pos int
	err := s.mutate(ctx, broadcasterID, func(d *songQueueDoc) error {
		snapshot := SongQueueSnapshot{Current: d.Current, UpNext: d.Up}
		if err := limits.Check(snapshot, entry.RequesterID); err != nil {
			return err
		}
		entry.EnqueuedAt = time.Now().UnixMilli()
		d.Up = append(d.Up, entry)
		pos = len(d.Up)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return pos, nil
}

func (l SongQueueLimits) Check(queue SongQueueSnapshot, requester string) error {
	occupied := queue.Current != nil || len(queue.UpNext) != 0
	if l.RequireEmpty && occupied {
		return ErrSongQueueNeedsSync
	}
	if l.requesterAtQuota(queue.UpNext, requester) {
		return ErrSongQuotaReached
	}
	if l.queueFull(queue.UpNext) {
		return ErrSongQueueFull
	}
	return nil
}

func (l SongQueueLimits) requesterAtQuota(up []SongEntry, requesterID string) bool {
	if l.PerRequester <= 0 {
		return false
	}
	mine := 0
	for i := range up {
		if up[i].RequesterID != requesterID {
			continue
		}
		mine++
		if mine >= l.PerRequester {
			return true
		}
	}
	return false
}

func (l SongQueueLimits) queueFull(up []SongEntry) bool {
	return l.MaxDepth > 0 && len(up) >= l.MaxDepth
}

func (s *ValkeySongQueueStore) RetractOwn(ctx context.Context, broadcasterID uint64, requesterID string) (SongEntry, bool, error) {
	return s.removeWhere(ctx, broadcasterID, func(up []SongEntry) int {
		for i := len(up) - 1; i >= 0; i-- {
			if up[i].RequesterID == requesterID {
				return i
			}
		}
		return noSongIndex
	})
}

func (s *ValkeySongQueueStore) RemoveAt(ctx context.Context, broadcasterID uint64, position int) (SongEntry, bool, error) {
	return s.removeWhere(ctx, broadcasterID, func(up []SongEntry) int {
		if position < 1 || position > len(up) {
			return noSongIndex
		}
		return position - 1
	})
}

const noSongIndex = -1

func (s *ValkeySongQueueStore) removeWhere(ctx context.Context, broadcasterID uint64, pick func(up []SongEntry) int) (SongEntry, bool, error) {
	var (
		out SongEntry
		ok  bool
	)
	err := s.mutate(ctx, broadcasterID, func(d *songQueueDoc) error {
		i := pick(d.Up)
		if i == noSongIndex {
			return nil
		}
		out = d.Up[i]
		out.Position = i + 1
		d.Up = append(d.Up[:i], d.Up[i+1:]...)
		ok = true
		return nil
	})
	return out, ok, err
}

func (s *ValkeySongQueueStore) SyncPlaying(ctx context.Context, broadcasterID uint64, trackID string) (bool, error) {
	changed := false
	err := s.mutate(ctx, broadcasterID, func(d *songQueueDoc) error {
		changed = false
		if trackID == "" {
			return nil
		}
		if d.Current != nil && d.Current.TrackID == trackID {
			return nil
		}
		for i := range d.Up {
			if d.Up[i].TrackID != trackID {
				continue
			}
			entry := d.Up[i]
			d.Current = &entry
			d.Up = d.Up[i+1:]
			changed = true
			return nil
		}
		return nil
	})
	return changed, err
}

func (s *ValkeySongQueueStore) SyncQueue(ctx context.Context, broadcasterID uint64, player PlayerQueueIDs, depth int) (SongQueueSnapshot, error) {
	var doc songQueueDoc
	err := s.mutate(ctx, broadcasterID, func(d *songQueueDoc) error {
		reconcileSongQueue(d, player, time.Now())
		doc = *d
		return nil
	})
	if err != nil {
		return SongQueueSnapshot{}, err
	}
	return songSnapshot(doc, depth), nil
}

// Spotify may expose only the first part of its upcoming queue. A later
// matching request proves older unmatched requests were skipped; with a short
// queue, aged absent requests can also be retired. The grace interval protects
// a newly accepted POST while Spotify's read endpoint catches up.
func reconcileSongQueue(d *songQueueDoc, player PlayerQueueIDs, now time.Time) bool {
	if player.CurrentID == "" && len(player.UpcomingIDs) == 0 {
		return retirePlayedThrough(d, now)
	}
	currentChanged := reconcileCurrentSong(d, player.CurrentID)
	upcomingChanged := reconcileUpcomingSongs(d, player.UpcomingIDs, now)
	return currentChanged || upcomingChanged
}

const idleRetireSlack = 5 * time.Minute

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
	return entry.EnqueuedAt > 0 && entry.EnqueuedAt+aheadMS < cutoffMS
}

func reconcileCurrentSong(d *songQueueDoc, currentID string) bool {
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
	d.Current = &entry
	d.Up = d.Up[i+1:]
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
func matchUpcomingSongs(up []SongEntry, upcomingIDs []string) ([]bool, int) {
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
		if i > lastMatch {
			lastMatch = i
		}
	}
	return matched, lastMatch
}

type songRetention struct {
	matched    []bool
	lastMatch  int
	shortQueue bool
	cutoff     int64
}

func (r songRetention) keep(entry SongEntry, index int) bool {
	if r.matched[index] {
		return true
	}
	if index < r.lastMatch {
		return false
	}
	if !r.shortQueue {
		return true
	}
	return entry.EnqueuedAt <= 0 || entry.EnqueuedAt >= r.cutoff
}

func reconcileUpcomingSongs(d *songQueueDoc, upcomingIDs []string, now time.Time) bool {
	matched, lastMatch := matchUpcomingSongs(d.Up, upcomingIDs)
	retention := songRetention{
		matched:    matched,
		lastMatch:  lastMatch,
		shortQueue: len(upcomingIDs) < 20,
		cutoff:     now.Add(-15 * time.Second).UnixMilli(),
	}
	kept := d.Up[:0]
	changed := false
	for i, entry := range d.Up {
		// A full Spotify window may hide later requests. A shorter window
		// is sufficient evidence that an older, absent request is gone.
		if !retention.keep(entry, i) {
			changed = true
			continue
		}
		kept = append(kept, entry)
	}
	d.Up = kept
	return changed
}

func (s *ValkeySongQueueStore) Advance(ctx context.Context, broadcasterID uint64) (*SongEntry, *SongEntry, error) {
	var (
		finished   *SongEntry
		nowPlaying *SongEntry
	)
	err := s.mutate(ctx, broadcasterID, func(d *songQueueDoc) error {
		if len(d.Up) == 0 {
			finished = d.Current
			d.Current = nil
			return nil
		}
		finished = d.Current
		head := d.Up[0]
		d.Current = &head
		nowPlaying = &head
		d.Up = d.Up[1:]
		return nil
	})
	return finished, nowPlaying, err
}

func (s *ValkeySongQueueStore) Clear(ctx context.Context, broadcasterID uint64) error {
	return s.mutate(ctx, broadcasterID, func(d *songQueueDoc) error {
		d.Current = nil
		d.Up = nil
		return nil
	})
}

func (s *ValkeySongQueueStore) Snapshot(ctx context.Context, broadcasterID uint64, upNext int) (SongQueueSnapshot, error) {
	raw, err := s.readDoc(ctx, songQueueDocKey(broadcasterID))
	if err != nil || raw == "" {
		return SongQueueSnapshot{}, err
	}
	var doc songQueueDoc
	if err := codec.Unmarshal([]byte(raw), &doc); err != nil {
		return SongQueueSnapshot{}, err
	}
	return songSnapshot(doc, upNext), nil
}

func songSnapshot(doc songQueueDoc, depth int) SongQueueSnapshot {
	if depth < 0 || depth > len(doc.Up) {
		depth = len(doc.Up)
	}
	snap := SongQueueSnapshot{Current: doc.Current, UpNext: doc.Up[:depth:depth]}
	for i := range snap.UpNext {
		snap.UpNext[i].Position = i + 1
	}
	return snap
}
