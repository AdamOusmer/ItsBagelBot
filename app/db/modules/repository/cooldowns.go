// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ItsBagelBot/app/db/modules/ent"
	"ItsBagelBot/app/db/modules/ent/cooldownclaim"
	"ItsBagelBot/app/db/modules/ent/countdown"
	"ItsBagelBot/app/db/modules/ent/countdowndelivery"
	"ItsBagelBot/app/db/modules/ent/countdownoperation"
	"ItsBagelBot/app/db/modules/ent/variable"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
)

const (
	maxCooldownWindows   = 2
	maxCooldownKeyBytes  = 128
	maxCooldownTTL       = automation.MaxCooldownSeconds * time.Second
	cooldownPruneBatch   = 1000
	cooldownReleaseGrace = 5 * time.Second
)

// ErrInvalidInput marks a request no retry can fix.
var ErrInvalidInput = errors.New("invalid input")

type RecipeState struct{ client *ent.Client }

func NewRecipeState(client *ent.Client) *RecipeState { return &RecipeState{client: client} }

func (*RecipeState) deleteChannelRows(ctx context.Context, tx *ent.Tx, channel uint64) error {
	if _, err := tx.Variable.Delete().Where(variable.UserID(channel)).Exec(ctx); err != nil {
		return err
	}
	if _, err := tx.CooldownClaim.Delete().Where(cooldownclaim.UserID(channel)).Exec(ctx); err != nil {
		return err
	}
	if _, err := tx.Countdown.Delete().Where(countdown.UserID(channel)).Exec(ctx); err != nil {
		return err
	}
	if _, err := tx.CountdownDelivery.Delete().Where(countdowndelivery.UserID(channel)).Exec(ctx); err != nil {
		return err
	}
	_, err := tx.CountdownOperation.Delete().Where(countdownoperation.UserID(channel)).Exec(ctx)
	return err
}

type CooldownWindow struct {
	Key string
	TTL time.Duration
}

func (w CooldownWindow) valid() error {
	if w.Key == "" || len(w.Key) > maxCooldownKeyBytes {
		return fmt.Errorf("%w: cooldown key", ErrInvalidInput)
	}
	if w.TTL <= 0 || w.TTL > maxCooldownTTL {
		return fmt.Errorf("%w: cooldown window", ErrInvalidInput)
	}
	return nil
}

type CooldownClaim struct {
	UserID  uint64
	Windows []CooldownWindow
}

func (c CooldownClaim) valid() error {
	if c.UserID == 0 {
		return fmt.Errorf("%w: user_id", ErrInvalidInput)
	}
	if len(c.Windows) == 0 || len(c.Windows) > maxCooldownWindows {
		return fmt.Errorf("%w: cooldown windows", ErrInvalidInput)
	}
	for _, window := range c.Windows {
		if err := window.valid(); err != nil {
			return err
		}
	}
	return nil
}

// CooldownHold names one window; its expiry tells this claim apart from any later one on the same key.
type CooldownHold struct {
	Key         string
	ExpiresAtMS int64
}

// CooldownClaimAll wins every window or none, claiming in the given order. A refusal returns the window that refused, unless its row is already gone.
func (r *RecipeState) CooldownClaimAll(ctx context.Context, claim CooldownClaim) ([]CooldownHold, bool, error) {
	if err := claim.valid(); err != nil {
		return nil, false, err
	}
	holds := make([]CooldownHold, 0, len(claim.Windows))
	for _, window := range claim.Windows {
		hold, won, err := r.claimCooldownWindow(ctx, claim.UserID, window)
		if err != nil {
			return nil, false, errors.Join(err, r.releaseAfterRefusal(ctx, claim.UserID, holds))
		}
		if !won {
			return r.refusedBy(ctx, claim.UserID, window.Key), false, r.releaseAfterRefusal(ctx, claim.UserID, holds)
		}
		holds = append(holds, hold)
	}
	return holds, true, nil
}

