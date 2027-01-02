// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/internal/watchtime"

	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

type liveFixture struct {
	t      *testing.T
	ctx    context.Context
	store  *Store
	client valkey.Client
	user   uint64
	board  CounterName
	seeded time.Time
}

func newLiveFixture(t *testing.T) liveFixture {
	t.Helper()
	address := os.Getenv("VALKEY_TEST_ADDR")
	if address == "" {
		t.Skip("VALKEY_TEST_ADDR is not set")
	}
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: []string{address},
		Password:    os.Getenv("VALKEY_TEST_PASSWORD"),
	})
	require.NoError(t, err)
	stamp := uint64(time.Now().UnixNano())
	f := liveFixture{
		t: t, ctx: context.Background(), store: NewStore(client), client: client,
		user: stamp, board: CounterName("b" + strconv.FormatUint(stamp, 10)), seeded: time.UnixMilli(time.Now().UnixMilli()),
	}
	t.Cleanup(func() {
		client.Do(f.ctx, client.B().Del().Key(liveCounterPrefix+f.member(), f.boardKey(f.board), liveBoardSeedFlag+string(f.board), liveBoardMemberPrefix+string(f.board)).Build())
		client.Close()
	})
	return f
}

func (f liveFixture) values(messages int64) []CounterValue {
	return []CounterValue{{Name: "events", Value: messages * 2}, {Name: f.board, Value: messages, Board: true}}
}

func (f liveFixture) seed(messages int64) {
	f.t.Helper()
	require.NoError(f.t, f.store.SeedLiveCounters(f.ctx, f.user, f.values(messages), f.seeded))
}

func (f liveFixture) applyOne(b LiveBatch) (LiveOutcome, error) {
	outcomes, err := f.store.ApplyLiveCounters(f.ctx, []LiveBatch{b})
	return outcomes[0], err
}

func (f liveFixture) apply(msgID string, storedAt time.Time, messages int64) LiveOutcome {
	f.t.Helper()
	out, err := f.applyOne(LiveBatch{
		UserID: f.user, MsgID: f.member() + msgID, StoredAt: storedAt, Deltas: f.values(messages),
	})
	require.NoError(f.t, err)
	return out
}

func (f liveFixture) member() string { return strconv.FormatUint(f.user, 10) }

func (f liveFixture) boardKey(name CounterName) string { return liveBoardPrefix + string(name) }

func (f liveFixture) totals() (map[CounterName]int64, bool) {
	f.t.Helper()
	got, seeded, err := f.store.GetLiveCounters(f.ctx, f.user, []CounterName{"events", f.board})
	require.NoError(f.t, err)
	return got, seeded
}

func (f liveFixture) boardScore(user string) (int64, bool) {
	f.t.Helper()
	member, err := f.client.Do(f.ctx, f.client.B().Hget().Key(liveBoardMemberPrefix+string(f.board)).Field(user).Build()).ToString()
	if valkey.IsValkeyNil(err) {
		return 0, false
	}
	require.NoError(f.t, err)
	score, err := f.client.Do(f.ctx, f.client.B().Zscore().Key(f.boardKey(f.board)).Member(member).Build()).AsInt64()
	require.NoError(f.t, err)
	require.Zero(f.t, score)
	value, err := strconv.ParseInt(strings.SplitN(member, ":", 2)[0], 10, 64)
	require.NoError(f.t, err)
	return value, true
}

func TestLiveCountersNeedSeedBeforeApplying(t *testing.T) {
	f := newLiveFixture(t)
	require.Equal(t, LiveNeedsSeed, f.apply("m1", time.Now(), 5))
	_, seeded := f.totals()
	require.False(t, seeded)
	_, onBoard := f.boardScore(f.member())
	require.False(t, onBoard)
}

func TestLiveCountersApplyOnlyBatchesStoredAfterTheSeed(t *testing.T) {
	cases := []struct {
		name     string
		offset   time.Duration
		want     LiveOutcome
		wantMsgs int64
	}{
		{"stored after the seed", time.Second, LiveApplied, 107},
		{"stored at the seed instant", 0, LiveApplied, 107},
		{"stored before the seed", -time.Millisecond, LiveSkipped, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newLiveFixture(t)
			f.seed(100)
			require.Equal(t, tc.want, f.apply("m1", f.seeded.Add(tc.offset), 7))
			got, _ := f.totals()
			require.Equal(t, map[CounterName]int64{"events": tc.wantMsgs * 2, f.board: tc.wantMsgs}, got)
		})
	}
}

