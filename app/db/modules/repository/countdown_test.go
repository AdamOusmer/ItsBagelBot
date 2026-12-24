// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
package repository_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"ItsBagelBot/app/db/modules/ent/countdown"
	"ItsBagelBot/app/db/modules/ent/countdownoperation"
	"ItsBagelBot/app/db/modules/repository"

	"github.com/stretchr/testify/require"
)

func TestCountdownDurableCompletionAndDeduplication(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	ctx := context.Background()
	start, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "Test", Verb: "start", Seconds: 10, OperationID: "start-1"})
	require.NoError(t, err)
	require.True(t, start.Found)
	again, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "test", Verb: "start", Seconds: 10, OperationID: "start-1"})
	require.NoError(t, err)
	require.Equal(t, start, again)
	added, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "TEST", Verb: "add", Seconds: 15, OperationID: "add-1"})
	require.NoError(t, err)
	require.Equal(t, start.ExpiresAtMS+15000, added.ExpiresAtMS)
	again, err = repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "test", Verb: "add", Seconds: 15, OperationID: "add-1"})
	require.NoError(t, err)
	require.Equal(t, added, again)
	_, err = repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "test", Verb: "add", Seconds: 16, OperationID: "add-1"})
	require.Error(t, err)
	other, err := repo.CountdownPeek(ctx, 6, "test")
	require.NoError(t, err)
	require.False(t, other.Found)
	err = raw.Countdown.Update().SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Exec(t.Context())
	require.NoError(t, err)
	result, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "test", Verb: "add", Seconds: 1, OperationID: "late"})
	require.NoError(t, err)
	require.False(t, result.Found)
	delivery, found, err := repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.True(t, found)
	_, found, err = repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.False(t, found)
	_, err = repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "test", Verb: "start", Seconds: 10, OperationID: "start-2"})
	require.NoError(t, err)
	wrong := delivery
	wrong.Token = "stale"
	ok, err := repo.CountdownAck(ctx, wrong)
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = repo.CountdownAck(ctx, delivery)
	require.NoError(t, err)
	require.True(t, ok)
	active, err := repo.CountdownPeek(ctx, 5, "test")
	require.NoError(t, err)
	require.True(t, active.Found)
}
func TestCountdownLeaseRecovery(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	ctx := context.Background()
	_, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 7, Name: "demo", Verb: "start", Seconds: 1, OperationID: "op"})
	require.NoError(t, err)
	err = raw.Countdown.Update().SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Exec(t.Context())
	require.NoError(t, err)
	first, found, err := repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.True(t, found)
	err = raw.CountdownDelivery.Update().SetLeaseUntilMs(0).Exec(t.Context())
	require.NoError(t, err)
	next, found, err := repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.True(t, found)
	previousGeneration := first.Generation
	require.Equal(t, previousGeneration, next.Generation)
	require.NotEqual(t, first.Token, next.Token)
	ok, err := repo.CountdownAck(ctx, first)
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = repo.CountdownAck(ctx, next)
	require.NoError(t, err)
	require.True(t, ok)
}

func addCountdownDelivery(t *testing.T, raw *recipeStore, delivery repository.CountdownDelivery, leaseUntil time.Time) {
	t.Helper()
	err := raw.CountdownDelivery.Create().SetUserID(delivery.UserID).SetName("demo").SetGeneration(delivery.Generation).
		SetExpiresAtMs(delivery.ExpiresAtMS).SetLeaseUntilMs(leaseUntil.UnixMilli()).SetProgress(map[string]string{}).Exec(t.Context())
	require.NoError(t, err)
}

func TestCountdownClaimServesNewDeliveriesBeforeRetries(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	now := time.Now()
	addCountdownDelivery(t, raw, repository.CountdownDelivery{UserID: 5, Generation: "retry", ExpiresAtMS: now.Add(-time.Hour).UnixMilli()}, now.Add(-time.Minute))
	addCountdownDelivery(t, raw, repository.CountdownDelivery{UserID: 6, Generation: "new", ExpiresAtMS: now.Add(-time.Second).UnixMilli()}, time.UnixMilli(0))

	var order []string
	for range 2 {
		delivery, found, err := repo.CountdownClaim(t.Context())
		require.NoError(t, err)
		require.True(t, found)
		order = append(order, delivery.Generation)
	}
	require.Equal(t, []string{"new", "retry"}, order)
}

func TestCountdownDeliveryRetention(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	now := time.Now()
	for generation, age := range map[string]time.Duration{"old": 32 * 24 * time.Hour, "recent": 30 * 24 * time.Hour} {
		addCountdownDelivery(t, raw, repository.CountdownDelivery{UserID: 5, Generation: generation, ExpiresAtMS: now.Add(-age).UnixMilli()}, now.Add(-time.Minute))
	}

	require.NoError(t, repo.PruneCountdownOperations(t.Context()))
	require.Equal(t, "recent", raw.CountdownDelivery.Query().OnlyX(t.Context()).Generation)
}

