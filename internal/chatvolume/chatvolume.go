// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package chatvolume

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	pkgvalkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

const (
	keyPrefix = "chatvol:"

	ringWidth = 60

	chatVolTTL = 90 * time.Minute

	typeChatMessage  = "channel.chat.message"
	typeStreamOnline = "stream.online"

	writeTimeout = 4 * time.Second
	readTimeout  = 200 * time.Millisecond
)

var (
	ttlArg   = strconv.Itoa(int(chatVolTTL.Seconds()))
	widthArg = strconv.Itoa(ringWidth)
)

type Store struct {
	client         valkey.Client
	log            *zap.Logger
	mu             sync.Mutex
	pending, spare updates
	writer         sync.Mutex
}

func New(client valkey.Client, log *zap.Logger) *Store {
	return &Store{client: client, log: log}
}

type Event struct {
	BroadcasterID uint64
	Type          string
	At            time.Time
	Handled       bool
}

func (s *Store) Observe(ev Event) {
	s.Accumulate(ev)
	s.Flush()
}

type minuteBump struct {
	id      uint64
	epoch   int64
	count   int
	handled bool
}

type updates struct {
	latest map[uint64]int
	bumps  []minuteBump
}

func (s *Store) Accumulate(ev Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := &s.pending
	if u.latest == nil {
		u.latest = make(map[uint64]int)
	}
	switch ev.Type {
	case typeStreamOnline:
		delete(u.latest, ev.BroadcasterID)
		u.bumps = append(u.bumps, minuteBump{id: ev.BroadcasterID})
	case typeChatMessage:
		u.bumps = addLine(u.bumps, u.latest, ev)
	}
}

func (s *Store) Flush() {
	s.writer.Lock()
	defer s.writer.Unlock()
	s.mu.Lock()
	batch := s.pending
	s.pending = s.spare
	s.mu.Unlock()
	if len(batch.bumps) != 0 {
		s.write(batch.bumps)
	}
	clear(batch.latest)
	batch.bumps = batch.bumps[:0]
	s.spare = batch
}

func addLine(bumps []minuteBump, latest map[uint64]int, ev Event) []minuteBump {
	id, epoch := ev.BroadcasterID, epochMinute(ev.At)
	i, ok := latest[id]
	if !ok || bumps[i].epoch != epoch {
		latest[id] = len(bumps)
		return append(bumps, minuteBump{id: id, epoch: epoch, count: 1, handled: ev.Handled})
	}
	bumps[i].count++
	bumps[i].handled = bumps[i].handled || ev.Handled
	return bumps
}

func (b minuteBump) call() pkgvalkey.ScriptCall {
	h := "0"
	if b.handled {
		h = "1"
	}
	return pkgvalkey.RingWindowBump(chatVolKey(b.id), []string{strconv.FormatInt(b.epoch, 10), h, ttlArg, widthArg, strconv.Itoa(b.count)})
}

type volumeWriter struct {
	client      valkey.Client
	unconfirmed int
	err         error
}

func (s *Store) write(bumps []minuteBump) {
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	w := volumeWriter{client: pkgvalkey.Primary(s.client)}
	start := 0
	for i, b := range bumps {
		if b.count != 0 {
			continue
		}
		w.bump(ctx, bumps[start:i])
		w.reset(ctx, b.id)
		start = i + 1
	}
	w.bump(ctx, bumps[start:])
	if w.err != nil && s.log != nil {
		s.log.Warn("chatvolume: flush incomplete", zap.Int("unconfirmed_updates", w.unconfirmed), zap.Error(w.err))
	}
}

func (w *volumeWriter) reset(ctx context.Context, id uint64) {
	key := chatVolKey(id)
	for delay := 25 * time.Millisecond; ; delay *= 2 {
		err := pkgvalkey.Exec1(ctx, w.client, pkgvalkey.DelCmd(w.client, key)).Error()
		if err == nil {
			return
		}
		if !rejected(err) || !waitRetry(ctx, delay) {
			w.failed(1, err)
			return
		}
	}
}

