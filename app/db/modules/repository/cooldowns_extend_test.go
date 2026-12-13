// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/db/modules/ent/cooldownclaim"
	"ItsBagelBot/app/db/modules/repository"
	"ItsBagelBot/internal/domain/automation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func extendReq(key string, addSeconds int64) repository.CooldownExtendRequest {
	return repository.CooldownExtendRequest{UserID: cooldownChannel, Key: key, AddSeconds: addSeconds}
}

func TestCooldownExtendOnARunningWindow(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, _ *recipeStore) {
		ctx := context.Background()
		_, won := claimCooldowns(t, repo, repository.CooldownWindow{Key: "named:k", TTL: time.Hour})
		require.True(t, won)

		expiry, found, capped, err := repo.CooldownExtend(ctx, extendReq("named:k", 30))
		require.NoError(t, err)
		assert.Equal(t, [2]bool{true, false}, [2]bool{found, capped})
		assert.InDelta(t, time.Now().Add(time.Hour+30*time.Second).UnixMilli(), expiry, 60_000)
	})
}

func TestCooldownExtendLeavesAnAbsentOrExpiredRowUntouched(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		ctx := context.Background()
		_, found, capped, err := repo.CooldownExtend(ctx, extendReq("named:missing", 30))
		require.NoError(t, err)
		assert.False(t, found)
		assert.False(t, capped)

		_, won := claimCooldowns(t, repo, repository.CooldownWindow{Key: "named:expired", TTL: time.Hour})
		require.True(t, won)
		expireCooldown(t, raw, "named:expired")

		_, found, _, err = repo.CooldownExtend(ctx, extendReq("named:expired", 30))
		require.NoError(t, err)
		assert.False(t, found, "an expired row is not running")
	})
}

func TestCooldownExtendClampsAtTheSystemCeiling(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, _ *recipeStore) {
		ctx := context.Background()
		_, won := claimCooldowns(t, repo, repository.CooldownWindow{Key: "named:cap", TTL: time.Hour})
		require.True(t, won)

		expiry, found, capped, err := repo.CooldownExtend(ctx, extendReq("named:cap", int64(automation.MaxCooldownSeconds)))
		require.NoError(t, err)
		assert.Equal(t, [2]bool{true, true}, [2]bool{found, capped})
		assert.InDelta(t, time.Now().Add(time.Duration(automation.MaxCooldownSeconds)*time.Second).UnixMilli(), expiry, 60_000)

		again, found, capped, err := repo.CooldownExtend(ctx, extendReq("named:cap", 30))
		require.NoError(t, err)
		assert.Equal(t, [2]bool{true, true}, [2]bool{found, capped})
		assert.GreaterOrEqual(t, again, expiry, "a capped extend never shrinks the window")
	})
}

func TestCooldownExtendOnAFarFutureWindowStillAddsExactly(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		ctx := context.Background()
		_, won := claimCooldowns(t, repo, repository.CooldownWindow{Key: "named:far", TTL: time.Hour})
		require.True(t, won)
		far := time.Now().Add(72 * time.Hour).UnixMilli()
		err := raw.CooldownClaim.Update().Where(cooldownclaim.CooldownKey("named:far")).SetExpiresAtMs(far).Exec(ctx)
		require.NoError(t, err)

		expiry, found, capped, err := repo.CooldownExtend(ctx, extendReq("named:far", 1))
		require.NoError(t, err)
		assert.Equal(t, [2]bool{true, false}, [2]bool{found, capped})
		assert.Equal(t, far+1000, expiry)
	})
}

func TestCooldownExtendOnARowTheWriteDoesNotChangeIsStillFound(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		ctx := context.Background()
		_, won := claimCooldowns(t, repo, repository.CooldownWindow{Key: "named:noop", TTL: time.Hour})
		require.True(t, won)
		beyondAnyCap := time.Now().Add(2 * time.Duration(automation.MaxCooldownSeconds) * time.Second).UnixMilli()
		err := raw.CooldownClaim.Update().Where(cooldownclaim.CooldownKey("named:noop")).SetExpiresAtMs(beyondAnyCap).Exec(ctx)
		require.NoError(t, err)

		expiry, found, _, err := repo.CooldownExtend(ctx, extendReq("named:noop", 30))
		require.NoError(t, err)
		assert.True(t, found, "the window is running even though the write changed nothing")
		assert.Equal(t, beyondAnyCap, expiry, "GREATEST kept the larger, already-stored value")
	})
}

func TestCooldownExtendRefusesBadInput(t *testing.T) {
	repo, _ := sqliteStateRepo(t)
	ctx := context.Background()
	_, _, _, err := repo.CooldownExtend(ctx, repository.CooldownExtendRequest{Key: "k", AddSeconds: 1})
	assert.ErrorIs(t, err, repository.ErrInvalidInput, "no channel")
	_, _, _, err = repo.CooldownExtend(ctx, extendReq("", 1))
	assert.ErrorIs(t, err, repository.ErrInvalidInput, "no key")
	_, _, _, err = repo.CooldownExtend(ctx, extendReq("k", 0))
	assert.ErrorIs(t, err, repository.ErrInvalidInput, "no seconds")
	_, _, _, err = repo.CooldownExtend(ctx, extendReq("k", -1))
	assert.ErrorIs(t, err, repository.ErrInvalidInput, "negative seconds")
}

func TestCooldownConcurrentExtendsSumExactly(t *testing.T) {
	repo, raw := mysqlStateRepo(t)
	_, won := claimCooldowns(t, repo, repository.CooldownWindow{Key: "race", TTL: time.Hour})
	require.True(t, won)
	before := raw.CooldownClaim.Query().Where(cooldownclaim.CooldownKey("race")).OnlyX(t.Context()).ExpiresAtMs

	const writers, addEach = 50, int64(2)
	var winners atomic.Int64
	errs := concurrently(writers, func(ctx context.Context, _ int) error {
		_, found, _, err := repo.CooldownExtend(ctx, extendReq("race", addEach))
		if found {
			winners.Add(1)
		}
		return err
	})
	for _, err := range errs {
		require.NoError(t, err)
	}
	assert.EqualValues(t, writers, winners.Load())

	after := raw.CooldownClaim.Query().Where(cooldownclaim.CooldownKey("race")).OnlyX(t.Context()).ExpiresAtMs
	assert.Equal(t, before+writers*addEach*1000, after, "every writer's addition landed exactly once, none lost")
}