func TestLiveCountersCountARedeliveredBatchOnce(t *testing.T) {
	f := newLiveFixture(t)
	f.seed(10)
	later := f.seeded.Add(time.Second)
	require.Equal(t, LiveApplied, f.apply("m1", later, 3))
	require.Equal(t, LiveSkipped, f.apply("m1", later, 3))
	require.Equal(t, LiveApplied, f.apply("m2", later, 4))
	got, _ := f.totals()
	require.Equal(t, int64(17), got[f.board])
}

func TestLiveCountersKeepTheFirstSeed(t *testing.T) {
	f := newLiveFixture(t)
	f.seed(10)
	f.seed(999)
	got, seeded := f.totals()
	require.True(t, seeded)
	require.Equal(t, int64(10), got[f.board])
}

func TestLiveCountersTrackTheBoardAtTheHashTotal(t *testing.T) {
	f := newLiveFixture(t)
	f.seed(40)
	score, _ := f.boardScore(f.member())
	require.Equal(t, int64(40), score)
	f.apply("m1", f.seeded.Add(time.Second), 2)
	score, _ = f.boardScore(f.member())
	require.Equal(t, int64(42), score)
	_, err := f.client.Do(f.ctx, f.client.B().Zscore().Key(f.boardKey("events")).Member(f.member()).Build()).AsFloat64()
	require.True(t, valkey.IsValkeyNil(err), "a counter without a board never gets a board entry")
}

func TestSeedBoardKeepsFresherTotals(t *testing.T) {
	f := newLiveFixture(t)
	f.seed(500)
	seeded, err := f.store.BoardSeeded(f.ctx, f.board)
	require.NoError(t, err)
	require.False(t, seeded)

	require.NoError(t, f.store.SeedBoard(f.ctx, f.board, []BoardEntry{{UserID: f.user, Value: 3}, {UserID: 1, Value: 9}}))
	t.Cleanup(func() { f.client.Do(f.ctx, f.client.B().Zrem().Key(f.boardKey(f.board)).Member("1").Build()) })

	mine, _ := f.boardScore(f.member())
	other, _ := f.boardScore("1")
	require.Equal(t, []int64{500, 9}, []int64{mine, other})
	seeded, err = f.store.BoardSeeded(f.ctx, f.board)
	require.NoError(t, err)
	require.True(t, seeded)
}

func TestDeleteLiveCountersClearsHashAndBoard(t *testing.T) {
	f := newLiveFixture(t)
	f.seed(5)
	require.NoError(t, f.store.DeleteLiveCounters(f.ctx, f.user, []CounterName{f.board}))
	_, seeded := f.totals()
	_, onBoard := f.boardScore(f.member())
	require.Equal(t, []bool{false, false}, []bool{seeded, onBoard})
}

func TestLiveCountersPreserveFullInt64AndExactRanking(t *testing.T) {
	f := newLiveFixture(t)
	max := int64(math.MaxInt64)
	require.NoError(t, f.store.SeedLiveCounters(f.ctx, f.user, []CounterValue{{Name: f.board, Value: max - 1, Board: true}}, f.seeded))
	require.NoError(t, f.store.SeedBoard(f.ctx, f.board, []BoardEntry{{UserID: 1, Value: max - 2}, {UserID: 2, Value: max}}))
	members, err := f.client.Do(f.ctx, f.client.B().Zrange().Key(liveBoardKey(f.board)).Min("0").Max("-1").Rev().Build()).AsStrSlice()
	require.NoError(t, err)
	require.Equal(t, []string{"9223372036854775807:2", "9223372036854775806:" + f.member(), "9223372036854775805:1"}, members)
	batch := LiveBatch{UserID: f.user, MsgID: f.member() + "max", StoredAt: f.seeded.Add(time.Second), Deltas: []CounterValue{{Name: f.board, Value: 1, Board: true}}}
	outcome, err := f.applyOne(batch)
	require.NoError(t, err)
	require.Equal(t, LiveApplied, outcome)
	score, _ := f.boardScore(f.member())
	require.Equal(t, max, score)
	totals, _ := f.totals()
	require.Equal(t, max, totals[f.board])
	batch.MsgID += "overflow"
	_, err = f.applyOne(batch)
	require.Error(t, err)
	batch.Deltas[0].Value = -1
	outcome, err = f.applyOne(batch)
	require.NoError(t, err, "rejected overflow must not consume the batch receipt")
	require.Equal(t, LiveApplied, outcome)
	score, _ = f.boardScore(f.member())
	require.Equal(t, max-1, score)
}

