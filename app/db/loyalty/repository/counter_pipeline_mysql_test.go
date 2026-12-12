// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"testing"

	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/app/db/loyalty/ent/counterentry"
	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCounterMySQLFreshAndRepeatedBatchesCommitOnce(t *testing.T) {
	raw := loyaltyMySQL(t, "loyalty_counter_fresh_")
	p := counterMySQLReplica(t, raw, "replica.0")
	bot := data.CounterBumpedDTO{Bumps: []data.CounterBumpEntry{{Name: data.CounterEventsProcessed, Scope: data.CounterScopeBot, Delta: 5}}}
	channel := data.CounterBumpedDTO{UserID: 1, Bumps: []data.CounterBumpEntry{{Name: "deaths", Delta: 3}, replicaEntryBump(7, 2)}}
	require.NoError(t, p.repo.RestoreUser(t.Context(), channel.UserID, 1))
	before := observedLocks(raw)

	for range 2 {
		require.NoError(t, p.apply(t.Context(), bot, channel))
	}

	client := p.repo.client
	botTotal := client.Counter.Query().Where(counter.UserID(0), counter.Name(data.CounterEventsProcessed)).OnlyX(t.Context()).Value
	deaths := counterTestValue(t, client, "deaths")
	hugs := client.CounterEntry.Query().Where(counterentry.ViewerID(7)).OnlyX(t.Context()).Value
	after := observedLocks(raw)
	assert.Equal(t, [4]int64{10, 6, 4, 0}, [4]int64{botTotal, deaths, hugs, after.deadlocks - before.deadlocks})
	assert.EqualValues(t, 4, counterTestOffset(t, client, p.subject))
}

func TestCounterMySQLVerifiesTrialsAndSkipsReplaysAndRetiredOwners(t *testing.T) {
	raw := loyaltyMySQL(t, "loyalty_counter_paths_")
	raw.DB().SetMaxOpenConns(1)
	p := counterMySQLReplica(t, raw, "replica.0")
	repo := p.repo
	trial := trialBatch(data.CounterBumpEntry{Name: data.CounterTrialDecoded, Delta: 4})
	trial.Bumps = append(trial.Bumps, replicaEntryBump(7, 2))
	require.NoError(t, repo.RestoreUser(t.Context(), trial.UserID, 1))
	injectPromotion(t, repo.client, trial.UserID)
	require.NoError(t, p.apply(t.Context(), trial))

	promoted, err := repo.PromoteTrial(t.Context(), trial.UserID)
	require.NoError(t, err)
	require.True(t, promoted)
	next := trialBatch(data.CounterBumpEntry{Name: data.CounterTrialDecoded, Delta: 3})
	require.NoError(t, p.apply(t.Context(), next))
	require.NoError(t, repo.ApplyCounters(t.Context(), p.subject, sequencedCounters(1, trial)))
	ref := CounterRef{UserID: trial.UserID, Name: data.CounterMessagesProcessed}
	_, value, found, err := repo.CounterGet(t.Context(), ref, SetTarget{})
	require.NoError(t, err)
	require.Equal(t, [2]any{int64(7), true}, [2]any{value, found})

	require.NoError(t, repo.DeleteAccount(t.Context(), trial.UserID, 1))
	require.NoError(t, p.apply(t.Context(), trialBatch(data.CounterBumpEntry{Name: data.CounterTrialDecoded, Delta: 9})))
	_, _, found, err = repo.CounterGet(t.Context(), ref, SetTarget{})
	require.NoError(t, err)
	require.False(t, found)
}
