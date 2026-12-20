// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"sync"
	"time"

	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

var (
	ErrSongQuotaReached = errors.New("requester is at their song quota")
	ErrSongQueueFull    = errors.New("song queue is at its depth cap")
	errSongQueueStale   = errors.New("song queue changed under us")
)

type SongReward = pkg_valkey.SongSettlement

type SongEntry = pkg_valkey.SongQueueEntry

type SongQueueSnapshot struct {
	Current      *SongEntry
	UpNext       []SongEntry
	Ready        bool
	WaitingSince int64
	Settlements  []pkg_valkey.SongSettlement
	Sent         int
}

type PlayerQueueIDs struct {
	ObservedAt  int64
	Timed       bool
	ProgressMS  int64
	CurrentID   string
	UpcomingIDs []string
}

type SongQueueLimits struct {
	MaxDepth     int
	PerRequester int
}

type Requests interface {
	Add(ctx context.Context, broadcasterID uint64, entry SongEntry, limits SongQueueLimits) (int, error)
	RetractOwn(ctx context.Context, broadcasterID uint64, requesterID string) (SongEntry, bool, error)
	RemoveAt(ctx context.Context, broadcasterID uint64, position int) (SongEntry, bool, error)
	Clear(ctx context.Context, broadcasterID uint64) error
	Snapshot(ctx context.Context, broadcasterID uint64, upNext int) (SongQueueSnapshot, error)
}

type songQueueDoc = pkg_valkey.SongQueueDoc

type songWriter struct {
	busy chan struct{}
	refs int
}

type ValkeySongQueueStore struct {
	MigrateLegacy bool
	writers       map[uint64]*songWriter
	writersMu     sync.Mutex
	client        valkey.Client
	ttl           time.Duration
	log           *zap.Logger
}

func NewValkeySongQueueStore(client valkey.Client, ttl time.Duration, log *zap.Logger) *ValkeySongQueueStore {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	if log == nil {
		log = zap.NewNop()
	}
	return &ValkeySongQueueStore{writers: make(map[uint64]*songWriter), client: pkg_valkey.Primary(client), ttl: ttl, log: log}
}

type (
	docKey string
	rawDoc string
)

func songQueueDocKey(id uint64) docKey {
	return docKey(pkg_valkey.SongQueueDocument(strconv.FormatUint(id, 10)).Key)
}

type docState struct {
	key     docKey
	raw     rawDoc
	doc     songQueueDoc
	pending pkg_valkey.SongSkip
	wake    bool
}

func (s *ValkeySongQueueStore) readDoc(ctx context.Context, key docKey) (rawDoc, error) {
	doc := pkg_valkey.CASDocument{Key: string(key)}
	read := doc.Read
	if s.MigrateLegacy {
		read = doc.MigrateSongs
	}
	raw, err := read(ctx, s.client)
	return rawDoc(raw), err
}

func (s *ValkeySongQueueStore) claimWriter(ctx context.Context, channel uint64) (func(), error) {
	s.writersMu.Lock()
	w := s.writers[channel]
	if w == nil {
		w = &songWriter{busy: make(chan struct{}, 1)}
		s.writers[channel] = w
	}
	w.refs++
	s.writersMu.Unlock()
	select {
	case w.busy <- struct{}{}:
		return func() { <-w.busy; s.dropWriter(channel, w) }, nil
	case <-ctx.Done():
		s.dropWriter(channel, w)
		return nil, ctx.Err()
	}
}

func (s *ValkeySongQueueStore) dropWriter(channel uint64, w *songWriter) {
	s.writersMu.Lock()
	w.refs--
	if w.refs == 0 {
		delete(s.writers, channel)
	}
	s.writersMu.Unlock()
}

func waitForConflict(ctx context.Context, attempt int) error {
	if attempt == 0 {
		return nil
	}
	delay := time.Millisecond << min(attempt, 4)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay + rand.N(delay)):
		return nil
	}
}

type queuePreview func(rawDoc) (bool, error)

