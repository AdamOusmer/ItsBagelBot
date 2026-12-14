// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"math"
	"strconv"
	"sync"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commandmove"
	"ItsBagelBot/app/db/commands/ent/commandpublication"
	"ItsBagelBot/app/db/commands/ent/commands"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
	"go.uber.org/zap"
)

const moveLease = 8 * time.Second

var invalidMovePayload = errors.New("invalid command move payload")

type MoveCall func(context.Context, commandsrpc.ModuleMove) (commandsrpc.MoveReply, error)

type pendingMove struct {
	AccountCreatedAt int64
	Change           commandsrpc.ModuleChange
	WaitFor          int
}

func (r *Commands) movesEnabled() bool {
	r.deliveryMu.Lock()
	defer r.deliveryMu.Unlock()
	return r.moveCall != nil && !r.deliveryStopped
}

func (r *Commands) Move(ctx context.Context, id uint64, spec CommandSpec, change commandsrpc.ModuleChange) (commandsrpc.MoveReply, error) {
	if !r.movesEnabled() {
		return commandsrpc.MoveReply{}, errors.New("module move unavailable")
	}
	spec.normalize()
	if err := validateMove(id, spec, change); err != nil {
		return commandsrpc.MoveReply{}, err
	}
	epoch, err := r.account(ctx, id)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	spec.accountCreatedAt = epoch
	unlock, err := r.editOrder.acquire(ctx, id, true)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	defer unlock()
	move, err := db.WithQuery(ctx, func(ctx context.Context) (*ent.CommandMove, error) {
		return withCommandTx(ctx, r.client, id, func(tx *ent.Tx) (*ent.CommandMove, error) {
			return reserveCommand(ctx, tx, id, moveInput{spec, change})
		})
	})
	if ent.IsConstraintError(err) {
		return commandsrpc.MoveReply{}, ErrCommandConflict
	}
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	r.Invalidate(id)
	return r.resumeMove(ctx, move)
}

func validateMove(id uint64, spec CommandSpec, change commandsrpc.ModuleChange) error {
	if err := validate.UserID(id); err != nil {
		return err
	}
	if change.FromCommand {
		if spec.ExpectedID < 1 || spec.ExpectedRev < 1 {
			return ErrCommandConflict
		}
		return validate.CommandName(spec.Name)
	}
	if !hasModuleSource(change) {
		return ErrCommandConflict
	}
	return spec.validate()
}

func hasModuleSource(change commandsrpc.ModuleChange) bool {
	guardedRecipe := change.AutomationID != "" && change.Revision > 0
	return change.Alert != "" || guardedRecipe
}

type moveInput struct {
	spec   CommandSpec
	change commandsrpc.ModuleChange
}