func TestLiveCounterRejectsUnderflowWithoutPartialUpdate(t *testing.T) {
	f := newLiveFixture(t)
	f.seed(1)
	_, err := f.applyOne(LiveBatch{UserID: f.user, MsgID: f.member() + "underflow", StoredAt: f.seeded.Add(time.Second), Deltas: []CounterValue{{Name: "events", Value: 2}, {Name: f.board, Value: -2, Board: true}}})
	require.Error(t, err)
	totals, _ := f.totals()
	require.Equal(t, int64(2), totals["events"])
	require.Equal(t, int64(1), totals[f.board])
}

func TestLiveCountersApplyFullInt64Delta(t *testing.T) {
	f := newLiveFixture(t)
	require.NoError(t, f.store.SeedLiveCounters(f.ctx, f.user, []CounterValue{{Name: f.board, Value: 0, Board: true}}, f.seeded))
	for i, delta := range []int64{math.MaxInt64, -math.MaxInt64} {
		outcome, err := f.applyOne(LiveBatch{UserID: f.user, MsgID: f.member() + "full-delta-" + strconv.Itoa(i), StoredAt: f.seeded.Add(time.Second), Deltas: []CounterValue{{Name: f.board, Value: delta, Board: true}}})
		require.NoError(t, err)
		require.Equal(t, LiveApplied, outcome)
		value, _ := f.boardScore(f.member())
		if i == 0 {
			require.Equal(t, int64(math.MaxInt64), value)
		} else {
			require.Zero(t, value)
		}
	}
}

func TestSeedBoardRepairsEvictedBoardFromFresherIndex(t *testing.T) {
	f := newLiveFixture(t)
	f.seed(500)
	require.NoError(t, f.store.SeedBoard(f.ctx, f.board, []BoardEntry{{UserID: f.user, Value: 3}}))
	require.NoError(t, f.client.Do(f.ctx, f.client.B().Del().Key(liveBoardKey(f.board)).Build()).Error())
	seeded, err := f.store.BoardSeeded(f.ctx, f.board)
	require.NoError(t, err)
	require.False(t, seeded, "an evicted board needs seeding even when the seed flag survives")
	require.NoError(t, f.store.SeedBoard(f.ctx, f.board, []BoardEntry{{UserID: f.user, Value: 3}}))
	value, present := f.boardScore(f.member())
	require.True(t, present)
	require.Equal(t, int64(500), value, "repair must preserve the fresher indexed value")
}

func TestDeleteLiveCountersValidatesAllBoardsBeforeDeleting(t *testing.T) {
	f := newLiveFixture(t)
	f.seed(5)
	second := CounterName(string(f.board) + "broken")
	index := liveBoardMemberPrefix + string(second)
	require.NoError(t, f.client.Do(f.ctx, f.client.B().Set().Key(index).Value("wrong-type").Build()).Error())
	t.Cleanup(func() { f.client.Do(f.ctx, f.client.B().Del().Key(index).Build()) })
	require.Error(t, f.store.DeleteLiveCounters(f.ctx, f.user, []CounterName{f.board, second}))
	_, seeded := f.totals()
	value, present := f.boardScore(f.member())
	require.True(t, seeded)
	require.True(t, present)
	require.Equal(t, int64(5), value, "failure on a later board must not remove an earlier one")
	require.NoError(t, f.client.Do(f.ctx, f.client.B().Del().Key(index).Build()).Error())
	require.NoError(t, f.store.DeleteLiveCounters(f.ctx, f.user, []CounterName{f.board, second}))
	_, seeded = f.totals()
	_, present = f.boardScore(f.member())
	require.False(t, seeded)
	require.False(t, present)
}

