// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/db/modules/ent"
	"ItsBagelBot/app/db/modules/ent/cooldownclaim"
	"ItsBagelBot/app/db/modules/repository"
	"ItsBagelBot/internal/domain/automation"

	atlas "ariga.io/atlas/sql/schema"
	entschema "entgo.io/ent/dialect/sql/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	cooldownChannel = uint64(5)
	claimers        = 100
)

func eachCooldownStore(t *testing.T, run func(t *testing.T, repo *repository.RecipeState, raw *recipeStore)) {
	t.Helper()
	t.Run("sqlite", func(t *testing.T) {
		repo, raw := sqliteStateRepo(t)
		run(t, repo, raw)
	})
	t.Run("mysql", func(t *testing.T) {
		repo, raw := mysqlStateRepo(t)
		raw.driver.DB().SetMaxOpenConns(8)
		run(t, repo, raw)
	})
}

func window(key string) repository.CooldownWindow {
	return repository.CooldownWindow{Key: key, TTL: 7 * 24 * time.Hour}
}

func claimCooldowns(t *testing.T, repo *repository.RecipeState, windows ...repository.CooldownWindow) ([]repository.CooldownHold, bool) {
	t.Helper()
	holds, won, err := repo.CooldownClaimAll(context.Background(), repository.CooldownClaim{UserID: cooldownChannel, Windows: windows})
	require.NoError(t, err)
	return holds, won
}

func expireCooldown(t *testing.T, raw *recipeStore, key string) {
	t.Helper()
	err := raw.CooldownClaim.Update().Where(cooldownclaim.CooldownKey(key)).SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Exec(t.Context())
	require.NoError(t, err)
}

func cooldownRows(t *testing.T, raw *recipeStore) []string {
	t.Helper()
	return raw.CooldownClaim.Query().Order(cooldownclaim.ByCooldownKey()).Select(cooldownclaim.FieldCooldownKey).StringsX(t.Context())
}

func TestCooldownWindowRefusesUntilExpiry(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		holds, won := claimCooldowns(t, repo, window("k"))
		require.True(t, won)
		require.Len(t, holds, 1)
		assert.InDelta(t, time.Now().Add(7*24*time.Hour).UnixMilli(), holds[0].ExpiresAtMS, 60_000)

		_, won = claimCooldowns(t, repo, window("k"))
		assert.False(t, won, "a live window refuses")

		ctx := context.Background()
		_, won, err := repo.CooldownClaimAll(ctx, repository.CooldownClaim{UserID: cooldownChannel + 1, Windows: []repository.CooldownWindow{window("k")}})
		require.NoError(t, err)
		assert.True(t, won, "the same key in another channel is free")

		expireCooldown(t, raw, "k")
		again, won := claimCooldowns(t, repo, window("k"))
		assert.True(t, won, "an expired window is free")
		assert.Greater(t, again[0].ExpiresAtMS, time.Now().UnixMilli())
	})
}

func TestCooldownResetFreesAllWindowsOfThatName(t *testing.T) {
	repo, _ := sqliteStateRepo(t)
	key := automation.LongCooldownNamedKey(cooldownChannel, "raffle")
	windows := []repository.CooldownWindow{window(key), window(key + ":42"), window(key + ":99")}
	neighbor := window(key + "2")
	for _, initial := range append(windows, neighbor) {
		_, won := claimCooldowns(t, repo, initial)
		require.True(t, won)
	}
	require.NoError(t, repo.CooldownReset(t.Context(), cooldownChannel, "Raffle"))
	var results []bool
	for _, next := range append(windows, neighbor) {
		_, won := claimCooldowns(t, repo, next)
		results = append(results, won)
	}
	require.Equal(t, []bool{true, true, true, false}, results)
}

func oneWinnerAmong(t *testing.T, repo *repository.RecipeState, windows func(i int) []repository.CooldownWindow) int64 {
	t.Helper()
	var winners atomic.Int64
	errs := concurrently(claimers, func(ctx context.Context, i int) error {
		_, won, err := repo.CooldownClaimAll(ctx, repository.CooldownClaim{UserID: cooldownChannel, Windows: windows(i)})
		if won {
			winners.Add(1)
		}
		return err
	})
	for _, err := range errs {
		require.NoError(t, err)
	}
	return winners.Load()
}

func TestCooldownConcurrentClaimersHaveOneWinner(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		same := func(int) []repository.CooldownWindow { return []repository.CooldownWindow{window("race")} }

		assert.EqualValues(t, 1, oneWinnerAmong(t, repo, same), "absent row")
		assert.EqualValues(t, 0, oneWinnerAmong(t, repo, same), "live row")

		expireCooldown(t, raw, "race")
		assert.EqualValues(t, 1, oneWinnerAmong(t, repo, same), "expired row")
		assert.Equal(t, []string{"race"}, cooldownRows(t, raw))
	})
}

func TestCooldownMixedWindowsOneWinnerAcrossViewers(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		winners := oneWinnerAmong(t, repo, func(i int) []repository.CooldownWindow {
			return []repository.CooldownWindow{window(fmt.Sprintf("viewer:%d", i)), window("global")}
		})

		assert.EqualValues(t, 1, winners)
		rows := cooldownRows(t, raw)
		assert.Len(t, rows, 2, "every refused viewer gave its row back: %v", rows)
		assert.Contains(t, rows, "global")
	})
}

