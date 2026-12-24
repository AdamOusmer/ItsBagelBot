// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue

import (
	"context"
	"crypto/rand"
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/valkey"

	valkey_go "github.com/valkey-io/valkey-go"
)

const lineTTL = 24 * time.Hour

var errShape = errors.New("playqueue: unexpected script reply")

type Store struct {
	client valkey_go.Client
}

func NewStore(client valkey_go.Client) *Store {
	return &Store{client: valkey.Primary(client)}
}

type keys struct {
	state, line, entries, playing, plays, boosts, names string
}

func keysOf(channel uint64) keys {
	prefix := "playqueue:{" + strconv.FormatUint(channel, 10) + "}:"
	return keys{prefix + "state", prefix + "line", prefix + "entries", prefix + "playing", prefix + "plays", prefix + "boosts", prefix + "names"}
}

func (k keys) all() []string {
	return []string{k.state, k.line, k.entries, k.playing, k.plays, k.boosts, k.names}
}

func (s *Store) run(ctx context.Context, channel uint64, script valkey.Script, args ...string) valkey_go.ValkeyResult {
	return script.Exec(ctx, s.client, keysOf(channel).all(), args)
}

func millis(at time.Time) string {
	if at.IsZero() {
		return "0"
	}
	return strconv.FormatInt(at.UnixMilli(), 10)
}

func fromMillis(raw string) time.Time {
	ms, _ := strconv.ParseInt(raw, 10, 64)
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

func stateOf(fields map[string]string) State {
	return State{Open: fields["open"] == "1", ClosesAt: fromMillis(fields["closes_at"]), Access: Access(fields["access"]), CalledAt: fromMillis(fields["called_at"])}
}

type Opening struct {
	Access   Access
	ClosesAt time.Time
}

func (s *Store) Open(ctx context.Context, channel uint64, o Opening) error {
	return s.run(ctx, channel, stateScript, "open", "1", "access", string(o.Access), "closes_at", millis(o.ClosesAt)).Error()
}

func (s *Store) Close(ctx context.Context, channel uint64, at time.Time) error {
	if at.IsZero() {
		return s.run(ctx, channel, stateScript, "open", "0", "closes_at", "0").Error()
	}
	return s.run(ctx, channel, stateScript, "closes_at", millis(at)).Error()
}

func (s *Store) State(ctx context.Context, channel uint64) (State, error) {
	fields, err := s.client.Do(ctx, s.client.B().Hgetall().Key(keysOf(channel).state).Build()).AsStrMap()
	return stateOf(fields), err
}

func (s *Store) Spot(ctx context.Context, channel uint64, viewer ViewerID) (Spot, error) {
	k, b := keysOf(channel), s.client.B()
	replies := s.client.DoMulti(ctx,
		b.Hgetall().Key(k.state).Build(),
		b.Zcard().Key(k.line).Build(),
		b.Zrank().Key(k.line).Member(string(viewer)).Build(),
		b.Zscore().Key(k.playing).Member(string(viewer)).Build(),
	)
	fields, stateErr := replies[0].AsStrMap()
	total, totalErr := replies[1].AsInt64()
	rank, waiting, rankErr := optionalInt(replies[2])
	_, playingErr := replies[3].AsFloat64()
	playing := playingErr == nil
	if valkey_go.IsValkeyNil(playingErr) {
		playingErr = nil
	}
	spot := Spot{State: stateOf(fields), Total: total, Playing: playing}
	if waiting {
		spot.Position = rank + 1
	}
	return spot, errors.Join(stateErr, totalErr, rankErr, playingErr)
}

func optionalInt(reply valkey_go.ValkeyResult) (value int64, found bool, err error) {
	value, err = reply.AsInt64()
	if valkey_go.IsValkeyNil(err) {
		return 0, false, nil
	}
	return value, err == nil, err
}

func (s *Store) Join(ctx context.Context, channel uint64, r JoinRequest) (JoinResult, error) {
	entry := r.Entry
	entry.Tier, entry.At = r.Seat.Tier, r.Now.UnixMilli()
	raw, err := codec.MarshalToString(storedEntry{Entry: entry, Names: entry.names()})
	if err != nil {
		return JoinResult{}, err
	}
	reply, err := s.run(ctx, channel, joinScript,
		string(entry.ID), raw, strconv.FormatBool(entry.Note != ""), strconv.FormatBool(r.Force), strconv.FormatBool(r.Seat.Fair),
		strconv.Itoa(entry.Tier), millis(r.Now),
		strconv.Itoa(r.Limits.Size), strconv.Itoa(r.Limits.Games), strconv.FormatInt(r.Limits.Rest.Milliseconds(), 10),
	).AsIntSlice()
	if err != nil {
		return JoinResult{}, err
	}
	return JoinResult{Outcome: JoinOutcome(reply[0]), Position: reply[1], Total: reply[2], RestLeft: time.Duration(reply[3]) * time.Millisecond}, nil
}

func (s *Store) Boost(ctx context.Context, channel uint64, r BoostRequest) (BoostResult, error) {
	reply, err := s.run(ctx, channel, boostScript, string(r.Viewer), millis(r.Now), string(r.Order)).AsIntSlice()
	if err != nil {
		return BoostResult{}, err
	}
	return BoostResult{Outcome: BoostOutcome(reply[0]), Position: reply[1], Total: reply[2], Boost: reply[3]}, nil
}

func randomSeed() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(math.MaxInt32))
	if err != nil {
		return "", err
	}
	return n.String(), nil
}

