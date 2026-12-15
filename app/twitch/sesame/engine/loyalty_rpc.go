// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"fmt"
	"strconv"
	"time"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/pkg/bus"

	"github.com/nats-io/nats.go"
)

const loyaltyRPCTimeout = 3 * time.Second

type LoyaltyRPC struct {
	nc     *nats.Conn
	prefix LoyaltyRPCPrefix
}

type LoyaltyRPCPrefix string

func NewLoyaltyRPC(nc *nats.Conn, prefix LoyaltyRPCPrefix) *LoyaltyRPC {
	return &LoyaltyRPC{nc: nc, prefix: prefix}
}

type loyaltyVerb = loyaltyrpc.Verb

func (l *LoyaltyRPC) call(ctx context.Context, verb loyaltyVerb, req loyaltyrpc.Request) (loyaltyrpc.Reply, error) {
	return requestLoyalty[loyaltyrpc.Reply](ctx, l, verb, req)
}

func requestLoyalty[Reply any](ctx context.Context, l *LoyaltyRPC, verb loyaltyVerb, req any) (Reply, error) {
	subject := string(l.prefix) + "." + string(verb)
	return bus.RequestJSONTimeout[Reply](ctx, l.nc, subject, req, loyaltyRPCTimeout)
}

func fmtID(id uint64) string { return strconv.FormatUint(id, 10) }

func (l *LoyaltyRPC) BalanceCredit(ctx context.Context, credit PointCredit) (CreditOutcome, error) {
	reply, err := l.keyedBalance(ctx, loyaltyrpc.VerbBalanceCredit, credit)
	if err != nil {
		return CreditOutcome{}, err
	}
	if reply.Balance == nil {
		return CreditOutcome{}, fmt.Errorf("rpc %s.balance.credit: empty reply", l.prefix)
	}
	return CreditOutcome{Balance: *reply.Balance, Replayed: reply.Replayed}, nil
}

func (l *LoyaltyRPC) BalanceDebit(ctx context.Context, debit PointDebit) (DebitOutcome, error) {
	reply, err := l.keyedBalance(ctx, loyaltyrpc.VerbBalanceDebit, PointCredit(debit))
	out := DebitOutcome{Spent: reply.Spent, Replayed: reply.Replayed}
	if reply.Balance != nil {
		out.Balance = *reply.Balance
	}
	return out, err
}

func (l *LoyaltyRPC) keyedBalance(ctx context.Context, verb loyaltyVerb, mutation PointCredit) (loyaltyrpc.Reply, error) {
	req := loyaltyrpc.Request{UserID: fmtID(mutation.BroadcasterID), ViewerID: fmtID(mutation.ViewerID),
		ViewerLogin: mutation.ViewerLogin, Value: mutation.Value, Key: mutation.Key, AccountCreatedAt: &mutation.AccountCreatedAt}
	return l.call(ctx, verb, req)
}

func (l *LoyaltyRPC) BalanceCountAtLeast(ctx context.Context, broadcasterID uint64, mins BalanceMinimums) (loyaltyrpc.BalanceCount, error) {
	req := loyaltyrpc.BalanceCountRequest{UserID: fmtID(broadcasterID), MinPoints: mins.Points, MinWatchSeconds: mins.WatchSeconds, SnapshotID: mins.SnapshotID}
	return requestLoyalty[loyaltyrpc.BalanceCount](ctx, l, loyaltyrpc.VerbBalanceCountAtLeast, req)
}

type BalanceMinimums struct {
	Points, WatchSeconds int64
	SnapshotID           string
}

type BalanceSnapshotRequest struct {
	BroadcasterID, ViewerID uint64
	SnapshotID              string
}

func (l *LoyaltyRPC) BalanceSnapshot(ctx context.Context, req BalanceSnapshotRequest) (loyaltyrpc.BalanceSnapshot, error) {
	wire := loyaltyrpc.BalanceSnapshotRequest{UserID: fmtID(req.BroadcasterID), ViewerID: fmtID(req.ViewerID), SnapshotID: req.SnapshotID}
	return requestLoyalty[loyaltyrpc.BalanceSnapshot](ctx, l, loyaltyrpc.VerbBalanceSnapshot, wire)
}

func (l *LoyaltyRPC) WatchStatus(ctx context.Context) (loyaltyrpc.WatchStatus, error) {
	return requestLoyalty[loyaltyrpc.WatchStatus](ctx, l, loyaltyrpc.VerbWatchStatus, struct{}{})
}

func (l *LoyaltyRPC) BalanceGet(ctx context.Context, broadcasterID, viewerID uint64) (loyaltyrpc.Balance, error) {
	reply, err := l.call(ctx, loyaltyrpc.VerbBalanceGet, loyaltyrpc.Request{UserID: fmtID(broadcasterID), ViewerID: fmtID(viewerID)})
	if err != nil {
		return loyaltyrpc.Balance{}, err
	}
	if reply.Balance == nil {
		return loyaltyrpc.Balance{}, nil
	}
	return *reply.Balance, nil
}

func (l *LoyaltyRPC) BalanceAdjustViewer(ctx context.Context, adjustment BalanceAdjustment) (loyaltyrpc.Balance, bool, error) {
	verb := loyaltyVerb(loyaltyrpc.VerbBalanceAdd)
	if adjustment.Absolute {
		verb = loyaltyrpc.VerbBalanceSet
	}
	req := loyaltyrpc.Request{UserID: fmtID(adjustment.BroadcasterID), ViewerLogin: adjustment.ViewerLogin, Value: adjustment.Value}
	if adjustment.ViewerID != 0 {
		req.TargetViewerID = fmtID(adjustment.ViewerID)
	}
	reply, err := l.call(ctx, verb, req)
	if err != nil {
		return loyaltyrpc.Balance{}, false, err
	}
	if !reply.Found || reply.Balance == nil {
		return loyaltyrpc.Balance{}, false, nil
	}
	return *reply.Balance, true, nil
}