func (w *volumeWriter) failed(count int, err error) {
	w.unconfirmed += count
	w.err = err
}

func (w *volumeWriter) bump(ctx context.Context, bumps []minuteBump) {
	if len(bumps) == 0 {
		return
	}
	calls := make([]pkgvalkey.ScriptCall, len(bumps))
	for i, b := range bumps {
		calls[i] = b.call()
	}
	for delay := 25 * time.Millisecond; ; delay *= 2 {
		calls = w.send(ctx, calls)
		if len(calls) == 0 {
			return
		}
		if !waitRetry(ctx, delay) {
			w.failed(len(calls), ctx.Err())
			return
		}
	}
}

func (w *volumeWriter) send(ctx context.Context, calls []pkgvalkey.ScriptCall) []pkgvalkey.ScriptCall {
	pending := calls[:0]
	for i, res := range pkgvalkey.RunScripts(ctx, w.client, calls) {
		err := res.Error()
		if err == nil {
			continue
		}
		if rejected(err) {
			pending = append(pending, calls[i])
			continue
		}
		w.failed(1, err)
	}
	return pending
}

// Lost replies can hide committed increments or resets. Only retry pre-execution refusals.
func rejected(err error) bool {
	if v, ok := valkey.IsValkeyErr(err); ok {
		return v.IsLoading() || v.IsTryAgain() || v.IsClusterDown()
	}
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

func waitRetry(ctx context.Context, delay time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(min(delay, 500*time.Millisecond)):
		return true
	}
}

type ChatVolume struct {
	Buckets      []int
	CommandTicks []int
	Now          int
	Peak         int
}

func (s *Store) Read(ctx context.Context, broadcasterID uint64, now time.Time) (ChatVolume, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	c := pkgvalkey.Primary(s.client)
	fields, err := pkgvalkey.HashAll(ctx, c, chatVolKey(broadcasterID))
	if err != nil {
		return ChatVolume{}, err
	}
	return buildChatVolume(fields, epochMinute(now)), nil
}

func buildChatVolume(fields map[string]string, nowEpoch int64) ChatVolume {
	anchor, _ := strconv.ParseInt(fields["a"], 10, 64)

	buckets := make([]int, ringWidth)
	var ticks []int
	for i := 0; i < ringWidth; i++ {
		target := nowEpoch - int64(ringWidth-1) + int64(i)
		count, handled := readSlot(fields, target, anchor)
		buckets[i] = count
		if handled {
			ticks = append(ticks, i)
		}
	}
	return ChatVolume{Buckets: buckets, CommandTicks: ticks, Now: buckets[ringWidth-1], Peak: peakOf(buckets)}
}

func readSlot(fields map[string]string, target, anchor int64) (count int, handled bool) {
	raw, ok := fields[slotName(target)]
	if !ok {
		return 0, false
	}
	delta, c, h, ok := parseSlotValue(raw)
	if !ok || delta != target-anchor {
		return 0, false
	}
	return c, h
}

func parseSlotValue(raw string) (delta int64, count int, handled bool, ok bool) {
	parts := strings.SplitN(raw, ":", 3)
	if len(parts) != 3 {
		return 0, 0, false, false
	}
	d, err1 := strconv.ParseInt(parts[0], 10, 64)
	c, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, false, false
	}
	return d, c, parts[2] == "1", true
}

func peakOf(buckets []int) int {
	peak := 0
	for _, v := range buckets {
		if v > peak {
			peak = v
		}
	}
	return peak
}

func chatVolKey(broadcasterID uint64) string {
	return keyPrefix + strconv.FormatUint(broadcasterID, 10)
}

func slotName(epoch int64) string {
	return strconv.FormatInt(((epoch%ringWidth)+ringWidth)%ringWidth, 10)
}

func epochMinute(t time.Time) int64 {
	return t.Unix() / 60
}
