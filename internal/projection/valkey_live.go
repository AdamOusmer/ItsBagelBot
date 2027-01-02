// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/watchtime"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"
)

// web/dashboard/src/lib/server/live-counters.ts reads these keys; change both together.
const (
	liveCounterPrefix     = "ctr:live:"
	liveBoardPrefix       = "ctr:board:v2:"
	liveBoardMemberPrefix = "ctr:board-member:v2:"
	liveBoardSeedFlag     = "ctr:board-seeded:v2:"
	liveSeenPrefix        = "ctr:seen:"
	liveSeededAtField     = "seeded_at"
	liveSeenTTL           = 15 * time.Minute
)

type LiveOutcome int

const (
	LiveApplied LiveOutcome = iota
	LiveSkipped
	LiveNeedsSeed
)

type CounterName string

type CounterValue struct {
	Name  CounterName
	Value int64
	Board bool
}

type LiveBatch struct {
	UserID   uint64
	MsgID    string
	StoredAt time.Time
	Deltas   []CounterValue
}

type BoardEntry struct {
	UserID uint64
	Value  int64
}

func liveCounterKey(userID uint64) string { return liveCounterPrefix + strconv.FormatUint(userID, 10) }

func liveBoardKey(name CounterName) string { return liveBoardPrefix + string(name) }

func boardsFirst(values []CounterValue) ([]CounterValue, []string) {
	ordered := slices.Clone(values)
	slices.SortStableFunc(ordered, func(a, b CounterValue) int {
		switch {
		case a.Board == b.Board:
			return 0
		case a.Board:
			return -1
		default:
			return 1
		}
	})
	var boards []string
	for _, v := range ordered {
		if v.Board {
			boards = append(boards, liveBoardKey(v.Name))
		}
	}
	return ordered, boards
}

func counterArgs(head []string, values []CounterValue) []string {
	args := slices.Clone(head)
	for _, v := range values {
		args = append(args, string(v.Name), strconv.FormatInt(v.Value, 10))
	}
	return args
}

func (b LiveBatch) entry() pkg_valkey.LedgerEntry {
	entry := pkg_valkey.LedgerEntry{
		Key:       liveCounterKey(b.UserID),
		Receipt:   liveSeenPrefix + b.MsgID,
		Admission: watchtime.AdmissionKey(b.UserID),
		User:      strconv.FormatUint(b.UserID, 10),
		StoredAt:  b.StoredAt.UnixMilli(),
		Fields:    make([]pkg_valkey.LedgerField, len(b.Deltas)),
	}
	for i, d := range b.Deltas {
		entry.Fields[i] = pkg_valkey.LedgerField{Name: string(d.Name), Delta: d.Value}
		if d.Board {
			entry.Fields[i].Board = liveBoardKey(d.Name)
		}
	}
	return entry
}

// On partial failure the caller retries the same identities, including already applied batches.
func (v *Store) ApplyLiveCounters(ctx context.Context, batches []LiveBatch) ([]LiveOutcome, error) {
	defer segment(ctx, "EVALSHA")()
	entries := make([]pkg_valkey.LedgerEntry, len(batches))
	for i, b := range batches {
		entries[i] = b.entry()
	}
	outcomes := make([]LiveOutcome, len(batches))
	var failed []error
	for i, result := range pkg_valkey.ApplyDecimalLedger(ctx, v.primary, liveSeenTTL, entries) {
		if result.Err != nil {
			failed = append(failed, result.Err)
			outcomes[i] = LiveSkipped
			continue
		}
		outcomes[i] = LiveOutcome(result.Outcome)
	}
	return outcomes, errors.Join(failed...)
}

func (v *Store) SeedLiveCounters(ctx context.Context, userID uint64, values []CounterValue, seededAt time.Time) error {
	return v.SeedLiveCounterBatch(ctx, map[uint64][]CounterValue{userID: values}, seededAt)
}