func TestCooldownClaimUnderCleanupKeepsOneWinner(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		ctx, stop := context.WithCancel(context.Background())
		cleaned := make(chan struct{})
		go func() {
			defer close(cleaned)
			for ctx.Err() == nil {
				_ = repo.PruneExpiredCooldowns(ctx)
			}
		}()
		defer func() { stop(); <-cleaned }()

		same := func(int) []repository.CooldownWindow { return []repository.CooldownWindow{window("swept")} }
		for range 5 {
			assert.EqualValues(t, 1, oneWinnerAmong(t, repo, same))
			expireCooldown(t, raw, "swept")
		}
	})
}

func TestCooldownRefusalSpendsNothing(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		_, won := claimCooldowns(t, repo, window("taken"))
		require.True(t, won)

		_, won = claimCooldowns(t, repo, window("free"), window("taken"))

		assert.False(t, won)
		assert.Equal(t, []string{"taken"}, cooldownRows(t, raw), "the free window is not spent")
		holds, won := claimCooldowns(t, repo, window("free"))
		assert.True(t, won)
		assert.Len(t, holds, 1)
	})
}

func TestCooldownReleaseGivesBackOnlyItsOwnClaim(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		ctx := context.Background()
		first, won := claimCooldowns(t, repo, window("k"))
		require.True(t, won)
		expireCooldown(t, raw, "k")
		second, won := claimCooldowns(t, repo, repository.CooldownWindow{Key: "k", TTL: 8 * 24 * time.Hour})
		require.True(t, won)

		require.NoError(t, repo.CooldownRelease(ctx, cooldownChannel, first))
		_, won = claimCooldowns(t, repo, window("k"))
		assert.False(t, won, "a stale release leaves the later winner standing")

		require.NoError(t, repo.CooldownRelease(ctx, cooldownChannel, second))
		_, won = claimCooldowns(t, repo, window("k"))
		assert.True(t, won)
	})
}

func TestCooldownPruneDeletesOnlyExpiredPastOneBatch(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		ctx := context.Background()
		const expired = 2500
		past := time.Now().Add(-time.Hour).UnixMilli()
		err := raw.CooldownClaim.MapCreateBulk(make([]struct{}, expired), func(c *ent.CooldownClaimCreate, i int) {
			c.SetUserID(uint64(i + 1)).SetCooldownKey(fmt.Sprint("old:", i)).SetExpiresAtMs(past)
		}).Exec(ctx)
		require.NoError(t, err)
		_, won := claimCooldowns(t, repo, window("live"))
		require.True(t, won)

		require.NoError(t, repo.PruneExpiredCooldowns(ctx))

		assert.Equal(t, []string{"live"}, cooldownRows(t, raw))
	})
}

func TestCooldownRefusalNamesTheWindowAndItsExpiry(t *testing.T) {
	eachCooldownStore(t, func(t *testing.T, repo *repository.RecipeState, raw *recipeStore) {
		holds, won := claimCooldowns(t, repo, window("taken"))
		require.True(t, won)

		refused, won := claimCooldowns(t, repo, window("free"), window("taken"))

		assert.False(t, won)
		assert.Equal(t, holds, refused)
		assert.Equal(t, []string{"taken"}, cooldownRows(t, raw))
	})
}

func TestCooldownClaimRefusesBadInput(t *testing.T) {
	repo, _ := sqliteStateRepo(t)
	ctx := context.Background()
	for name, claim := range map[string]repository.CooldownClaim{
		"no channel":  {Windows: []repository.CooldownWindow{window("k")}},
		"no windows":  {UserID: cooldownChannel},
		"three":       {UserID: cooldownChannel, Windows: []repository.CooldownWindow{window("a"), window("b"), window("c")}},
		"empty key":   {UserID: cooldownChannel, Windows: []repository.CooldownWindow{window("")}},
		"long key":    {UserID: cooldownChannel, Windows: []repository.CooldownWindow{window(strings.Repeat("k", 129))}},
		"no ttl":      {UserID: cooldownChannel, Windows: []repository.CooldownWindow{{Key: "k"}}},
		"over thirty": {UserID: cooldownChannel, Windows: []repository.CooldownWindow{{Key: "k", TTL: 30*24*time.Hour + time.Second}}},
	} {
		_, won, err := repo.CooldownClaimAll(ctx, claim)
		assert.False(t, won, name)
		assert.ErrorIs(t, err, repository.ErrInvalidInput, name)
	}
}

func TestCooldownMySQLClusteredOnNaturalKey(t *testing.T) {
	_, raw := mysqlStateRepo(t)
	require.NoError(t, raw.Schema.Create(t.Context(), entschema.WithDiffHook(func(next entschema.Differ) entschema.Differ {
		return entschema.DiffFunc(func(current, desired *atlas.Schema) ([]atlas.Change, error) {
			table, ok := current.Table(cooldownclaim.Table)
			require.True(t, ok)
			columns := []string{}
			for _, part := range table.PrimaryKey.Parts {
				columns = append(columns, part.C.Name)
			}
			assert.Equal(t, []string{"user_id", "cooldown_key"}, columns)
			return nil, nil
		})
	})))
}