func reserveCommand(ctx context.Context, tx *ent.Tx, id uint64, in moveInput) (*ent.CommandMove, error) {
	row, err := in.reserve(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	payload := pendingMove{AccountCreatedAt: in.spec.accountCreatedAt, Change: in.change}
	active := in.change.Enabled
	if in.change.FromCommand {
		active = row.IsActive
		row, err = payload.disable(ctx, tx, row)
		if err != nil {
			return nil, err
		}
	}
	body, err := codec.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return tx.CommandMove.Create().SetLeaseUntil(time.Now().Add(moveLease).UnixNano()).SetCommandID(row.ID).SetUserID(id).SetRevision(row.Revision).SetActive(active).SetPayload(body).Save(ctx)
}

func (p *pendingMove) disable(ctx context.Context, tx *ent.Tx, row *ent.Commands) (*ent.Commands, error) {
	updated, err := tx.Commands.UpdateOneID(row.ID).SetAccountCreatedAt(p.AccountCreatedAt).SetMoving(true).SetIsActive(false).AddRevision(1).Save(ctx)
	if err != nil {
		return nil, err
	}
	p.WaitFor, err = storeChange(ctx, tx, commandState(updated))
	return updated, err
}

func (in moveInput) reserve(ctx context.Context, tx *ent.Tx, id uint64) (*ent.Commands, error) {
	spec := in.spec
	if in.change.FromCommand {
		target := CommandTarget{Name: spec.Name, ExpectedID: spec.ExpectedID, ExpectedRev: spec.ExpectedRev}
		row, err := tx.Commands.Query().Where(target.match(id), accountMatch(spec.accountCreatedAt), entutil.ForUpdate).Only(ctx)
		if ent.IsNotFound(err) {
			return nil, ErrCommandConflict
		}
		return row, err
	}
	mark, err := tx.CommandWatermark.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if mark.RetiredThrough > 0 && spec.accountCreatedAt <= mark.RetiredThrough {
		return nil, ErrCommandConflict
	}
	create := tx.Commands.Create().SetUserID(id).SetName(spec.Name).SetMoving(true)
	spec.IsActive = false
	applyEdit(create.Mutation(), spec.dto(id))
	return create.Save(ctx)
}

func (p pendingMove) valid() bool {
	if p.AccountCreatedAt < 0 {
		return false
	}
	if p.Change.FromCommand {
		return p.WaitFor > 0
	}
	return p.WaitFor == 0 && hasModuleSource(p.Change)
}

func (r *Commands) resumeMove(ctx context.Context, move *ent.CommandMove) (commandsrpc.MoveReply, error) {
	var pending pendingMove
	if err := codec.Unmarshal(move.Payload, &pending); err != nil {
		return commandsrpc.MoveReply{}, errors.Join(invalidMovePayload, err)
	}
	if !pending.valid() {
		return commandsrpc.MoveReply{}, invalidMovePayload
	}
	result, err := r.requestDecision(ctx, move, pending)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	finished, err := r.finishMove(finishCtx, move, pending.Change.FromCommand == result.Applied)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	if result.Applied && finished.changed {
		r.countMove(pending.Change.FromCommand)
	}
	result.Command = finished.view
	r.Invalidate(move.UserID)
	r.dispatchChanges(finishCtx)
	return result, nil
}

func (r *Commands) requestDecision(ctx context.Context, move *ent.CommandMove, pending pendingMove) (commandsrpc.MoveReply, error) {
	err := r.readyToMove(ctx, pending.WaitFor)
	if errors.Is(err, invalidPublication) {
		return commandsrpc.MoveReply{Position: move.ID, Rejected: rpc.CodeInvalid}, nil
	}
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	request := commandsrpc.ModuleMove{AccountCreatedAt: pending.AccountCreatedAt, UserID: strconv.FormatUint(move.UserID, 10), Position: move.ID, Change: pending.Change}
	result, err := r.moveCall(ctx, request)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	if result.Position != move.ID || !decided(result) {
		return commandsrpc.MoveReply{}, errors.New("unconfirmed module move")
	}
	return result, nil
}

func decided(result commandsrpc.MoveReply) bool {
	if result.Code != rpc.CodeOK || result.Error != "" {
		return false
	}
	switch result.Rejected {
	case rpc.CodeOK:
		return result.Applied
	case rpc.CodeInvalid, rpc.CodeConflict, rpc.CodeNotFound, rpc.CodeForbidden:
		return !result.Applied
	default:
		return false
	}
}

func (r *Commands) countMove(fromCommand bool) {
	if fromCommand {
		r.analytics.Add(catalog.CustomCommands, 1, "deleted")
		return
	}
	r.analytics.Count(catalog.CustomCommands, "created")
}

func (r *Commands) readyToMove(ctx context.Context, waitFor int) error {
	if waitFor == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	check := time.NewTicker(25 * time.Millisecond)
	defer check.Stop()
	for {
		ready, err := r.checkDeactivation(ctx, waitFor)
		if ready || err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-check.C:
		}
	}
}

func (r *Commands) checkDeactivation(ctx context.Context, id int) (bool, error) {
	row, err := db.WithQuery(ctx, r.client.CommandPublication.Query().Where(commandpublication.IDEQ(id)).Only)
	switch {
	case ent.IsNotFound(err):
		return true, nil
	case err != nil:
		return false, err
	case row.LeaseUntil == math.MaxInt64:
		return false, invalidPublication
	case row.LeaseUntil <= time.Now().UnixNano() && r.beginDrain():
		defer r.deliveryGate.Release(1)
		_, err = r.publishChanges(ctx, id)
	}
	return false, err
}

type moveCompletion struct {
	view    *CommandView
	changed bool
}

func (r *Commands) finishMove(ctx context.Context, move *ent.CommandMove, remove bool) (moveCompletion, error) {
	return db.WithQuery(ctx, func(ctx context.Context) (moveCompletion, error) {
		return withCommandTx(ctx, r.client, move.UserID, func(tx *ent.Tx) (moveCompletion, error) {
			removed, err := tx.CommandMove.Delete().Where(commandmove.IDEQ(move.ID)).Exec(ctx)
			if err != nil {
				return moveCompletion{}, err
			}
			if removed == 0 {
				return completedMove(ctx, tx, move)
			}
			return finishReservation(ctx, tx, move, remove)
		})
	})
}

