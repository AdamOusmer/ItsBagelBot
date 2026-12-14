// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"ItsBagelBot/app/db/modules/ent"
	entautomation "ItsBagelBot/app/db/modules/ent/automation"
	"ItsBagelBot/app/db/modules/ent/commandcursor"
	"ItsBagelBot/app/db/modules/ent/modules"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"

	"entgo.io/ent/dialect/sql"
)

type commandDecision struct {
	AccountCreatedAt int64
	Delivered        bool
	Digest           [32]byte
	Rejected         rpc.Code
	Issues           []automation.Issue
	AutomationID     string
	Module           string
}

type commandTransition struct {
	user    uint64
	request commandsrpc.ModuleMove
	digest  [32]byte
}

func (a *Automations) MoveCommand(ctx context.Context, req commandsrpc.ModuleMove, userID uint64) (commandsrpc.MoveReply, error) {
	if req.Position <= 0 || userID == 0 {
		return commandsrpc.MoveReply{}, errors.New("invalid move identity")
	}
	body, err := codec.Marshal(req.Change)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	step := commandTransition{userID, req, sha256.Sum256(body)}
	outcome, err := step.resolve(ctx, a)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	if outcome.Module != "" && a.modules != nil {
		a.modules.evict(userID)
	}
	return step.deliver(ctx, a, outcome)
}

func (s commandTransition) resolve(ctx context.Context, a *Automations) (commandDecision, error) {
	failure, err := s.authorize(ctx, a.modules)
	if err != nil {
		return commandDecision{}, err
	}
	if failure.Rejected != rpc.CodeOK && s.request.AccountCreatedAt != 0 {
		return failure, nil
	}
	outcome, err := s.commit(ctx, a, failure)
	if rejection, ok := moveRefusal(err); ok {
		return s.commit(ctx, a, rejection)
	}
	return outcome, err
}

func (s commandTransition) authorize(ctx context.Context, modules *Modules) (commandDecision, error) {
	if modules == nil {
		return commandDecision{}, nil
	}
	err := modules.validateCapturedAccount(ctx, s.user, s.request.AccountCreatedAt)
	if errors.Is(err, errStaleAccount) {
		return commandDecision{Rejected: rpc.CodeConflict}, nil
	}
	return commandDecision{}, err
}

func moveRefusal(err error) (commandDecision, bool) {
	var rejected *AutomationRefusal
	switch {
	case errors.As(err, &rejected):
		if !permanentMoveRefusal(rejected.Code) {
			return commandDecision{}, false
		}
		return commandDecision{Rejected: rejected.Code, Issues: rejected.Issues}, true
	case errors.Is(err, ErrRevisionConflict), ent.IsConstraintError(err):
		return commandDecision{Rejected: rpc.CodeConflict}, true
	case errors.Is(err, ErrAutomationNotFound):
		return commandDecision{Rejected: rpc.CodeNotFound}, true
	}
	return commandDecision{}, false
}

func permanentMoveRefusal(code rpc.Code) bool {
	switch code {
	case rpc.CodeInvalid, rpc.CodeConflict, rpc.CodeNotFound, rpc.CodeForbidden:
		return true
	default:
		return false
	}
}

func (s commandTransition) commit(ctx context.Context, a *Automations, failure commandDecision) (commandDecision, error) {
	var result commandDecision
	err := db.WithExec(ctx, func(ctx context.Context) error {
		return a.commitRecipes(ctx, s.user, func(tx *ent.Tx) error {
			var err error
			result, err = s.decide(ctx, tx, failure)
			return err
		})
	})
	return result, err
}