func TestLiveCounterWrongBoardTypeDoesNotConsumeReceiptOrPartiallyApply(t *testing.T) {
	for _, kind := range []string{"board", "member index"} {
		t.Run(kind, func(t *testing.T) {
			f := newLiveFixture(t)
			f.seed(5)
			badBoard := CounterName(string(f.board) + "wrong")
			badKey := liveBoardKey(badBoard)
			if kind == "member index" {
				badKey = liveBoardMemberPrefix + string(badBoard)
			}
			require.NoError(t, f.client.Do(f.ctx, f.client.B().Set().Key(badKey).Value("wrong-type").Build()).Error())
			t.Cleanup(func() {
				f.client.Do(f.ctx, f.client.B().Del().Key(badKey, liveBoardKey(badBoard), liveBoardMemberPrefix+string(badBoard)).Build())
			})
			batch := LiveBatch{UserID: f.user, MsgID: f.member() + "wrong-type", StoredAt: f.seeded.Add(time.Second), Deltas: []CounterValue{{Name: f.board, Value: 1, Board: true}, {Name: badBoard, Value: 1, Board: true}}}
			_, err := f.applyOne(batch)
			require.Error(t, err)
			totals, _ := f.totals()
			require.Equal(t, int64(5), totals[f.board])
			value, _ := f.boardScore(f.member())
			require.Equal(t, int64(5), value)
			receipt, err := f.client.Do(f.ctx, f.client.B().Exists().Key(liveSeenPrefix+batch.MsgID).Build()).AsInt64()
			require.NoError(t, err)
			require.Zero(t, receipt)
			require.NoError(t, f.client.Do(f.ctx, f.client.B().Del().Key(badKey).Build()).Error())
			outcome, err := f.applyOne(batch)
			require.NoError(t, err)
			require.Equal(t, LiveApplied, outcome)
			totals, _ = f.totals()
			require.Equal(t, int64(6), totals[f.board])
		})
	}
}

func TestLiveSeedWrongBoardTypeLeavesHashUnseeded(t *testing.T) {
	f := newLiveFixture(t)
	index := liveBoardMemberPrefix + string(f.board)
	require.NoError(t, f.client.Do(f.ctx, f.client.B().Set().Key(index).Value("wrong-type").Build()).Error())
	require.Error(t, f.store.SeedLiveCounters(f.ctx, f.user, f.values(5), f.seeded))
	exists, err := f.client.Do(f.ctx, f.client.B().Exists().Key(liveCounterKey(f.user)).Build()).AsInt64()
	require.NoError(t, err)
	require.Zero(t, exists)
	require.NoError(t, f.client.Do(f.ctx, f.client.B().Del().Key(index).Build()).Error())
	f.seed(5)
}

func TestGetModulesPrimaryReadsFencingWithoutChangingTheHash(t *testing.T) {
	f := newLiveFixture(t)
	key := settingsKeyPrefix + f.member()
	t.Cleanup(func() { f.client.Do(f.ctx, f.client.B().Del().Key(key).Build()) })
	fields := f.client.B().Hset().Key(key).FieldValue()
	for field, value := range map[string]string{
		modulesMarkerField:                 "1",
		"module:custom:enabled":            "1",
		"module:custom:revision":           "7",
		"module:custom:account_created_at": "123",
		"module:custom:config":             `{"text":"hello"}`,
		"command:large":                    strings.Repeat("x", 100000),
		"fetch:large":                      strings.Repeat("y", 100000),
		"locale":                           "fr",
	} {
		fields = fields.FieldValue(field, value)
	}
	require.NoError(t, f.client.Do(f.ctx, fields.Build()).Error())
	before, err := f.client.Do(f.ctx, f.client.B().Hgetall().Key(key).Build()).AsStrMap()
	require.NoError(t, err)

	mods, projected, err := f.store.GetModulesPrimary(f.ctx, f.user)

	require.NoError(t, err)
	require.True(t, projected)
	require.Equal(t, 7, mods["custom"].Revision)
	require.EqualValues(t, 123, mods["custom"].AccountCreatedAt)
	require.JSONEq(t, `{"text":"hello"}`, string(mods["custom"].Configs))
	after, err := f.client.Do(f.ctx, f.client.B().Hgetall().Key(key).Build()).AsStrMap()
	require.NoError(t, err)
	require.Equal(t, before, after, "read-only snapshot must preserve the settings hash")
}

