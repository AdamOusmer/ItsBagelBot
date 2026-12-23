// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package activity

import (
	"context"
	"slices"
	"sort"
	"strconv"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"ItsBagelBot/pkg/codec"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"
)

type Store struct {
	client valkey.Client

	dropped atomic.Uint64
}

func NewStore(client valkey.Client) *Store {
	return &Store{client: client}
}

func (s *Store) Dropped() uint64 {
	return s.dropped.Load()
}

const (
	feedKeyPrefix    = "activity:recent:"
	latencyKeyPrefix = "activity:latency:"
	droppedKeyPrefix = "activity:dropped:"

	feedCap    = 50
	latencyCap = 32

	// Rows name viewers. The privacy policy promises they are gone within 48 hours.
	feedWindow   = 48 * time.Hour
	feedSlots    = 2
	slotDuration = feedWindow / feedSlots

	maxTextBytes = 80
	maxMetaBytes = 14

	writeTimeout = 200 * time.Millisecond
	readTimeout  = 200 * time.Millisecond
)

type channel string

func (c channel) feedSlot(at time.Time) pkgvalkey.TrimmedLog {
	start := at.Truncate(slotDuration)
	return pkgvalkey.TrimmedLog{
		Key:        feedKeyPrefix + string(c) + ":" + strconv.FormatInt(start.Unix(), 10),
		Keep:       feedCap,
		TTLSeconds: int64(time.Until(start.Add(feedWindow)).Seconds()),
	}
}

func (c channel) latencyKey() string { return latencyKeyPrefix + string(c) }
func (c channel) droppedKey() string { return droppedKeyPrefix + string(c) }

type wireRow struct {
	Kind Kind   `json:"k"`
	Text string `json:"x"`
	Meta string `json:"m"`
	At   string `json:"a"`
	Dur  int    `json:"d"`
}

func truncateBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max]
}

func encodeRow(row Row) ([]byte, error) {
	return codec.Marshal(wireRow{
		Kind: row.Kind,
		Text: truncateBytes(row.Text, maxTextBytes),
		Meta: truncateBytes(row.Meta, maxMetaBytes),
		At:   row.At.UTC().Format(time.RFC3339Nano),
		Dur:  row.DurationMS,
	})
}

func decodeRow(raw string) (Row, bool) {
	var w wireRow
	if err := codec.Unmarshal([]byte(raw), &w); err != nil {
		return Row{}, false
	}
	switch w.Kind {
	case KindCommand, KindTimer, KindReward, KindLoyalty, KindEvent, KindQueue:
	default:
		return Row{}, false
	}
	at, err := time.Parse(time.RFC3339Nano, w.At)
	if err != nil {
		return Row{}, false
	}
	return Row{Kind: w.Kind, Text: w.Text, Meta: w.Meta, At: at, DurationMS: w.Dur}, true
}

func (s *Store) Emit(ctx context.Context, channelID string, row Row) {
	data, err := encodeRow(row)
	if err != nil {
		s.dropped.Add(1)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	c := pkgvalkey.Primary(s.client)
	entry := pkgvalkey.ScoreMember{Score: float64(row.At.UnixMicro()), Member: string(data)}
	results := channel(channelID).feedSlot(row.At).AppendBatch(ctx, c, []pkgvalkey.ScoreMember{entry}, "-inf")
	results = append(results, pkgvalkey.ExecMulti(ctx, c, healthWriteCmds(c, channel(channelID), row, s.dropped.Load())...)...)
	if firstError(results) != nil {
		s.dropped.Add(1)
	}
}

func healthWriteCmds(c valkey.Client, ch channel, row Row, dropped uint64) []valkey.Completed {
	ttl := int64(feedWindow.Seconds())
	cmds := []valkey.Completed{
		pkgvalkey.SetExSecondsCmd(c, pkgvalkey.StringWrite{Key: ch.droppedKey(), Value: strconv.FormatUint(dropped, 10)}, ttl),
	}
	if row.Kind != KindCommand || row.DurationMS <= 0 {
		return cmds
	}
	key := ch.latencyKey()
	return append(cmds,
		pkgvalkey.LpushCmd(c, key, strconv.Itoa(row.DurationMS)),
		pkgvalkey.LtrimCmd(c, key, 0, latencyCap-1),
		pkgvalkey.ExpireCmd(c, key, ttl),
	)
}

func firstError(results []valkey.ValkeyResult) error {
	for _, r := range results {
		if err := r.Error(); err != nil {
			return err
		}
	}
	return nil
}

type Feed struct {
	Rows     []Row
	MedianMS *int
	Dropped  uint64
}

func (s *Store) Read(ctx context.Context, channelID string) (Feed, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	c := pkgvalkey.Primary(s.client)
	ch := channel(channelID)
	raw, err := readSlots(ctx, c, ch)
	if err != nil {
		return Feed{}, err
	}
	resps := pkgvalkey.ExecMulti(ctx, c,
		pkgvalkey.LrangeCmd(c, ch.latencyKey(), 0, latencyCap-1),
		pkgvalkey.GetCmd(c, ch.droppedKey()),
	)
	return Feed{Rows: newestFirst(raw), MedianMS: readMedian(resps[0]), Dropped: readDropped(resps[1])}, nil
}

func readSlots(ctx context.Context, c valkey.Client, ch channel) ([]string, error) {
	now := time.Now()
	var raw []string
	for back := feedSlots - 1; back >= 0; back-- {
		rows, err := ch.feedSlot(now.Add(-time.Duration(back)*slotDuration)).Range(ctx, c, "-inf", feedCap)
		if err != nil {
			return nil, err
		}
		raw = append(raw, rows...)
	}
	return raw[max(0, len(raw)-feedCap):], nil
}

func newestFirst(raw []string) []Row {
	rows := make([]Row, 0, len(raw))
	for _, r := range slices.Backward(raw) {
		if row, ok := decodeRow(r); ok {
			rows = append(rows, row)
		}
	}
	return rows
}

func readMedian(resp valkey.ValkeyResult) *int {
	raw, err := resp.AsStrSlice()
	if err != nil {
		return nil
	}
	return median(raw)
}

func median(raw []string) *int {
	vals := make([]int, 0, len(raw))
	for _, r := range raw {
		if n, err := strconv.Atoi(r); err == nil {
			vals = append(vals, n)
		}
	}
	if len(vals) == 0 {
		return nil
	}
	sort.Ints(vals)
	mid := vals[len(vals)/2]
	return &mid
}

func readDropped(resp valkey.ValkeyResult) uint64 {
	raw, err := resp.ToString()
	if err != nil {
		return 0
	}
	n, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0
	}
	return n
}
