// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/require"
)

const streamChannel, streamAccount = uint64(77), int64(1_700_000_000)

type streamFixture struct {
	repo   *loyaltyrepo.Loyalty
	client *loyaltyStore
	base   time.Time
}

type streamRow struct {
	started, ended        time.Duration
	messages, answered    int64
	redemptions, redeemed int64
}

func newStreamFixture(t *testing.T) streamFixture {
	t.Helper()
	repo, store := sqliteRetentionRepo(t)
	return streamFixture{repo: repo, client: store, base: time.Now().Add(-6 * time.Hour).Truncate(time.Millisecond)}
}

func (f streamFixture) record(t *testing.T, live bool, at time.Duration) bool {
	t.Helper()
	recorded, err := f.repo.RecordStream(t.Context(), f.change(live, at))
	require.NoError(t, err)
	return recorded
}

func (f streamFixture) change(live bool, at time.Duration) loyaltyrepo.StreamChange {
	return loyaltyrepo.StreamChange{UserID: streamChannel, AccountCreatedAt: streamAccount, Live: live, At: f.base.Add(at)}
}

func (f streamFixture) setTotals(t *testing.T, totals map[string]int64) {
	t.Helper()
	for name, value := range totals {
		err := f.client.Counter.Create().SetUserID(streamChannel).SetName(name).SetScope(data.CounterScopeChannel).SetValue(value).
			OnConflict().UpdateNewValues().Exec(t.Context())
		require.NoError(t, err)
	}
}

func (f streamFixture) history(t *testing.T) []streamRow {
	t.Helper()
	rows, err := f.repo.StreamHistory(t.Context(), streamChannel)
	require.NoError(t, err)
	out := make([]streamRow, len(rows))
	for i, row := range rows {
		out[i] = f.relative(row)
	}
	return out
}

func (f streamFixture) relative(row *ent.StreamSession) streamRow {
	since := func(ms int64) time.Duration {
		if ms == 0 {
			return 0
		}
		return time.UnixMilli(ms).Sub(f.base)
	}
	return streamRow{started: since(row.StartedAtMs), ended: since(row.EndedAtMs), messages: row.Messages, answered: row.Answered, redemptions: row.Redemptions, redeemed: row.Points}
}

func TestStreamHistoryKeepsWhatHappenedDuringTheStream(t *testing.T) {
	f := newStreamFixture(t)
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 1000, data.CounterCommandsAnswered: 50, data.CounterRewardsRedeemed: 7, data.CounterPointsRedeemed: 3500})
	require.True(t, f.record(t, true, time.Hour))
	require.Equal(t, []streamRow{{started: time.Hour}}, f.history(t))

	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 1300, data.CounterCommandsAnswered: 62, data.CounterRewardsRedeemed: 11, data.CounterPointsRedeemed: 5500})
	require.True(t, f.record(t, false, 3*time.Hour))
	require.Equal(t, []streamRow{{started: time.Hour, ended: 3 * time.Hour, messages: 300, answered: 12, redemptions: 4, redeemed: 2000}}, f.history(t))
}

func TestStreamHistoryIgnoresReplaysAndStrayEnds(t *testing.T) {
	f := newStreamFixture(t)
	require.False(t, f.record(t, false, 0), "an end without a start")
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 10})
	f.record(t, true, time.Hour)
	require.False(t, f.record(t, false, 30*time.Minute), "an end older than the start")
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 25})
	f.record(t, true, time.Hour)
	f.record(t, false, 2*time.Hour)
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 90})
	require.False(t, f.record(t, false, 5*time.Hour), "a second end")
	require.Equal(t, []streamRow{{started: time.Hour, ended: 2 * time.Hour, messages: 15}}, f.history(t))
}

func TestStreamHistoryGivesALateEndToTheStreamBeforeTheRestart(t *testing.T) {
	const lateEnd = 2*time.Hour + 30*time.Second
	f := newStreamFixture(t)
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 10})
	f.record(t, true, time.Hour)
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 110})
	f.record(t, true, 2*time.Hour)
	require.True(t, f.record(t, false, lateEnd))
	require.False(t, f.record(t, false, lateEnd), "a replay of the late end")
	require.Equal(t, []streamRow{{started: 2 * time.Hour}, {started: time.Hour, ended: lateEnd, messages: 100}}, f.history(t))

	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 400})
	require.True(t, f.record(t, false, 5*time.Hour))
	require.Equal(t, []streamRow{{started: 2 * time.Hour, ended: 5 * time.Hour, messages: 290}, {started: time.Hour, ended: lateEnd, messages: 100}}, f.history(t))
}