// The refusal already stands, so a failed read only costs the caller its marker rewrite.
func (r *RecipeState) refusedBy(ctx context.Context, userID uint64, key string) []CooldownHold {
	row, err := db.WithRead(ctx, func(ctx context.Context) (*ent.CooldownClaim, error) {
		return r.client.CooldownClaim.Query().Where(cooldownclaim.UserID(userID), cooldownclaim.CooldownKey(key)).Only(ctx)
	})
	if err != nil {
		return nil
	}
	return []CooldownHold{{Key: key, ExpiresAtMS: row.ExpiresAtMs}}
}

func (r *RecipeState) releaseAfterRefusal(ctx context.Context, userID uint64, holds []CooldownHold) error {
	if len(holds) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cooldownReleaseGrace)
	defer cancel()
	return r.CooldownRelease(ctx, userID, holds)
}

func (r *RecipeState) claimCooldownWindow(ctx context.Context, userID uint64, window CooldownWindow) (CooldownHold, bool, error) {
	now := time.Now()
	hold := CooldownHold{Key: window.Key, ExpiresAtMS: now.Add(window.TTL).UnixMilli()}
	won := false
	err := db.RetryTx(ctx, func(ctx context.Context) error {
		return db.WithExec(ctx, func(ctx context.Context) error {
			var err error
			won, err = r.takeCooldownRow(ctx, userID, hold, now.UnixMilli())
			return err
		})
	})
	return hold, won, err
}

// Two autocommit statements, never one transaction: a failed insert keeps a shared lock on the row until commit, and two of those deadlock on the next write.
func (r *RecipeState) takeCooldownRow(ctx context.Context, userID uint64, hold CooldownHold, nowMS int64) (bool, error) {
	revived, err := r.client.CooldownClaim.Update().
		Where(cooldownclaim.UserID(userID), cooldownclaim.CooldownKey(hold.Key), cooldownclaim.ExpiresAtMsLTE(nowMS)).
		SetExpiresAtMs(hold.ExpiresAtMS).
		Save(ctx)
	if err != nil || revived > 0 {
		return revived > 0, err
	}
	err = r.client.CooldownClaim.Create().SetUserID(userID).SetCooldownKey(hold.Key).SetExpiresAtMs(hold.ExpiresAtMS).Exec(ctx)
	if ent.IsConstraintError(err) {
		return false, nil
	}
	return err == nil, err
}

// CooldownRelease gives back only the claims it names, so it cannot erase a later winner.
func (r *RecipeState) CooldownRelease(ctx context.Context, userID uint64, holds []CooldownHold) error {
	if userID == 0 {
		return fmt.Errorf("%w: user_id", ErrInvalidInput)
	}
	var failed error
	for _, hold := range holds {
		failed = errors.Join(failed, r.releaseCooldownRow(ctx, userID, hold))
	}
	return failed
}

func (r *RecipeState) releaseCooldownRow(ctx context.Context, userID uint64, hold CooldownHold) error {
	_, err := r.deleteCooldownRow(ctx, CooldownRow{UserID: userID, CooldownHold: hold})
	return err
}

func (r *RecipeState) deleteCooldownRow(ctx context.Context, row CooldownRow) (int, error) {
	deleted := 0
	err := db.RetryTx(ctx, func(ctx context.Context) error {
		return db.WithExec(ctx, func(ctx context.Context) error {
			var err error
			deleted, err = r.client.CooldownClaim.Delete().
				Where(cooldownclaim.UserID(row.UserID), cooldownclaim.CooldownKey(row.Key), cooldownclaim.ExpiresAtMs(row.ExpiresAtMS)).
				Exec(ctx)
			return err
		})
	})
	return deleted, err
}