func completedMove(ctx context.Context, tx *ent.Tx, move *ent.CommandMove) (moveCompletion, error) {
	row, err := tx.Commands.Query().Where(commands.IDEQ(move.CommandID), commands.UserIDEQ(move.UserID), commands.MovingEQ(false)).Only(ctx)
	if ent.IsNotFound(err) {
		return moveCompletion{}, nil
	}
	if err != nil {
		return moveCompletion{}, err
	}
	view := commandView(row)
	return moveCompletion{view: &view}, nil
}

func finishReservation(ctx context.Context, tx *ent.Tx, move *ent.CommandMove, remove bool) (moveCompletion, error) {
	row, err := tx.Commands.Query().Where(commands.UserIDEQ(move.UserID), commands.IDEQ(move.CommandID), commands.MovingEQ(true), commands.RevisionEQ(move.Revision), entutil.ForUpdate).Only(ctx)
	if err != nil {
		return moveCompletion{}, err
	}
	if remove {
		_, err = deleteRows(ctx, tx, []*ent.Commands{row})
		return moveCompletion{changed: true}, err
	}
	row, err = tx.Commands.UpdateOneID(row.ID).SetMoving(false).SetIsActive(move.Active).AddRevision(1).Save(ctx)
	if err != nil {
		return moveCompletion{}, err
	}
	view := commandView(row)
	return moveCompletion{view: &view, changed: true}, queueChange(ctx, tx, commandState(row))
}

func (r *Commands) retryMoves(ctx context.Context) {
	if !r.movesEnabled() {
		return
	}
	var workers sync.WaitGroup
	defer workers.Wait()
	slots := make(chan struct{}, max(2, db.QueryConcurrency()))
	after := 0
	for ctx.Err() == nil {
		rows, err := db.WithQuery(ctx, r.client.CommandMove.Query().Where(commandmove.IDGT(after), commandmove.LeaseUntilLTE(time.Now().UnixNano())).Order(ent.Asc(commandmove.FieldID)).Limit(flushMaxSize).All)
		if err != nil {
			r.log.Warn("pending command move scan failed", zap.Error(err))
			return
		}
		for _, move := range rows {
			select {
			case <-ctx.Done():
				return
			case slots <- struct{}{}:
			}
			after = move.ID
			workers.Go(func() {
				defer func() { <-slots }()
				r.retryMove(ctx, move)
			})
		}
		if len(rows) < flushMaxSize {
			return
		}
	}
}

func (r *Commands) retryMove(ctx context.Context, move *ent.CommandMove) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	unlock, err := r.editOrder.acquire(ctx, move.UserID, true)
	if err != nil {
		return
	}
	defer unlock()
	if !r.claimMove(ctx, move) {
		return
	}
	_, err = r.resumeMove(ctx, move)
	if errors.Is(err, invalidMovePayload) {
		r.quarantineMove(ctx, move, err)
		return
	}
	if err != nil {
		r.log.Warn("command move pending", zap.Int("move", move.ID), zap.Error(err))
	}
}

func (r *Commands) quarantineMove(ctx context.Context, move *ent.CommandMove, cause error) {
	update := r.client.CommandMove.Update().Where(commandmove.IDEQ(move.ID), commandmove.LeaseUntilEQ(move.LeaseUntil)).SetLeaseUntil(math.MaxInt64)
	n, err := db.WithQuery(ctx, update.Save)
	if err != nil {
		r.log.Warn("command move quarantine failed", zap.Int("move", move.ID), zap.Error(err))
		return
	}
	if n != 0 {
		r.log.Error("quarantined invalid command move", zap.Int("move", move.ID), zap.Error(cause))
	}
}

func (r *Commands) claimMove(ctx context.Context, move *ent.CommandMove) bool {
	now := time.Now()
	move.LeaseUntil = now.Add(moveLease).UnixNano()
	claimed, err := db.WithQuery(ctx, r.client.CommandMove.Update().Where(commandmove.IDEQ(move.ID), commandmove.LeaseUntilLTE(now.UnixNano())).SetLeaseUntil(move.LeaseUntil).Save)
	if err != nil {
		r.log.Warn("command move lease failed", zap.Int("move", move.ID), zap.Error(err))
	}
	return err == nil && claimed == 1
}
