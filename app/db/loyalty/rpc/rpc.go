// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"strconv"

	"go.uber.org/zap"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/invalidate"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/internal/watchtime"
	"ItsBagelBot/pkg/bus"
)

type loyaltyRPC struct {
	repo          *repository.Loyalty
	log           *zap.Logger
	invalidations *bus.Invalidations
	watchStatus   func(context.Context) (watchtime.BacklogStatus, error)
}

func Subscribe(w Wiring, prefix string) error {
	if w.WatchStatus == nil {
		return errors.New("loyalty RPC requires WatchStatus")
	}
	l := &loyaltyRPC{repo: w.Repo, log: w.Log, invalidations: w.Invalidations, watchStatus: w.WatchStatus}
	if err := bus.Serve(w.RPCWiring, prefix+"."+loyaltyrpc.VerbBalanceSnapshot, l.handleBalanceSnapshot); err != nil {
		return err
	}
	if err := bus.Serve(w.RPCWiring, prefix+"."+loyaltyrpc.VerbBalanceCountAtLeast, l.handleBalanceCount); err != nil {
		return err
	}
	if err := bus.Serve(w.RPCWiring, prefix+"."+loyaltyrpc.VerbWatchStatus, l.handleWatchStatus); err != nil {
		return err
	}

	if err := l.subscribeFreeze(w.RPCWiring, prefix); err != nil {
		return err
	}
	if err := l.subscribeSnapshots(w.RPCWiring, prefix); err != nil {
		return err
	}
	if err := l.subscribeStreams(w.RPCWiring, prefix); err != nil {
		return err
	}

	return bus.ServeVerbs(w.RPCWiring, prefix,
		bus.At(loyaltyrpc.VerbBalanceGet, l.handleBalanceGet),
		bus.At(loyaltyrpc.VerbBalanceCredit, l.keyedBalanceHandler(loyaltyrpc.VerbBalanceCredit, l.repo.BalanceCredit)),
		bus.At(loyaltyrpc.VerbBalanceDebit, l.keyedBalanceHandler(loyaltyrpc.VerbBalanceDebit, l.repo.BalanceDebit)),
		bus.At(loyaltyrpc.VerbBalanceSet, l.handleBalanceSet),
		bus.At(loyaltyrpc.VerbBalanceAdd, l.handleBalanceAdd),
		bus.At(loyaltyrpc.VerbBalanceWager, l.handleBalanceWager),
		bus.At(loyaltyrpc.VerbBalanceTransfer, l.handleBalanceTransfer),
		bus.At(loyaltyrpc.VerbBalanceReset, l.handleBalanceReset),
		bus.At(loyaltyrpc.VerbTopGet, l.handleTopGet),
		bus.At(loyaltyrpc.VerbCounterGet, l.handleCounterGet),
		bus.At(loyaltyrpc.VerbCounterCreate, l.handleCounterCreate),
		bus.At(loyaltyrpc.VerbCounterSet, l.handleCounterSet),
		bus.At(loyaltyrpc.VerbCounterImport, l.handleCounterImport),
		bus.At(loyaltyrpc.VerbCounterRename, l.handleCounterRename),
		bus.At(loyaltyrpc.VerbCounterDelete, l.handleCounterDelete),
		bus.At(loyaltyrpc.VerbCounterEntryDelete, l.handleCounterEntryDelete),
		bus.At(loyaltyrpc.VerbCounterList, l.handleCounterList),
		bus.At(loyaltyrpc.VerbCounterBoard, l.handleCounterBoard),
		bus.At(loyaltyrpc.VerbCounterEntries, l.handleCounterEntries),
		bus.At(loyaltyrpc.VerbCounterTrial, l.handleCounterTrial),
		bus.At(loyaltyrpc.VerbCounterPromoteTrial, l.handlePromoteTrial),
	)
}

type Wiring struct {
	bus.RPCWiring
	Repo          *repository.Loyalty
	Invalidations *bus.Invalidations
	WatchStatus   func(context.Context) (watchtime.BacklogStatus, error)
}

func refuse(code domainrpc.Code, message string) loyaltyrpc.Reply {
	return loyaltyrpc.Reply{Refusal: domainrpc.Refused(code, message)}
}

func parseIDs(req loyaltyrpc.Request, allowBotNS bool) (userID, viewerID uint64, ok bool, reply loyaltyrpc.Reply) {
	uid, err := bus.UserID(req.UserID)
	if err != nil {
		return 0, 0, false, refuse(domainrpc.CodeInvalid, err.Error())
	}
	if uid == 0 && !allowBotNS {
		return 0, 0, false, refuse(domainrpc.CodeInvalid, bus.ErrInvalidUserID.Error())
	}
	if req.ViewerID != "" {
		vid, err := strconv.ParseUint(req.ViewerID, 10, 64)
		if err != nil {
			return 0, 0, false, refuse(domainrpc.CodeInvalid, "invalid viewer_id")
		}
		viewerID = vid
	}
	return uid, viewerID, true, loyaltyrpc.Reply{}
}

