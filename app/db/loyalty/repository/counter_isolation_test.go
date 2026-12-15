// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"testing"

	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/require"
)

func TestApplyCountersIsolatesMixedAccountsOnRedelivery(t *testing.T) {
	repo, client := counterTestRepo(t)
	ctx := t.Context()
	require.NoError(t, client.AccountFence.Create().SetID(3).SetAccountCreatedAt(10).SetDeleted(1).Exec(ctx))
	require.NoError(t, client.Counter.Create().SetUserID(2).SetName(data.CounterTrialPromoted).SetValue(1).Exec(ctx))

	batch := sequencedCounters(1,
		mixedTrialEvent(2, 7),
		mixedTrialEvent(3, 15),
		mixedTrialEvent(1, 2),
		mixedTrialEvent(2, 4),
		data.CounterBumpedDTO{Bumps: []data.CounterBumpEntry{{Name: "wins", Scope: data.CounterScopeBot, Delta: 8}}},
	)
	for range 2 {
		require.NoError(t, repo.ApplyCounters(ctx, counterTestSubject, batch))
	}
	got := make(map[uint64]map[string]int64)
	for _, row := range client.Counter.Query().AllX(ctx) {
		if got[row.UserID] == nil {
			got[row.UserID] = make(map[string]int64)
		}
		got[row.UserID][row.Name] = row.Value
	}
	require.Equal(t, map[uint64]map[string]int64{
		0: {"wins": 8},
		1: {"wins": 2, data.CounterTrialDecoded: 2},
		2: {
			"wins":                        11,
			data.CounterTrialPromoted:     1,
			data.CounterTrialDecoded:      11,
			data.CounterMessagesProcessed: 11,
			data.CounterEventsProcessed:   11,
		},
	}, got)
	require.EqualValues(t, len(batch), counterTestOffset(t, client, counterTestSubject))
}

func mixedTrialEvent(userID uint64, delta int64) data.CounterBumpedDTO {
	return data.CounterBumpedDTO{UserID: userID, Bumps: []data.CounterBumpEntry{
		{Name: "wins", Delta: delta},
		{Name: data.CounterTrialDecoded, Delta: delta},
	}}
}

func TestPartitionCountersFenceEachOwnerAndCommitOnce(t *testing.T) {
	repo, client := counterTestRepo(t)
	ctx := t.Context()
	require.NoError(t, client.AccountFence.Create().SetID(9).SetAccountCreatedAt(10).SetDeleted(1).Exec(ctx))
	subject := data.CounterSubject(1)
	group := func(id uint64) data.CounterChannel {
		return data.CounterChannel{UserID: id, Bumps: []data.CounterBumpEntry{{Name: data.CounterEventsProcessed, Scope: data.CounterScopeChannel, Delta: 3}}}
	}
	batch := sequencedCounters(1,
		data.CounterBumpedDTO{BatchID: "mixed", Channels: []data.CounterChannel{group(17), group(9), group(1)}},
		data.CounterBumpedDTO{BatchID: "wrong partition", Channels: []data.CounterChannel{group(1), group(2)}},
		data.CounterBumpedDTO{BatchID: "duplicate owner", Channels: []data.CounterChannel{group(1), group(1)}},
		data.CounterBumpedDTO{BatchID: "ambiguous", UserID: 1, Bumps: group(1).Bumps, Channels: []data.CounterChannel{group(1), group(9)}},
		counterTestEvent(5),
	)
	for range 2 {
		require.NoError(t, repo.ApplyCounters(ctx, subject, batch))
	}
	got := map[uint64]int64{}
	for _, row := range client.Counter.Query().AllX(ctx) {
		got[row.UserID] += row.Value
	}
	require.Equal(t, map[uint64]int64{1: 8, 17: 3}, got)
	require.EqualValues(t, len(batch), counterTestOffset(t, client, subject))
}