func (s *ValkeySongQueueStore) mutate(ctx context.Context, broadcasterID uint64, preview queuePreview, apply func(*songQueueDoc) error) error {
	release, err := s.claimWriter(ctx, broadcasterID)
	if err != nil {
		return err
	}
	defer release()
	return s.update(ctx, broadcasterID, preview, apply)
}

func (s *ValkeySongQueueStore) update(ctx context.Context, broadcasterID uint64, preview queuePreview, apply func(*songQueueDoc) error) error {
	for attempt := 0; ; attempt++ {
		if err := waitForConflict(ctx, attempt); err != nil {
			return err
		}
		st, done, err := s.loadDoc(ctx, broadcasterID, preview)
		if err != nil || done {
			return err
		}
		if err := st.apply(apply); err != nil {
			return err
		}
		done, err = s.commit(ctx, st)
		if err != nil || done {
			return err
		}
	}
}

func (st *docState) apply(fn func(*songQueueDoc) error) error {
	if st.doc.ChangingUntil > time.Now().UnixMilli() {
		return errSongQueueStale
	}
	before := st.doc
	st.pending = before.PendingSkip()
	if err := fn(&st.doc); err != nil {
		return err
	}
	st.wake = needsSongWake(before, st.doc)
	return nil
}

func (s *ValkeySongQueueStore) loadDoc(ctx context.Context, id uint64, preview queuePreview) (docState, bool, error) {
	st := docState{key: songQueueDocKey(id)}
	raw, err := s.readDoc(ctx, st.key)
	if err != nil {
		return st, false, err
	}
	st.raw = raw
	if preview != nil {
		done, err := preview(raw)
		if err != nil || done {
			return st, done, err
		}
	}
	if raw == "" {
		return st, false, nil
	}
	err = codec.UnmarshalFromString(string(raw), &st.doc)
	if err != nil {
		s.log.Warn("songqueue: undecodable document", zap.Uint64("channel", id), zap.Error(err))
	}
	return st, false, err
}

func (s *ValkeySongQueueStore) commit(ctx context.Context, st docState) (bool, error) {
	change := pkg_valkey.SongQueueChange{Before: string(st.raw), Wake: st.wake, Persist: len(st.doc.Settlements) > 0, Pending: st.pending, Remaining: st.doc.PendingSkip()}
	if !st.doc.Empty() {
		next, err := codec.MarshalToString(st.doc)
		if err != nil {
			return false, err
		}
		change.After = next
	}
	doc := pkg_valkey.CASDocument{Key: string(st.key), TTL: s.ttl}
	return doc.SwapSongs(ctx, s.client, change)
}

func (s *ValkeySongQueueStore) Add(ctx context.Context, broadcasterID uint64, entry SongEntry, limits SongQueueLimits) (int, error) {
	var position int
	err := s.mutate(ctx, broadcasterID, nil, func(d *songQueueDoc) error {
		d.ChangingUntil = 0
		expireSubmissions(d, entry.RequestID)
		snapshot, err := s.admissionView(ctx, broadcasterID, d)
		if err != nil {
			return err
		}
		position = snapshot.requestPosition(entry.RequestID)
		if position > 0 {
			return nil
		}
		if err := limits.Check(snapshot, entry.RequesterID); err != nil {
			return err
		}
		entry.EnqueuedAt = time.Now().UnixMilli()
		d.Waiting = append(d.Waiting, entry)
		position = len(snapshot.UpNext) + 1
		return nil
	})
	return position, err
}

func (s *ValkeySongQueueStore) admissionView(ctx context.Context, id uint64, d *songQueueDoc) (SongQueueSnapshot, error) {
	if s.MigrateLegacy {
		return SongQueueSnapshot{Current: d.Current, UpNext: d.Upcoming()}, nil
	}
	old, err := pkg_valkey.ReadLegacySongs(ctx, s.client, strconv.FormatUint(id, 10))
	if err != nil {
		return SongQueueSnapshot{}, err
	}
	return SongQueueSnapshot{Current: d.Current, UpNext: slices.Concat(old.Up, d.Up, d.Waiting)}, nil
}

func (s SongQueueSnapshot) requestPosition(id string) int {
	if id == "" {
		return 0
	}
	if s.Current != nil && s.Current.RequestID == id {
		return 1
	}
	return 1 + slices.IndexFunc(s.UpNext, func(e SongEntry) bool { return e.RequestID == id })
}