func requireViewer(req loyaltyrpc.Request) (userID, viewerID uint64, ok bool, reply loyaltyrpc.Reply) {
	userID, viewerID, ok, reply = parseIDs(req, false)
	if ok && viewerID == 0 {
		return 0, 0, false, refuse(domainrpc.CodeInvalid, "invalid viewer_id")
	}
	return userID, viewerID, ok, reply
}

func (l *loyaltyRPC) fail(op string, err error) loyaltyrpc.Reply {
	refusal := domainrpc.Fail(err,
		domainrpc.Is(repository.ErrInvalidInput, domainrpc.CodeInvalid),
		domainrpc.Is(repository.ErrFrozen, domainrpc.CodeConflict),
		domainrpc.Is(repository.ErrStaleFreezePin, domainrpc.CodeConflict),
		domainrpc.Is(repository.ErrSnapshotGone, loyaltyrpc.RefusalSnapshotGone),
		domainrpc.Is(repository.ErrStandingsAccountRetired, domainrpc.CodeForbidden),
	)
	switch refusal.Code {
	case domainrpc.CodeInvalid, domainrpc.CodeConflict, loyaltyrpc.RefusalSnapshotGone, domainrpc.CodeForbidden:
		return loyaltyrpc.Reply{Refusal: refusal}
	}
	l.log.Warn(op+" failed", zap.Error(err))
	return refuse(domainrpc.CodeInternal, "loyalty request failed")
}

func balanceView(row *ent.Balance) *loyaltyrpc.Balance {
	return repository.BalanceView(row)
}

func (l *loyaltyRPC) handleBalanceGet(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	userID, viewerID, ok, reply := requireViewer(req)
	if !ok {
		return reply
	}
	row, found, err := l.repo.BalanceGet(ctx, userID, viewerID)
	if err != nil {
		return l.fail("loyalty balance.get", err)
	}
	if !found {
		return loyaltyrpc.Reply{Balance: &loyaltyrpc.Balance{ViewerID: req.ViewerID}, Found: false}
	}
	return loyaltyrpc.Reply{Balance: balanceView(row), Found: true}
}

func (l *loyaltyRPC) handleBalanceSet(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	return l.adjustBalance(ctx, req, true)
}

func (l *loyaltyRPC) handleBalanceAdd(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	return l.adjustBalance(ctx, req, false)
}

func (l *loyaltyRPC) handleBalanceReset(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	userID, err := bus.UserID(req.UserID)
	if err != nil || userID == 0 {
		return refuse(domainrpc.CodeInvalid, bus.ErrInvalidUserID.Error())
	}
	return l.resetBalances(ctx, userID)
}

func (l *loyaltyRPC) resetBalances(ctx context.Context, userID uint64) loyaltyrpc.Reply {
	reset, err := l.repo.BalanceReset(ctx, userID)
	if err != nil {
		return l.fail("loyalty balance.reset", err)
	}
	l.invalidations.Publish(invalidate.ScopeLoyalty, userID)
	return loyaltyrpc.Reply{Total: reset}
}

func (l *loyaltyRPC) adjustBalance(ctx context.Context, req loyaltyrpc.Request, absolute bool) loyaltyrpc.Reply {
	userID, _, ok, reply := parseIDs(req, false)
	if !ok {
		return reply
	}
	targetID, err := adjustTargetID(req.TargetViewerID)
	if err != nil {
		return refuse(domainrpc.CodeInvalid, err.Error())
	}
	row, found, err := l.adjustViewerBalance(ctx, repository.BalanceAdjustment{UserID: userID, ViewerID: targetID, ViewerLogin: req.ViewerLogin, Value: req.Value, Absolute: absolute})
	if err != nil {
		return l.fail("loyalty balance adjust", err)
	}
	if !found {
		return loyaltyrpc.Reply{Found: false}
	}
	return loyaltyrpc.Reply{Balance: balanceView(row), Found: true}
}

func (l *loyaltyRPC) adjustViewerBalance(ctx context.Context, target repository.BalanceAdjustment) (*ent.Balance, bool, error) {
	if target.ViewerID != 0 {
		return l.repo.BalanceAdjustViewer(ctx, target)
	}
	return l.repo.BalanceAdjust(ctx, target)
}

func adjustTargetID(id string) (uint64, error) {
	if id == "" {
		return 0, nil
	}
	return transferTargetID(id)
}