func (l *LoyaltyRPC) BalanceTransfer(ctx context.Context, transfer PointTransfer) (bal loyaltyrpc.Balance, target *loyaltyrpc.Balance, found, moved bool, err error) {
	reply, err := l.call(ctx, loyaltyrpc.VerbBalanceTransfer, loyaltyrpc.Request{
		UserID:         fmtID(transfer.BroadcasterID),
		ViewerID:       fmtID(transfer.FromViewerID),
		ViewerLogin:    transfer.TargetLogin,
		TargetViewerID: fmtID(transfer.TargetViewerID),
		Value:          transfer.Amount,
	})
	if err != nil {
		return loyaltyrpc.Balance{}, nil, false, false, err
	}
	if !reply.Found || reply.Balance == nil {
		return loyaltyrpc.Balance{}, nil, false, false, nil
	}
	return *reply.Balance, reply.TargetBalance, true, reply.Spent && reply.TargetBalance != nil, nil
}

func (l *LoyaltyRPC) Top(ctx context.Context, broadcasterID uint64, limit int) ([]loyaltyrpc.Balance, error) {
	reply, err := l.topReply(ctx, broadcasterID, limit)
	return reply.Top, err
}

func (l *LoyaltyRPC) topReply(ctx context.Context, broadcasterID uint64, limit int) (loyaltyrpc.Reply, error) {
	return l.call(ctx, loyaltyrpc.VerbTopGet, loyaltyrpc.Request{UserID: fmtID(broadcasterID), Limit: limit})
}

func (l *LoyaltyRPC) CounterGet(ctx context.Context, target CounterTarget) (loyaltyrpc.Counter, bool, error) {
	req := loyaltyrpc.Request{UserID: fmtID(target.BroadcasterID), Name: target.Name, Command: target.Command}
	if target.ViewerID != 0 {
		req.ViewerID = fmtID(target.ViewerID)
	}
	reply, err := l.call(ctx, loyaltyrpc.VerbCounterGet, req)
	if err != nil {
		return loyaltyrpc.Counter{}, false, err
	}
	if !reply.Found || reply.Counter == nil {
		return loyaltyrpc.Counter{}, false, nil
	}
	return *reply.Counter, true, nil
}

func (l *LoyaltyRPC) CounterCreate(ctx context.Context, ref counterRef, scope counterScope) (loyaltyrpc.Counter, error) {
	reply, err := l.call(ctx, loyaltyrpc.VerbCounterCreate, loyaltyrpc.Request{UserID: fmtID(ref.broadcasterID), Name: ref.name, Scope: string(scope)})
	if err != nil {
		return loyaltyrpc.Counter{}, err
	}
	if reply.Counter == nil {
		return loyaltyrpc.Counter{}, fmt.Errorf("rpc %s.counter.create: empty reply", l.prefix)
	}
	return *reply.Counter, nil
}

func (l *LoyaltyRPC) CounterSet(ctx context.Context, set CounterAssignment) (bool, error) {
	req := loyaltyrpc.Request{
		UserID: fmtID(set.BroadcasterID), Name: set.Name, Command: set.Command, Value: set.Value, RequireTarget: set.RequireTarget,
	}
	if set.ViewerID != 0 {
		req.ViewerID = fmtID(set.ViewerID)
		req.ViewerLogin = set.ViewerLogin
	}
	reply, err := l.call(ctx, loyaltyrpc.VerbCounterSet, req)
	if err != nil {
		return false, err
	}
	return reply.Found, nil
}

func (l *LoyaltyRPC) PromoteTrial(ctx context.Context, broadcasterID uint64) error {
	_, err := l.call(ctx, loyaltyrpc.VerbCounterPromoteTrial, loyaltyrpc.Request{UserID: fmtID(broadcasterID)})
	return err
}

func (l *LoyaltyRPC) CounterDelete(ctx context.Context, ref counterRef) error {
	_, err := l.call(ctx, loyaltyrpc.VerbCounterDelete, loyaltyrpc.Request{UserID: fmtID(ref.broadcasterID), Name: ref.name})
	return err
}

func (l *LoyaltyRPC) CounterList(ctx context.Context, broadcasterID uint64) ([]loyaltyrpc.Counter, error) {
	reply, err := l.call(ctx, loyaltyrpc.VerbCounterList, loyaltyrpc.Request{UserID: fmtID(broadcasterID)})
	if err != nil {
		return nil, err
	}
	return reply.Counters, nil
}

func (l *LoyaltyRPC) BalanceWager(ctx context.Context, wager PointWager) (WagerOutcome, error) {
	reply, err := l.call(ctx, loyaltyrpc.VerbBalanceWager, loyaltyrpc.Request{UserID: fmtID(wager.BroadcasterID), ViewerID: fmtID(wager.ViewerID), ViewerLogin: wager.Login, Value: wager.Amount, Won: wager.Won})
	if err != nil {
		return WagerOutcome{}, err
	}
	out := WagerOutcome{Found: reply.Found, Applied: reply.Spent, LimitExceeded: reply.LimitExceeded}
	if reply.Balance != nil {
		out.Balance = *reply.Balance
	}
	return out, nil
}