// CooldownPeek reads which of the named windows still run; it takes nothing.
func (r *RecipeState) CooldownPeek(ctx context.Context, userID uint64, wanted []CooldownHold) ([]CooldownHold, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: user_id", ErrInvalidInput)
	}
	if len(wanted) == 0 || len(wanted) > maxCooldownWindows {
		return nil, fmt.Errorf("%w: cooldown windows", ErrInvalidInput)
	}
	keys := make([]string, len(wanted))
	for i, hold := range wanted {
		keys[i] = hold.Key
	}
	rows, err := db.WithRead(ctx, func(ctx context.Context) ([]*ent.CooldownClaim, error) {
		return r.client.CooldownClaim.Query().
			Where(cooldownclaim.UserID(userID), cooldownclaim.CooldownKeyIn(keys...), cooldownclaim.ExpiresAtMsGT(time.Now().UnixMilli())).
			All(ctx)
	})
	if err != nil {
		return nil, err
	}
	holds := make([]CooldownHold, len(rows))
	for i, row := range rows {
		holds[i] = CooldownHold{Key: row.CooldownKey, ExpiresAtMS: row.ExpiresAtMs}
	}
	return holds, nil
}

// CooldownExtendRequest names the running window to add to; AddSeconds must be positive.
type CooldownExtendRequest struct {
	UserID     uint64
	Key        string
	AddSeconds int64
}

func (req CooldownExtendRequest) valid() error {
	if req.UserID == 0 {
		return fmt.Errorf("%w: user_id", ErrInvalidInput)
	}
	if req.Key == "" || len(req.Key) > maxCooldownKeyBytes {
		return fmt.Errorf("%w: cooldown key", ErrInvalidInput)
	}
	if req.AddSeconds <= 0 {
		return fmt.Errorf("%w: cooldown extend seconds", ErrInvalidInput)
	}
	return nil
}

func (r *RecipeState) CooldownExtend(ctx context.Context, req CooldownExtendRequest) (expiresAtMS int64, found bool, capped bool, err error) {
	if err := req.valid(); err != nil {
		return 0, false, false, err
	}
	err = db.RetryTx(ctx, func(ctx context.Context) error {
		return db.WithExec(ctx, func(ctx context.Context) error {
			return db.WithTx(ctx, r.client, func(tx *ent.Tx) error {
				var txErr error
				expiresAtMS, found, capped, txErr = r.extendCooldownRow(ctx, tx, req)
				return txErr
			})
		})
	})
	if err != nil {
		return 0, false, false, err
	}
	return expiresAtMS, found, capped, nil
}

func (r *RecipeState) extendCooldownRow(ctx context.Context, tx *ent.Tx, req CooldownExtendRequest) (int64, bool, bool, error) {
	now := time.Now().UnixMilli()
	row, err := tx.CooldownClaim.Query().Where(cooldownclaim.UserID(req.UserID), cooldownclaim.CooldownKey(req.Key), cooldownclaim.ExpiresAtMsGT(now), entutil.ForUpdate).Only(ctx)
	if ent.IsNotFound(err) {
		return 0, false, false, nil
	}
	if err != nil {
		return 0, false, false, err
	}
	limit := now + int64(automation.MaxCooldownSeconds)*1000
	delta := min(req.AddSeconds, int64(automation.MaxCooldownSeconds)) * 1000
	next := row.ExpiresAtMs + max(int64(0), min(delta, limit-row.ExpiresAtMs))
	if err := tx.CooldownClaim.UpdateOneID(row.ID).SetExpiresAtMs(next).Exec(ctx); err != nil {
		return 0, false, false, err
	}
	return next, true, next == limit, nil
}

