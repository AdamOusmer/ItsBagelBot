// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"fmt"
	"slices"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/app/db/loyalty/ent/streamsession"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/db"
)

const streamHistoryPage = 200

type StreamChange struct {
	UserID           uint64
	AccountCreatedAt int64
	Live             bool
	At               time.Time
}

func (c StreamChange) validate() error {
	if c.UserID == 0 || c.AccountCreatedAt <= 0 {
		return fmt.Errorf("%w: user_id/account_created_at", ErrInvalidInput)
	}
	if c.At.UnixMilli() <= 0 {
		return fmt.Errorf("%w: at", ErrInvalidInput)
	}
	return nil
}

type streamTotals struct{ messages, answered, redemptions, points int64 }

// RecordStream opens a session on go-live and closes the newest open one on go-offline; a replay changes nothing.
func (r *Loyalty) RecordStream(ctx context.Context, change StreamChange) (bool, error) {
	if err := change.validate(); err != nil {
		return false, err
	}
	return db.RetryWithTxResult(ctx, r.client, func(tx *ent.Tx) (bool, error) {
		admitted, err := r.admitStreamChange(ctx, tx, change)
		if err != nil || !admitted {
			return false, err
		}
		if change.Live {
			return true, openStream(ctx, tx, change)
		}
		return closeStream(ctx, tx, change)
	})
}

func (r *Loyalty) admitStreamChange(ctx context.Context, tx *ent.Tx, change StreamChange) (bool, error) {
	account, err := r.fence(ctx, tx, change.UserID, change.AccountCreatedAt)
	if err != nil {
		return false, err
	}
	return r.admitAccount(ctx, tx, loyaltyAccountReplacement{userID: change.UserID, prior: account.instance, next: change.AccountCreatedAt}, account.deleted)
}

func openStream(ctx context.Context, tx *ent.Tx, change StreamChange) error {
	before, err := readStreamTotals(ctx, tx, change.UserID)
	if err != nil {
		return err
	}
	return tx.StreamSession.Create().
		SetUserID(change.UserID).
		SetStartedAtMs(change.At.UnixMilli()).
		SetMessagesBefore(before.messages).
		SetAnsweredBefore(before.answered).
		SetRedemptionsBefore(before.redemptions).
		SetPointsBefore(before.points).
		OnConflictColumns(streamsession.FieldUserID, streamsession.FieldStartedAtMs).
		Ignore().
		Exec(ctx)
}

func closeStream(ctx context.Context, tx *ent.Tx, change StreamChange) (bool, error) {
	newest, found, err := optionalRow(tx.StreamSession.Query().
		Where(streamsession.UserIDEQ(change.UserID)).
		Order(ent.Desc(streamsession.FieldStartedAtMs)).
		First(ctx))
	if err != nil || !found {
		return false, err
	}
	if newest.EndedAtMs != 0 || newest.StartedAtMs >= change.At.UnixMilli() {
		return false, nil
	}
	after, err := readStreamTotals(ctx, tx, change.UserID)
	if err != nil {
		return false, err
	}
	return true, newest.Update().
		SetEndedAtMs(change.At.UnixMilli()).
		SetMessages(max(after.messages-newest.MessagesBefore, 0)).
		SetAnswered(max(after.answered-newest.AnsweredBefore, 0)).
		SetRedemptions(max(after.redemptions-newest.RedemptionsBefore, 0)).
		SetPoints(max(after.points-newest.PointsBefore, 0)).
		Exec(ctx)
}

func readStreamTotals(ctx context.Context, tx *ent.Tx, userID uint64) (streamTotals, error) {
	rows, err := tx.Counter.Query().
		Where(counter.UserIDEQ(userID), counter.NameIn(data.CounterMessagesProcessed, data.CounterCommandsAnswered, data.CounterRewardsRedeemed, data.CounterPointsRedeemed)).
		All(ctx)
	if err != nil {
		return streamTotals{}, err
	}
	values := make(map[string]int64, len(rows))
	for _, row := range rows {
		values[row.Name] = row.Value
	}
	return streamTotals{
		messages:    values[data.CounterMessagesProcessed],
		answered:    values[data.CounterCommandsAnswered],
		redemptions: values[data.CounterRewardsRedeemed],
		points:      values[data.CounterPointsRedeemed],
	}, nil
}

// StreamHistory lists sessions, newest first. An open session that is not the newest never got its end, so it is left out.
func (r *Loyalty) StreamHistory(ctx context.Context, userID uint64) ([]*ent.StreamSession, error) {
	rows, err := db.WithRead(ctx, func(ctx context.Context) ([]*ent.StreamSession, error) {
		return r.client.StreamSession.Query().
			Where(streamsession.UserIDEQ(userID)).
			Order(ent.Desc(streamsession.FieldStartedAtMs)).
			Limit(streamHistoryPage).
			All(ctx)
	})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ended := slices.DeleteFunc(rows[1:], func(row *ent.StreamSession) bool { return row.EndedAtMs == 0 })
	return rows[:1+len(ended)], nil
}