func (s *Store) Next(ctx context.Context, channel uint64, c Call) (Called, error) {
	seed, err := randomSeed()
	if err != nil {
		return Called{}, err
	}
	count := strconv.Itoa(min(max(c.Count, 1), MaxParty))
	return calledOf(s.run(ctx, channel, nextScript, count, string(c.Order), strconv.FormatBool(c.Rotate), seed, millis(c.Now)))
}

func (s *Store) Pick(ctx context.Context, channel uint64, now time.Time, viewers ...ViewerID) (Called, error) {
	return calledOf(s.run(ctx, channel, pickScript, append([]string{millis(now)}, texts(viewers)...)...))
}

func texts(viewers []ViewerID) []string {
	out := make([]string, len(viewers))
	for i, viewer := range viewers {
		out[i] = string(viewer)
	}
	return out
}

func calledOf(result valkey_go.ValkeyResult) (Called, error) {
	reply, err := result.ToArray()
	if err != nil {
		return Called{}, err
	}
	remaining, err := reply[0].AsInt64()
	if err != nil {
		return Called{}, err
	}
	players, err := entriesOf(reply[1:])
	return Called{Players: players, Remaining: remaining}, err
}

func entriesOf(rows []valkey_go.ValkeyMessage) ([]Entry, error) {
	entries := make([]Entry, 0, len(rows))
	for _, row := range rows {
		entry, err := entryOf(row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func entryOf(row valkey_go.ValkeyMessage) (Entry, error) {
	cells, err := row.ToArray()
	if err != nil {
		return Entry{}, err
	}
	if len(cells) != 3 {
		return Entry{}, errShape
	}
	raw, rawErr := cells[0].ToString()
	games, gamesErr := cells[1].AsInt64()
	boost, boostErr := cells[2].AsInt64()
	if err := errors.Join(rawErr, gamesErr, boostErr); err != nil {
		return Entry{}, err
	}
	var entry Entry
	err = codec.UnmarshalFromString(raw, &entry)
	entry.Games, entry.Boost = games, boost
	return entry, err
}

func (s *Store) Find(ctx context.Context, channel uint64, target string) (Entry, bool, error) {
	spot, _ := strconv.Atoi(target)
	name := strings.TrimPrefix(target, "@")
	rows, err := s.run(ctx, channel, findScript, strings.ToLower(name), string(GuestEntry(name).ID), strconv.Itoa(spot)).ToArray()
	if err != nil {
		return Entry{}, false, err
	}
	entries, err := entriesOf(rows)
	if err != nil || len(entries) == 0 {
		return Entry{}, false, err
	}
	return entries[0], true, nil
}

func (s *Store) Remove(ctx context.Context, channel uint64, now time.Time, viewers ...ViewerID) (bool, error) {
	removed, err := s.run(ctx, channel, removeScript, append([]string{millis(now)}, texts(viewers)...)...).AsInt64()
	return removed > 0, err
}

func (s *Store) Move(ctx context.Context, channel uint64, viewer ViewerID, spot int64) (int64, error) {
	return s.run(ctx, channel, moveScript, string(viewer), strconv.FormatInt(max(spot, 1), 10)).AsInt64()
}

func (s *Store) Shuffle(ctx context.Context, channel uint64) (int64, error) {
	seed, err := randomSeed()
	if err != nil {
		return 0, err
	}
	return s.run(ctx, channel, shuffleScript, seed).AsInt64()
}

func (s *Store) Clear(ctx context.Context, channel uint64) error {
	return s.run(ctx, channel, clearScript).Error()
}

func (s *Store) StartStream(ctx context.Context, channel uint64) error {
	return s.run(ctx, channel, startStreamScript).Error()
}

func (s *Store) Snapshot(ctx context.Context, channel uint64, limit int) (Snapshot, error) {
	reply, err := s.run(ctx, channel, snapshotScript, strconv.Itoa(limit-1)).ToArray()
	if err != nil {
		return Snapshot{}, err
	}
	if len(reply) != 4 {
		return Snapshot{}, errShape
	}
	return snapshotOf(reply)
}

func snapshotOf(reply []valkey_go.ValkeyMessage) (Snapshot, error) {
	fields, fieldsErr := reply[0].AsStrMap()
	total, totalErr := reply[1].AsInt64()
	playing, playingErr := rowsOf(reply[2])
	waiting, waitingErr := rowsOf(reply[3])
	return Snapshot{State: stateOf(fields), Total: total, Playing: playing, Waiting: waiting}, errors.Join(fieldsErr, totalErr, playingErr, waitingErr)
}

func rowsOf(message valkey_go.ValkeyMessage) ([]Entry, error) {
	rows, err := message.ToArray()
	if err != nil {
		return nil, err
	}
	return entriesOf(rows)
}