func (r *RecipeState) CooldownReset(ctx context.Context, userID uint64, name string) error {
	normalized, ok := automation.VariableName(name)
	if userID == 0 || !ok {
		return fmt.Errorf("%w: cooldown identity", ErrInvalidInput)
	}
	key := automation.LongCooldownNamedKey(userID, normalized)
	return db.WithExec(ctx, func(ctx context.Context) error {
		_, err := r.client.CooldownClaim.Delete().Where(
			cooldownclaim.UserID(userID),
			cooldownclaim.Or(cooldownclaim.CooldownKey(key), cooldownclaim.CooldownKeyHasPrefix(key+":")),
		).Exec(ctx)
		return err
	})
}

func (r *RecipeState) PruneExpiredCooldowns(ctx context.Context) error {
	expired := cooldownclaim.ExpiresAtMsLTE(time.Now().UnixMilli())
	return pruneBefore(ctx, func(ctx context.Context) ([]int, error) {
		return r.client.CooldownClaim.Query().Where(expired).Order(cooldownclaim.ByExpiresAtMs()).Limit(cooldownPruneBatch).IDs(ctx)
	}, func(ctx context.Context, ids []int) error {
		_, err := r.client.CooldownClaim.Delete().Where(expired, cooldownclaim.IDIn(ids...)).Exec(ctx)
		return err
	})
}

func (r *RecipeState) PruneCountdownOperations(ctx context.Context) error {
	cutoff := time.Now().Add(-31 * 24 * time.Hour).UnixMilli()
	err := db.WithExec(ctx, func(ctx context.Context) error {
		_, err := r.client.CountdownDelivery.Delete().Where(countdowndelivery.ExpiresAtMsLT(cutoff)).Exec(ctx)
		return err
	})
	if err != nil {
		return err
	}
	expired := countdownoperation.CreatedAtMsLT(cutoff)
	return pruneBefore(ctx, func(ctx context.Context) ([]int, error) {
		return r.client.CountdownOperation.Query().Where(expired).Order(countdownoperation.ByCreatedAtMs()).Limit(cooldownPruneBatch).IDs(ctx)
	}, func(ctx context.Context, ids []int) error {
		_, err := r.client.CountdownOperation.Delete().Where(expired, countdownoperation.IDIn(ids...)).Exec(ctx)
		return err
	})
}

func pruneBefore(ctx context.Context, selectIDs func(context.Context) ([]int, error), remove func(context.Context, []int) error) error {
	for ctx.Err() == nil {
		n, err := db.WithQuery(ctx, func(ctx context.Context) (int, error) {
			ids, err := selectIDs(ctx)
			if err != nil || len(ids) == 0 {
				return 0, err
			}
			return len(ids), remove(ctx, ids)
		})
		if err != nil || n < cooldownPruneBatch {
			return err
		}
	}
	return ctx.Err()
}

// CooldownRow is one stored window due to leave the database.
type CooldownRow struct {
	UserID uint64
	CooldownHold
}

// dueCooldowns never offers a named window: its row stays the truth for its whole life, since cooldown_add can only extend what the database still holds.
func (r *RecipeState) dueCooldowns(ctx context.Context, now time.Time, limit int) ([]CooldownRow, error) {
	rows, err := db.WithRead(ctx, func(ctx context.Context) ([]*ent.CooldownClaim, error) {
		return r.client.CooldownClaim.Query().
			Where(
				cooldownclaim.ExpiresAtMsGT(now.UnixMilli()),
				cooldownclaim.ExpiresAtMsLTE(now.Add(automation.LongCooldownMoveWindow).UnixMilli()),
				cooldownclaim.Not(cooldownclaim.CooldownKeyHasPrefix(automation.LongCooldownNamedPrefix)),
			).
			Order(ent.Asc(cooldownclaim.FieldExpiresAtMs)).
			Limit(limit).
			All(ctx)
	})
	if err != nil {
		return nil, err
	}
	due := make([]CooldownRow, len(rows))
	for i, row := range rows {
		due[i] = CooldownRow{UserID: row.UserID, CooldownHold: CooldownHold{Key: row.CooldownKey, ExpiresAtMS: row.ExpiresAtMs}}
	}
	return due, nil
}