func (v *Store) SeedLiveCounterBatch(ctx context.Context, seeds map[uint64][]CounterValue, seededAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	defer segment(ctx, "EVALSHA")()
	stamp := strconv.FormatInt(seededAt.UnixMilli(), 10)
	calls := make([]pkg_valkey.ScriptCall, 0, len(seeds))
	for id, values := range seeds {
		if slices.ContainsFunc(values, func(value CounterValue) bool { return value.Value < 0 }) {
			return fmt.Errorf("negative live counter for user %d", id)
		}
		ordered, boards := boardsFirst(values)
		calls = append(calls, pkg_valkey.ScriptCall{
			Key:  liveCounterKey(id),
			Also: append([]string{watchtime.AdmissionKey(id)}, boards...),
			Args: counterArgs([]string{strconv.FormatUint(id, 10), stamp}, ordered),
		})
	}
	return pkg_valkey.RunDecimalLedgerSeeds(ctx, v.primary, calls)
}

func (v *Store) GetLiveCounters(ctx context.Context, userID uint64, names []CounterName) (map[CounterName]int64, bool, error) {
	defer segment(ctx, "HMGET")()

	fields := []string{liveSeededAtField}
	for _, name := range names {
		fields = append(fields, string(name))
	}
	res, err := pkg_valkey.Exec1(ctx, v.primary, pkg_valkey.HMGetCmd(v.primary, liveCounterKey(userID), fields...)).ToArray()
	if err != nil {
		return nil, false, err
	}
	if _, err := res[0].ToString(); err != nil {
		return nil, false, nil
	}
	values := make(map[CounterName]int64, len(names))
	for i, name := range names {
		value, err := decodeLiveCounter(name, res[i+1])
		if err != nil {
			return nil, true, err
		}
		values[name] = value
	}
	return values, true, nil
}

func decodeLiveCounter(name CounterName, message valkey.ValkeyMessage) (int64, error) {
	raw, err := message.ToString()
	if valkey.IsValkeyNil(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("invalid live counter %s: %q", name, raw)
	}
	return value, nil
}

func (v *Store) BoardSeeded(ctx context.Context, name CounterName) (bool, error) {
	n, err := pkg_valkey.Exec1(ctx, v.primary, pkg_valkey.ExistsCmd(v.primary, liveBoardSeedFlag+string(name), liveBoardKey(name))).AsInt64()
	return n == 2, err
}

// The member index keeps a channel's fresher total when an older board seed arrives.
// Reversed lexicographic order preserves the previous board's descending user-ID ties.
func (v *Store) SeedBoard(ctx context.Context, name CounterName, entries []BoardEntry) error {
	defer segment(ctx, "ZADD")()

	args := make([]string, 0, len(entries)*2)
	for _, e := range entries {
		if e.Value < 0 || e.Value > data.MaxCounter {
			return fmt.Errorf("invalid board value: %d", e.Value)
		}
		args = append(args, strconv.FormatUint(e.UserID, 10), strconv.FormatInt(e.Value, 10))
	}
	return pkg_valkey.RunDecimalLedgerSeedBoard(ctx, v.primary, []string{liveBoardKey(name), liveBoardMemberPrefix + string(name), liveBoardSeedFlag + string(name)}, args).Error()
}

func (v *Store) DeleteLiveCounters(ctx context.Context, userID uint64, boards []CounterName) error {
	defer segment(ctx, "DEL")()

	keys := []string{liveCounterKey(userID)}
	for _, name := range boards {
		keys = append(keys, liveBoardKey(name), liveBoardMemberPrefix+string(name))
	}
	return pkg_valkey.RunDecimalLedgerDelete(ctx, v.primary, keys, []string{strconv.FormatUint(userID, 10)}).Error()
}

func (v *Store) BoardTop(ctx context.Context, name CounterName, limit int64) ([]string, bool, error) {
	defer segment(ctx, "ZRANGE")()

	results := pkg_valkey.ExecMulti(ctx, v.primary,
		pkg_valkey.ExistsCmd(v.primary, liveBoardSeedFlag+string(name)),
		v.primary.B().Zrange().Key(liveBoardKey(name)).Min("0").Max(strconv.FormatInt(limit-1, 10)).Rev().Build(),
	)
	seeded, err := results[0].AsInt64()
	if err != nil || seeded != 1 {
		return nil, false, err
	}
	members, err := results[1].AsStrSlice()
	return members, err == nil, err
}
