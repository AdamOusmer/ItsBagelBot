// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	balanceReplicas = 12
	balanceRounds   = 30
	balanceCreated  = 100
	balanceSender   = 1 << 40
)

type balanceWriter struct {
	streams *earningStreams
	repo    *Loyalty
	channel uint64
}

func (w balanceWriter) recipient(round int) uint64 { return uint64(1000 - round) }

func (w balanceWriter) adjusted(round int) uint64 { return uint64(2000 + round) }

func (w balanceWriter) watcher(round int) uint64 { return uint64(3000 + round) }

func (w balanceWriter) earner(round int) uint64 { return uint64(2*balanceSender + round) }

func (w balanceWriter) award(round int) data.WatchAwardDTO {
	return data.WatchAwardDTO{
		UserID: w.channel, AccountCreatedAt: balanceCreated, Generation: "1", LiveSession: "live", WindowID: fmt.Sprint("w", round),
		Entries: []data.LoyaltyEarnEntry{
			{ViewerID: balanceSender, ViewerLogin: "sender", Points: 10, WatchSeconds: 60},
			{ViewerID: w.watcher(round), ViewerLogin: fmt.Sprint("watcher", round), Points: 10, WatchSeconds: 60},
		},
	}
}

func (w balanceWriter) round(ctx context.Context, round int) error {
	if err := w.repo.ApplyWatchAward(ctx, w.award(round)); err != nil {
		return fmt.Errorf("watch award: %w", err)
	}
	transfer := Transfer{UserID: w.channel, FromViewerID: balanceSender, TargetLogin: fmt.Sprint("recipient", round), TargetViewerID: w.recipient(round), Amount: 1}
	if _, _, err := w.repo.BalanceTransfer(ctx, transfer); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	adjust := BalanceAdjustment{UserID: w.channel, ViewerID: w.adjusted(round), ViewerLogin: fmt.Sprint("adjusted", round), Value: 5}
	if _, _, err := w.repo.BalanceAdjustViewer(ctx, adjust); err != nil {
		return fmt.Errorf("adjust: %w", err)
	}
	return w.streams.post(ctx, w.repo, data.LoyaltyEarnedDTO{BatchID: fmt.Sprint(w.channel, ":", round), UserID: w.channel, Entries: []data.LoyaltyEarnEntry{{ViewerID: w.earner(round), ViewerLogin: fmt.Sprint("earner", round), Points: 3}}})
}

func (w balanceWriter) run(errs chan<- error) {
	for round := range balanceRounds {
		errs <- w.round(context.Background(), round)
	}
}

func TestBalanceMySQLReplicasPostOtherChannelsWithoutLockConflicts(t *testing.T) {
	raw := loyaltyMySQL(t, "loyalty_balance_")
	replicas := make([]*Loyalty, balanceReplicas)
	for i := range replicas {
		replicas[i] = mysqlReplica(t, raw)
	}
	before := observedLocks(raw)
	errs := make(chan error, balanceReplicas*balanceRounds)
	var writers sync.WaitGroup
	var streams earningStreams
	for replica, repo := range replicas {
		writers.Go(func() { balanceWriter{streams: &streams, repo: repo, channel: uint64(1 + replica)}.run(errs) })
	}
	writers.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	after := observedLocks(raw)

	assert.Zero(t, after.deadlocks-before.deadlocks, "replicas posting to different channels deadlocked")
	assert.Zero(t, after.timeouts-before.timeouts, "replicas posting to different channels timed out on each other's row locks")
	var rows, points int64
	for _, row := range replicas[0].client.Balance.Query().AllX(t.Context()) {
		rows++
		points += row.Points
	}
	channels := int64(balanceReplicas)
	assert.EqualValues(t, channels*(1+4*balanceRounds), rows)
	assert.EqualValues(t, channels*balanceRounds*(10+10+5+3), points)
}

type sharedChannelWriter struct {
	streams *earningStreams
	repo    *Loyalty
	replica int
}

func (w sharedChannelWriter) round(ctx context.Context, round int) error {
	award := balanceWriter{channel: 1}.award(round)
	award.WindowID = fmt.Sprint("w", round, "-", w.replica/2)
	if err := w.repo.ApplyWatchAward(ctx, award); err != nil {
		return fmt.Errorf("watch award: %w", err)
	}
	adjust := BalanceAdjustment{UserID: 1, ViewerID: balanceSender, ViewerLogin: "sender", Value: 5}
	if _, _, err := w.repo.BalanceAdjustViewer(ctx, adjust); err != nil {
		return fmt.Errorf("adjust: %w", err)
	}
	return w.streams.post(ctx, w.repo, data.LoyaltyEarnedDTO{BatchID: fmt.Sprint(w.replica, ":", round), UserID: 1, Entries: []data.LoyaltyEarnEntry{{ViewerID: balanceSender, ViewerLogin: "sender", Points: 3}}})
}

func TestBalanceMySQLReplicasPostSameChannelExactly(t *testing.T) {
	raw := loyaltyMySQL(t, "loyalty_shared_")
	errs := make(chan error, balanceReplicas*balanceRounds)
	var writers sync.WaitGroup
	var streams earningStreams
	for replica := range balanceReplicas {
		w := sharedChannelWriter{streams: &streams, repo: mysqlReplica(t, raw), replica: replica}
		writers.Go(func() {
			for round := range balanceRounds {
				errs <- w.round(context.Background(), round)
			}
		})
	}
	writers.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	row, found, err := mysqlReplica(t, raw).BalanceGet(t.Context(), 1, uint64(balanceSender))
	require.NoError(t, err)
	require.True(t, found)
	points := row.Points
	assert.EqualValues(t, balanceReplicas/2*balanceRounds*10+balanceReplicas*balanceRounds*(5+3), points)
}

type earningStreams [data.CounterPartitions]struct {
	sync.Mutex
	seq uint64
}

func (streams *earningStreams) post(ctx context.Context, r *Loyalty, event data.LoyaltyEarnedDTO) error {
	stream := &streams[event.UserID%data.CounterPartitions]
	stream.Lock()
	defer stream.Unlock()
	stream.seq++
	return r.ApplyEarnings(ctx, data.EarnedSubject(event.UserID), []EarnedDelivery{{Sequence: stream.seq, Event: event}})
}