func TestLiveCountersReplayAfterPartialPipelineFailure(t *testing.T) {
	a, b, c := newLiveFixture(t), newLiveFixture(t), newLiveFixture(t)
	a.seed(10)
	b.seed(5)
	when := c.seeded.Add(time.Second)
	batches := []LiveBatch{
		{UserID: a.user, MsgID: a.member() + "-partition", StoredAt: when, Deltas: a.values(3)},
		{UserID: b.user, MsgID: b.member() + "-partition", StoredAt: when, Deltas: b.values(-6)},
		{UserID: c.user, MsgID: c.member() + "-partition", StoredAt: when, Deltas: c.values(1)},
	}
	outcomes, err := a.store.ApplyLiveCounters(a.ctx, batches)
	require.Error(t, err)
	require.Equal(t, []LiveOutcome{LiveApplied, LiveSkipped, LiveNeedsSeed}, outcomes)
	b.apply("repair", when, 1)
	c.seed(4)
	outcomes, err = a.store.ApplyLiveCounters(a.ctx, batches)
	require.NoError(t, err)
	require.Equal(t, []LiveOutcome{LiveSkipped, LiveApplied, LiveApplied}, outcomes)
	for _, tc := range []struct {
		f    liveFixture
		want int64
	}{{a, 13}, {b, 0}, {c, 5}} {
		got, _ := tc.f.totals()
		require.Equal(t, tc.want, got[tc.f.board])
	}
}

func TestLiveCounterRetryAndLateSeedRespectAccountDeletion(t *testing.T) {
	a, b := newLiveFixture(t), newLiveFixture(t)
	t.Cleanup(func() { a.client.Do(a.ctx, a.client.B().Del().Key(watchtime.AdmissionKey(a.user)).Build()) })
	a.seed(3)
	b.seed(1)
	when := b.seeded.Add(time.Second)
	batches := []LiveBatch{
		{UserID: a.user, MsgID: a.member(), StoredAt: when, Deltas: a.values(1)},
		{UserID: b.user, MsgID: b.member(), StoredAt: when, Deltas: b.values(-2)},
	}
	out, err := a.store.ApplyLiveCounters(a.ctx, batches)
	require.Error(t, err)
	require.Equal(t, []LiveOutcome{LiveApplied, LiveSkipped}, out)

	deleted, err := a.store.DeleteAccount(a.ctx, a.user, 101)
	require.NoError(t, err)
	require.True(t, deleted)
	require.NoError(t, a.store.DeleteLiveCounters(a.ctx, a.user, []CounterName{a.board}))
	b.apply("repair", when, 1)
	out, err = a.store.ApplyLiveCounters(a.ctx, batches)
	require.NoError(t, err)
	require.Equal(t, []LiveOutcome{LiveSkipped, LiveApplied}, out)
	require.Equal(t, LiveSkipped, a.apply("unseen", when, 1))

	require.NoError(t, a.store.SeedLiveCounterBatch(a.ctx, map[uint64][]CounterValue{a.user: a.values(4), b.user: b.values(42)}, when))
	_, seeded := a.totals()
	_, onBoard := a.boardScore(a.member())
	require.False(t, seeded)
	require.False(t, onBoard)
	got, _ := b.totals()
	require.Zero(t, got[b.board])
}

func TestLiveCountersIsolateOneFailureInALargeBatch(t *testing.T) {
	const users, broken = 20, 13
	when := time.Now().Add(time.Minute)
	fixtures := make([]liveFixture, users)
	batches := make([]LiveBatch, users)
	want := make([]int64, users)
	for i := range fixtures {
		f := newLiveFixture(t)
		f.seed(10)
		delta := int64(i + 1)
		want[i] = 10 + delta
		if i == broken {
			delta, want[i] = -11, 10
		}
		fixtures[i] = f
		batches[i] = LiveBatch{UserID: f.user, MsgID: f.member() + "-large", StoredAt: when, Deltas: f.values(delta)}
	}
	outcomes, err := fixtures[0].store.ApplyLiveCounters(fixtures[0].ctx, batches)
	require.Error(t, err)
	require.Len(t, outcomes, users)
	for i, f := range fixtures {
		totals, _ := f.totals()
		score, _ := f.boardScore(f.member())
		require.Equal(t, []int64{want[i], want[i]}, []int64{totals[f.board], score}, "user %d", i)
	}
}