func (s commandTransition) decide(ctx context.Context, tx *ent.Tx, out commandDecision) (commandDecision, error) {
	cursor, err := lockCommandCursor(ctx, tx, s.user)
	if err != nil {
		return out, err
	}
	if cursor.RetiredThrough > 0 && s.request.AccountCreatedAt <= cursor.RetiredThrough {
		return commandDecision{Rejected: rpc.CodeConflict}, nil
	}

	if cursor.Position >= s.request.Position {
		return s.replay(cursor)
	}
	if out.Rejected == rpc.CodeOK {
		out, err = s.apply(ctx, tx)
		if err != nil {
			return out, err
		}
	}
	out.AccountCreatedAt = s.request.AccountCreatedAt
	out.Digest = s.digest
	raw, err := codec.Marshal(out)
	if err != nil {
		return out, err
	}
	return out, tx.CommandCursor.UpdateOneID(s.user).SetPosition(s.request.Position).SetOutcome(raw).Exec(ctx)
}

func (s commandTransition) replay(cursor *ent.CommandCursor) (commandDecision, error) {
	var out commandDecision
	if err := codec.Unmarshal(cursor.Outcome, &out); err != nil {
		return out, err
	}
	if out.AccountCreatedAt != s.request.AccountCreatedAt {
		return out, errors.New("move account mismatch")
	}
	if cursor.Position != s.request.Position || out.Digest != s.digest {
		return out, errors.New("move cursor mismatch")
	}
	return out, nil
}

func (s commandTransition) apply(ctx context.Context, tx *ent.Tx) (commandDecision, error) {
	change := s.request.Change
	switch {
	case change.Alert != "":
		return s.changeAlert(ctx, tx)
	case change.FromCommand:
		return s.createRecipe(ctx, tx)
	default:
		return s.removeRecipe(ctx, tx)
	}
}

func (s commandTransition) changeAlert(ctx context.Context, tx *ent.Tx) (commandDecision, error) {
	c := s.request.Change
	if !automation.IsAlertEnableKey(c.Alert) {
		return commandDecision{}, &AutomationRefusal{Code: rpc.CodeInvalid}
	}
	var err error
	if c.FromCommand {
		_, err = writeAlertLine(ctx, tx, s.user, AlertDowngrade{EnableKey: c.Alert, Enabled: c.Enabled, Message: c.Message, ExpectedModuleRev: &c.ModuleRevision})
	} else {
		_, err = turnAlertOff(ctx, tx, s.user, AlertUpgrade{EnableKey: c.Alert, ExpectedModuleRev: &c.ModuleRevision})
	}
	return commandDecision{Module: automation.AlertsModuleName}, err
}

func (s commandTransition) createRecipe(ctx context.Context, tx *ent.Tx) (commandDecision, error) {
	c := s.request.Change
	input := AutomationInput{Name: strings.TrimSpace(c.Name), Definition: c.Definition, Enabled: c.Enabled, Preview: c.Preview}
	def, issues := parseAutomationInput(input)
	if len(issues) > 0 {
		return commandDecision{}, &AutomationRefusal{Code: rpc.CodeInvalid, Issues: issues}
	}
	row, err := writeAutomation(ctx, tx, automationDraft{userID: s.user, in: input, def: def})
	if err != nil {
		return commandDecision{}, mapAutomationConstraint(err)
	}
	result := commandDecision{AutomationID: row.ID}
	if !c.Enabled {
		return result, nil
	}
	result.Module = "automations"
	repo := &Modules{client: tx.Client()}
	patch, _, err := repo.persistPatch(ctx, s.user, result.Module, true, nil, nil, nil)
	if patch.Conflict {
		return result, ErrRevisionConflict
	}
	return result, err
}

func (s commandTransition) removeRecipe(ctx context.Context, tx *ent.Tx) (commandDecision, error) {
	c := s.request.Change
	row, err := loadOwnedAutomation(ctx, tx, s.user, AutomationInput{ID: c.AutomationID, ExpectedRevision: &c.Revision})
	if err != nil {
		return commandDecision{}, err
	}
	deleted, err := tx.Automation.Delete().Where(entautomation.ID(row.ID), entautomation.Revision(row.Revision)).Exec(ctx)
	if err != nil {
		return commandDecision{}, err
	}
	if deleted != 1 {
		return commandDecision{}, ErrRevisionConflict
	}
	return commandDecision{AutomationID: row.ID}, nil
}