func (l SongQueueLimits) Check(queue SongQueueSnapshot, requester string) error {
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
	return s.removeWhere(ctx, broadcasterID, func(up []SongEntry, offset int) int {
		for i := len(up) - 1; i >= 0; i-- {
			if up[i].RequesterID == requesterID {
				return i
			}
		}
		return noSongIndex
	})
}

func (s *ValkeySongQueueStore) RemoveAt(ctx context.Context, broadcasterID uint64, position int) (SongEntry, bool, error) {
	return s.removeWhere(ctx, broadcasterID, func(up []SongEntry, offset int) int {
		positionInBagel := position - offset
		if positionInBagel < 1 || positionInBagel > len(up) {
			return noSongIndex
		}
		return positionInBagel - 1
	})
}

const noSongIndex = -1

func (s *ValkeySongQueueStore) removeWhere(ctx context.Context, broadcasterID uint64, pick func(up []SongEntry, offset int) int) (SongEntry, bool, error) {
	var (
		out SongEntry
		ok  bool
	)
	err := s.mutate(ctx, broadcasterID, nil, func(d *songQueueDoc) error {
		out, ok = SongEntry{}, false
		i := pick(d.Waiting, len(d.Up))
		if i == noSongIndex {
			return nil
		}
		d.Settle(&d.Waiting[i], false)
		out = d.Waiting[i]
		out.Position = len(d.Up) + i + 1
		d.Waiting = slices.Delete(d.Waiting, i, i+1)
		ok = true
		return nil
	})
	return out, ok, err
}

func (s *ValkeySongQueueStore) SyncPlaying(ctx context.Context, broadcasterID uint64, trackID string) (bool, error) {
	changed := false
	err := s.mutate(ctx, broadcasterID, nil, func(d *songQueueDoc) error {
		changed = false
		if trackID == "" {
			return nil
		}
		if d.Current != nil && d.Current.TrackID == trackID {
			return nil
		}
		for i := range d.Up {
			if d.Up[i].TrackID != trackID || d.Up[i].SentAt > 0 {
				continue
			}
			entry := d.Up[i]
			entry.PlayingAt = time.Now().UnixNano()
			d.Current = &entry
			d.Up = remainingSongs(d.Up, i, nil)
			changed = true
			return nil
		}
		return nil
	})
	return changed, err
}

func (s *ValkeySongQueueStore) SyncQueue(ctx context.Context, broadcasterID uint64, player PlayerQueueIDs, depth int) (SongQueueSnapshot, error) {
	var snapshot SongQueueSnapshot
	var preview queuePreview
	if depth == 0 || depth == 1 {
		preview = func(raw rawDoc) (bool, error) {
			head, err := raw.head()
			if err != nil {
				return false, err
			}
			if head.ChangingUntil > time.Now().UnixMilli() {
				return false, errSongQueueStale
			}
			if !head.stable(player.CurrentID) {
				return false, nil
			}
			snapshot = head.snapshot(depth)
			return true, nil
		}
	}
	err := s.mutate(ctx, broadcasterID, preview, func(d *songQueueDoc) error {
		reconcileSongQueue(d, player, time.Now())
		snapshot = songSnapshot(*d, depth)
		return nil
	})
	if err != nil {
		return SongQueueSnapshot{}, err
	}
	return snapshot, nil
}

func (s *ValkeySongQueueStore) Clear(ctx context.Context, broadcasterID uint64) error {
	return s.mutate(ctx, broadcasterID, nil, func(d *songQueueDoc) error {
		d.CancelWaiting()
		return nil
	})
}

func needsSongWake(before, after songQueueDoc) bool {
	if len(after.Settlements) > len(before.Settlements) {
		return true
	}
	if len(after.Waiting) == 0 {
		return false
	}
	released := len(before.Up) > 0 && len(after.Up) == 0
	if released {
		return len(after.Waiting) <= len(before.Waiting) || after.Waiting[0].RequestID != before.Up[0].RequestID
	}
	return len(before.Waiting) == 0
}