func transferTargetID(id string) (uint64, error) {
	viewerID, err := strconv.ParseUint(id, 10, 64)
	if err != nil || viewerID == 0 {
		return 0, errors.New("invalid target_viewer_id")
	}
	return viewerID, nil
}

func (l *loyaltyRPC) handleBalanceTransfer(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	userID, viewerID, ok, reply := requireViewer(req)
	if !ok {
		return reply
	}
	targetID, err := transferTargetID(req.TargetViewerID)
	if err != nil {
		return refuse(domainrpc.CodeInvalid, err.Error())
	}
	out, found, err := l.repo.BalanceTransfer(ctx, repository.Transfer{UserID: userID, FromViewerID: viewerID, TargetLogin: req.ViewerLogin, TargetViewerID: targetID, Amount: req.Value})
	if err != nil {
		return l.fail("loyalty balance.transfer", err)
	}
	if !found || out == nil {
		return loyaltyrpc.Reply{Found: false}
	}
	sent := loyaltyrpc.Reply{Balance: balanceView(out.From)}
	sent.Found = true
	sent.Spent = out.To != nil
	if out.To != nil {
		sent.TargetBalance = balanceView(out.To)
	}
	return sent
}

func (l *loyaltyRPC) handleCounterEntries(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	userID, _, ok, reply := parseIDs(req, true)
	if !ok {
		return reply
	}
	page, err := l.repo.CounterEntries(ctx, repository.CounterRef{UserID: userID, Name: req.Name},
		repository.EntryQuery{Limit: req.Limit, Offset: req.Offset, Search: req.Query})
	if err != nil {
		return l.fail("loyalty counter.entries", err)
	}
	entries := make([]loyaltyrpc.CounterEntry, 0, len(page.Rows))
	for _, e := range page.Rows {
		login := e.ViewerLogin
		if login == "" {
			login = page.Logins[e.ViewerID]
		}
		entries = append(entries, loyaltyrpc.CounterEntry{
			ViewerID:    strconv.FormatUint(e.ViewerID, 10),
			ViewerLogin: login,
			ViewerName:  e.ViewerName,
			Command:     e.Command,
			Value:       e.Value,
		})
	}
	return loyaltyrpc.Reply{Entries: entries, Total: page.Total, Found: true}
}

func (l *loyaltyRPC) queryCounter(ctx context.Context, req loyaltyrpc.Request, create bool) loyaltyrpc.Reply {
	userID, viewerID, ok, reply := parseIDs(req, true)
	if !ok {
		return reply
	}
	if create {
		return l.createCounter(ctx, userID, req)
	}
	row, value, found, err := l.repo.CounterGet(ctx, repository.CounterRef{UserID: userID, Name: req.Name}, repository.SetTarget{ViewerID: viewerID, Command: req.Command})
	if err != nil {
		return l.fail("loyalty counter.get", err)
	}
	if !found {
		return loyaltyrpc.Reply{Found: false}
	}
	return loyaltyrpc.Reply{
		Counter: &loyaltyrpc.Counter{Name: row.Name, Scope: row.Scope, Value: value},
		Found:   true,
	}
}

func (l *loyaltyRPC) handleCounterTrial(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	return l.counterRows(ctx, req, false, "loyalty counter.trial", l.repo.TrialCounters)
}

func (l *loyaltyRPC) handlePromoteTrial(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	userID, _, ok, reply := parseIDs(req, false)
	if !ok {
		return reply
	}
	promoted, err := l.repo.PromoteTrial(ctx, userID)
	if err != nil {
		return l.fail("loyalty counter.promote_trial", err)
	}
	return loyaltyrpc.Reply{Found: promoted}
}

func (l *loyaltyRPC) handleCounterCreate(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	return l.queryCounter(ctx, req, true)
}

func (l *loyaltyRPC) createCounter(ctx context.Context, userID uint64, req loyaltyrpc.Request) loyaltyrpc.Reply {
	row, err := l.repo.CounterCreate(ctx, repository.CounterRef{UserID: userID, Name: req.Name}, req.Scope)
	if err != nil {
		return l.fail("loyalty counter.create", err)
	}
	l.counterChanged(userID, req.Name)
	return loyaltyrpc.Reply{
		Counter: &loyaltyrpc.Counter{Name: row.Name, Scope: row.Scope, Value: row.Value},
		Found:   true,
	}
}

func (l *loyaltyRPC) foundReply(op string, found bool, err error) loyaltyrpc.Reply {
	if err != nil {
		return l.fail(op, err)
	}
	return loyaltyrpc.Reply{Found: found}
}