func TestStreamHistoryEndsTheNewestStream(t *testing.T) {
	type change struct {
		live bool
		at   time.Duration
	}
	const shortEnd = 3*time.Hour + 2*time.Minute
	for name, tc := range map[string]struct {
		changes []change
		want    []streamRow
	}{
		"short stream after a finished one": {
			changes: []change{{true, time.Hour}, {false, 2 * time.Hour}, {true, 3 * time.Hour}, {false, shortEnd}},
			want:    []streamRow{{started: 3 * time.Hour, ended: shortEnd}, {started: time.Hour, ended: 2 * time.Hour}},
		},
		"short stream after a restart": {
			changes: []change{{true, time.Hour}, {true, 3 * time.Hour}, {false, 3*time.Hour + time.Minute}, {false, shortEnd}},
			want:    []streamRow{{started: 3 * time.Hour, ended: shortEnd}, {started: time.Hour, ended: 3*time.Hour + time.Minute}},
		},
		"restart after a full-length stream": {
			changes: []change{{true, -45 * time.Hour}, {true, 3*time.Hour + 10*time.Second}, {false, shortEnd}, {false, 5 * time.Hour}},
			want:    []streamRow{{started: 3*time.Hour + 10*time.Second, ended: 5 * time.Hour}, {started: -45 * time.Hour, ended: shortEnd}},
		},
		"short stream weeks after one without an end": {
			changes: []change{{true, -21 * 24 * time.Hour}, {true, 3 * time.Hour}, {false, shortEnd}},
			want:    []streamRow{{started: 3 * time.Hour, ended: shortEnd}},
		},
		"long stream after one without an end": {
			changes: []change{{true, time.Hour}, {true, 3 * time.Hour}, {false, 5 * time.Hour}},
			want:    []streamRow{{started: 3 * time.Hour, ended: 5 * time.Hour}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newStreamFixture(t)
			for _, c := range tc.changes {
				require.True(t, f.record(t, c.live, c.at))
			}
			require.Equal(t, tc.want, f.history(t))
		})
	}
}

func TestStreamHistoryDropsStreamsThatNeverGotTheirEnd(t *testing.T) {
	f := newStreamFixture(t)
	f.record(t, true, time.Hour)
	f.record(t, false, 2*time.Hour)
	f.record(t, true, 3*time.Hour)
	f.record(t, true, 5*time.Hour)
	require.Equal(t, []streamRow{{started: 5 * time.Hour}, {started: time.Hour, ended: 2 * time.Hour}}, f.history(t))
}

func TestStreamHistoryNeverGoesNegativeAfterACounterReset(t *testing.T) {
	f := newStreamFixture(t)
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 500})
	f.record(t, true, time.Hour)
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 3})
	f.record(t, false, 2*time.Hour)
	require.Equal(t, []streamRow{{started: time.Hour, ended: 2 * time.Hour}}, f.history(t))
}

func TestStreamHistoryLeavesWithTheAccount(t *testing.T) {
	f := newStreamFixture(t)
	f.record(t, true, time.Hour)
	f.record(t, false, 2*time.Hour)
	require.NoError(t, f.repo.DeleteAccount(t.Context(), streamChannel, streamAccount))
	require.Empty(t, f.history(t))
	require.False(t, f.record(t, true, 3*time.Hour), "a deleted account must not record again")

	next := f.change(true, 4*time.Hour)
	next.AccountCreatedAt++
	recorded, err := f.repo.RecordStream(t.Context(), next)
	require.NoError(t, err)
	require.True(t, recorded)
	require.Equal(t, []streamRow{{started: 4 * time.Hour}}, f.history(t))
}

func TestStreamHistoryKeepsOldStreams(t *testing.T) {
	const lastYear = -400 * 24 * time.Hour
	f := newStreamFixture(t)
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 5})
	f.record(t, true, lastYear)
	f.setTotals(t, map[string]int64{data.CounterMessagesProcessed: 9})
	f.record(t, false, lastYear+time.Hour)
	f.record(t, true, time.Hour)
	require.Equal(t, []streamRow{{started: time.Hour}, {started: lastYear, ended: lastYear + time.Hour, messages: 4}}, f.history(t))
}

func TestRecordStreamRefusesIncompleteChanges(t *testing.T) {
	f := newStreamFixture(t)
	for name, spoil := range map[string]func(*loyaltyrepo.StreamChange){
		"channel": func(c *loyaltyrepo.StreamChange) { c.UserID = 0 },
		"account": func(c *loyaltyrepo.StreamChange) { c.AccountCreatedAt = 0 },
		"time":    func(c *loyaltyrepo.StreamChange) { c.At = time.UnixMilli(0) },
	} {
		t.Run(name, func(t *testing.T) {
			change := f.change(true, time.Hour)
			spoil(&change)
			_, err := f.repo.RecordStream(t.Context(), change)
			require.ErrorIs(t, err, loyaltyrepo.ErrInvalidInput)
		})
	}
}