func TestCountdownStopRemovesTheRowAndDeduplicatesAfterRestart(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	ctx := t.Context()
	start := repository.CountdownWriteRequest{UserID: 5, Name: "Timer", Verb: "start", Seconds: 60, OperationID: "start"}
	stop := repository.CountdownWriteRequest{UserID: 5, Name: "timer", Verb: "stop", OperationID: "stop"}
	_, err := repo.CountdownWrite(ctx, start)
	require.NoError(t, err)
	stopped, err := repo.CountdownWrite(ctx, stop)
	require.NoError(t, err)
	require.True(t, stopped.Found)
	peek, err := repo.CountdownPeek(ctx, 5, "timer")
	require.NoError(t, err)
	require.False(t, peek.Found)

	err = raw.Countdown.Update().SetExpiresAtMs(1).Exec(t.Context())
	require.NoError(t, err)
	_, found, err := repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.False(t, found)
	missing, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "timer", Verb: "stop", OperationID: "other-stop"})
	require.NoError(t, err)
	require.False(t, missing.Found)

	start.OperationID = "restart"
	restarted, err := repo.CountdownWrite(ctx, start)
	require.NoError(t, err)
	replayed, err := repo.CountdownWrite(ctx, stop)
	require.NoError(t, err)
	require.Equal(t, stopped, replayed)
	peek, err = repo.CountdownPeek(ctx, 5, "timer")
	require.NoError(t, err)
	require.Equal(t, restarted, peek)
}

func TestCountdownRestartBeforePromotionAndCap(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	ctx := context.Background()
	_, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 8, Name: "demo", Verb: "start", Seconds: 1, OperationID: "start"})
	require.NoError(t, err)
	err = raw.Countdown.Update().SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Exec(t.Context())
	require.NoError(t, err)
	fresh, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 8, Name: "demo", Verb: "start", Seconds: 2592000, OperationID: "restart"})
	require.NoError(t, err)
	_, found, err := repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.False(t, found)
	capped, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 8, Name: "demo", Verb: "add", Seconds: 2592000, OperationID: "add"})
	require.NoError(t, err)
	require.True(t, capped.Found && capped.Capped)
	require.GreaterOrEqual(t, capped.ExpiresAtMS, fresh.ExpiresAtMS)
}

func TestCountdownOperationRetention(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	ctx := context.Background()
	_, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "demo", Verb: "start", Seconds: 1, OperationID: "old"})
	require.NoError(t, err)
	_, err = repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "demo", Verb: "start", Seconds: 1, OperationID: "recent"})
	require.NoError(t, err)
	err = raw.CountdownOperation.Update().Where(countdownoperation.OperationID("old")).SetCreatedAtMs(time.Now().Add(-32 * 24 * time.Hour).UnixMilli()).Exec(t.Context())
	require.NoError(t, err)
	_, _, err = repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"old": 1, "recent": 1}, countdownOperationCounts(t, raw))
	err = repo.PruneCountdownOperations(ctx)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"old": 0, "recent": 1}, countdownOperationCounts(t, raw))
}

func countdownOperationCounts(t *testing.T, raw *recipeStore) map[string]int {
	counts := map[string]int{}
	for _, id := range []string{"old", "recent"} {
		n := raw.CountdownOperation.Query().Where(countdownoperation.OperationID(id)).CountX(t.Context())
		counts[id] = n
	}
	return counts
}

func TestCountdownNameLimitAllowsRestartAndFreesCompletedNames(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	ctx := context.Background()
	for i := 0; i < 128; i++ {
		_, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: fmt.Sprintf("timer%d", i), Verb: "start", Seconds: 10, OperationID: fmt.Sprintf("op%d", i)})
		require.NoError(t, err)
	}
	_, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "overflow", Verb: "start", Seconds: 10, OperationID: "overflow"})
	require.ErrorIs(t, err, repository.ErrVariableLimit)
	_, err = repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "timer0", Verb: "start", Seconds: 10, OperationID: "restart"})
	require.NoError(t, err)
	err = raw.Countdown.Update().SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Where(countdown.Name("timer0")).Exec(t.Context())
	require.NoError(t, err)
	_, found, err := repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.True(t, found)
	_, err = repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 5, Name: "overflow", Verb: "start", Seconds: 10, OperationID: "overflow"})
	require.NoError(t, err)
}

func TestCountdownProgressSurvivesLeaseAndCannotRegress(t *testing.T) {
	repo, raw := sqliteStateRepo(t)
	ctx := context.Background()
	_, err := repo.CountdownWrite(ctx, repository.CountdownWriteRequest{UserID: 9, Name: "demo", Verb: "start", Seconds: 1, OperationID: "start"})
	require.NoError(t, err)
	err = raw.Countdown.Update().SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Exec(t.Context())
	require.NoError(t, err)
	first, ok, err := repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = repo.CountdownProgress(ctx, repository.CountdownProgressRequest{Delivery: first, Key: "recipe1", Status: "conditions_passed"})
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = repo.CountdownProgress(ctx, repository.CountdownProgressRequest{Delivery: first, Key: "recipe1", Status: "completed"})
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = repo.CountdownProgress(ctx, repository.CountdownProgressRequest{Delivery: first, Key: "recipe1", Status: "conditions_passed"})
	require.NoError(t, err)
	require.True(t, ok)
	err = raw.CountdownDelivery.Update().SetLeaseUntilMs(0).Exec(t.Context())
	require.NoError(t, err)
	next, ok, err := repo.CountdownClaim(ctx)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "completed", next.Progress["recipe1"])
	ok, err = repo.CountdownProgress(ctx, repository.CountdownProgressRequest{Delivery: first, Key: "recipe2", Status: "completed"})
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = repo.CountdownProgress(ctx, repository.CountdownProgressRequest{Delivery: next, Key: "recipe2", Status: "conditions_passed"})
	require.NoError(t, err)
	require.True(t, ok)
}