func (l *loyaltyRPC) handleCounterSet(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	userID, viewerID, ok, reply := parseIDs(req, true)
	if !ok {
		return reply
	}
	if viewerID == 0 && req.ViewerLogin != "" {
		return refuse(domainrpc.CodeInvalid, "invalid viewer_id")
	}
	value, err := counterSetValue(req)
	if err != nil {
		return l.fail("loyalty counter.set", err)
	}
	target := repository.SetTarget{
		ViewerID: viewerID, Command: req.Command, ViewerLogin: req.ViewerLogin, Value: value, RequireTarget: req.RequireTarget,
	}
	found, err := l.repo.CounterSet(ctx, repository.CounterRef{UserID: userID, Name: req.Name}, target)
	if errors.Is(err, repository.ErrCounterTargetRequired) {
		return refuse(domainrpc.CodeInvalid, loyaltyrpc.CounterTargetRequired)
	}
	if err == nil && found {
		l.counterChanged(userID, req.Name)
	}
	return l.foundReply("loyalty counter.set", found, err)
}

func (l *loyaltyRPC) handleCounterImport(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	userID, _, ok, reply := parseIDs(req, false)
	if !ok {
		return reply
	}
	existing, err := l.repo.ImportCounter(ctx, repository.CounterRef{UserID: userID, Name: req.Name}, req)
	if err != nil {
		return l.fail("loyalty counter.import", err)
	}
	if req.Apply && len(existing) < len(req.Entries) {
		l.counterChanged(userID, req.Name)
	}
	return loyaltyrpc.Reply{Found: true, Entries: existing}
}

func (l *loyaltyRPC) handleCounterRename(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	return l.changeCounter(ctx, req, true)
}

func (l *loyaltyRPC) handleCounterDelete(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	return l.changeCounter(ctx, req, false)
}

func (l *loyaltyRPC) changeCounter(ctx context.Context, req loyaltyrpc.Request, rename bool) loyaltyrpc.Reply {
	userID, _, ok, reply := parseIDs(req, true)
	if !ok {
		return reply
	}
	verb, keys := "delete", []string{req.Name}
	found, err := true, error(nil)
	if rename {
		verb, keys = "rename", append(keys, req.NewName)
		found, err = l.repo.CounterRename(ctx, repository.CounterRef{UserID: userID, Name: req.Name}, req.NewName)
	} else {
		err = l.repo.CounterDelete(ctx, repository.CounterRef{UserID: userID, Name: req.Name})
	}
	if err != nil {
		return l.fail("loyalty counter."+verb, err)
	}
	if found {
		l.counterChanged(userID, keys...)
	}
	return loyaltyrpc.Reply{Found: found}
}

func (l *loyaltyRPC) handleCounterEntryDelete(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	userID, viewerID, ok, reply := parseIDs(req, true)
	if !ok {
		return reply
	}
	target := repository.SetTarget{ViewerID: viewerID, Command: req.Command}
	found, err := l.repo.CounterEntryDelete(ctx, repository.CounterRef{UserID: userID, Name: req.Name}, target)
	if err == nil && found {
		l.counterChanged(userID, req.Name)
	}
	return l.foundReply("loyalty counter.entry.delete", found, err)
}

func (l *loyaltyRPC) handleCounterBoard(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	rows, err := l.repo.CounterBoard(ctx, req.Name, req.Limit)
	if err != nil {
		return l.fail("loyalty counter.board", err)
	}
	board := make([]loyaltyrpc.CounterRank, 0, len(rows))
	for _, row := range rows {
		board = append(board, loyaltyrpc.CounterRank{
			UserID: strconv.FormatUint(row.UserID, 10),
			Value:  row.Value,
		})
	}
	return loyaltyrpc.Reply{Board: board, Found: true}
}

func (l *loyaltyRPC) handleCounterList(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	return l.counterRows(ctx, req, true, "loyalty counter.list", l.repo.CountersList)
}

func (l *loyaltyRPC) counterRows(ctx context.Context, req loyaltyrpc.Request, allowBotNS bool, label string, list func(context.Context, uint64) ([]*ent.Counter, error)) loyaltyrpc.Reply {
	userID, _, ok, reply := parseIDs(req, allowBotNS)
	if !ok {
		return reply
	}
	rows, err := list(ctx, userID)
	if err != nil {
		return l.fail(label, err)
	}
	counters := make([]loyaltyrpc.Counter, 0, len(rows))
	for _, row := range rows {
		counters = append(counters, loyaltyrpc.Counter{Name: row.Name, Scope: row.Scope, Value: row.Value})
	}
	return loyaltyrpc.Reply{Counters: counters, Found: true}
}

func counterSetValue(req loyaltyrpc.Request) (int64, error) {
	value := req.Value
	if req.CounterValue != "" {
		parsed, err := strconv.ParseInt(req.CounterValue, 10, 64)
		if err != nil {
			return 0, repository.ErrInvalidInput
		}
		value = parsed
	}
	if value < 0 {
		return 0, repository.ErrInvalidInput
	}
	return value, nil
}