func (s commandTransition) deliver(ctx context.Context, a *Automations, out commandDecision) (commandsrpc.MoveReply, error) {
	result, err := s.notify(ctx, a, out)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	if !result.Applied || out.Delivered {
		return result, nil
	}
	out.Delivered = true
	raw, err := codec.Marshal(out)
	if err != nil {
		return commandsrpc.MoveReply{}, err
	}
	mark := a.client.CommandCursor.Update().Where(commandcursor.IDEQ(s.user), commandcursor.PositionEQ(s.request.Position)).SetOutcome(raw)
	if err := db.WithExec(ctx, mark.Exec); err != nil {
		return commandsrpc.MoveReply{}, err
	}
	return result, nil
}

func (s commandTransition) notify(ctx context.Context, a *Automations, out commandDecision) (commandsrpc.MoveReply, error) {
	result := commandsrpc.MoveReply{Position: s.request.Position, Applied: out.Rejected == rpc.CodeOK, Rejected: out.Rejected, Issues: out.Issues}
	if !result.Applied {
		return result, nil
	}
	if out.AutomationID != "" {
		row, _, err := a.Get(ctx, s.user, out.AutomationID)
		if err != nil {
			return result, err
		}
		result.Automation = row
		if err := s.notifyRecipe(ctx, a.pub, out, result.Automation); err != nil {
			return result, err
		}
	}
	return s.notifyModule(ctx, a, out, result)
}

func (s commandTransition) notifyModule(ctx context.Context, a *Automations, out commandDecision, result commandsrpc.MoveReply) (commandsrpc.MoveReply, error) {
	if out.Module == "" {
		return result, nil
	}
	row, err := db.WithQuery(ctx, a.client.Modules.Query().Where(modules.UserIDEQ(s.user), modules.NameEQ(out.Module)).Only)
	if ent.IsNotFound(err) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	result.Module = &ModuleView{Name: row.Name, Revision: row.Revision, Configs: row.Configs, IsEnabled: row.IsEnabled}
	if out.Delivered {
		return result, nil
	}
	return result, s.publish(ctx, a.pub, data.SubjectModuleChanged, persistedModuleEvent(row))
}

func (s commandTransition) notifyRecipe(ctx context.Context, pub bus.Publisher, out commandDecision, row *automation.Automation) error {
	if out.Delivered {
		return nil
	}
	event := data.AutomationChangedDTO{UserID: s.user, ID: out.AutomationID, Deleted: row == nil, Automation: row}
	return s.publish(ctx, pub, data.SubjectAutomationChanged, event)
}

func (s commandTransition) publish(ctx context.Context, pub bus.Publisher, subject string, event any) error {
	payload, err := codec.Marshal(event)
	if err != nil {
		return err
	}
	id := fmt.Sprintf("command-move:%d:%d:%s", s.user, s.request.Position, subject)
	return bus.PublishConfirmed(ctx, pub, bus.Publication{Subject: subject, ID: id, Payload: payload})
}

func lockCommandCursor(ctx context.Context, tx *ent.Tx, id uint64) (*ent.CommandCursor, error) {
	err := tx.CommandCursor.Create().SetID(id).SetPosition(0).SetOutcome([]byte("{}")).OnConflict(sql.DoNothing()).Exec(ctx)
	if err := entutil.IgnoreSkippedInsert(err); err != nil {
		return nil, err
	}
	return tx.CommandCursor.Query().Where(commandcursor.IDEQ(id), entutil.ForUpdate).Only(ctx)
}

func (r *Modules) retireCommandMoves(ctx context.Context, id uint64, epoch int64) error {
	return db.WithExec(ctx, func(ctx context.Context) error {
		return db.WithTx(ctx, r.client, func(tx *ent.Tx) error {
			cursor, err := lockCommandCursor(ctx, tx, id)
			if err != nil {
				return err
			}
			if cursor.RetiredThrough >= epoch {
				return nil
			}
			return tx.CommandCursor.UpdateOneID(id).SetRetiredThrough(epoch).Exec(ctx)
		})
	})
}
