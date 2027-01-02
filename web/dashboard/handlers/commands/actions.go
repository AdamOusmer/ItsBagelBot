// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

const (
	builtinRetries = 4
	cooldownClamp  = math.MaxUint32
)

func toUint(seconds float64) uint { return uint(math.Min(seconds, cooldownClamp)) }

type parsedCommand struct {
	input         services.CommandInput
	cooldown      float64
	userCooldown  float64
	allowedUserID string
	bumpCounter   string
}

func uniqueNames(values []string) []string {
	seen := map[string]bool{}
	names := make([]string, 0, len(values))
	for _, raw := range values {
		if a := validate.NormName(raw); a != "" && !seen[a] {
			seen[a] = true
			names = append(names, a)
		}
	}
	return names
}

func parseCommand(f forms.Form) parsedCommand {
	allowed := strings.TrimSpace(f.Text("allowed_user_id"))
	cooldown, userCooldown := f.Seconds("cooldown"), f.Seconds("user_cooldown")
	bump := validate.NormName(f.Text("bump_counter"))
	return parsedCommand{
		input: services.CommandInput{
			Name: validate.NormName(f.Text("name")), Aliases: uniqueNames(f.All("aliases")), Response: normalizeCommandResponse(responseText(f.Text("response"))),
			Perm: parsePerm(f.Text("perm"), string(catalog.PermEveryone)), Cooldown: toUint(cooldown), UserCooldown: toUint(userCooldown),
			AllowedUserID: allowed, StreamOnlineOnly: f.Checked("stream_online_only"), BumpCounter: bump,
		},
		cooldown: cooldown, userCooldown: userCooldown, allowedUserID: allowed, bumpCounter: bump,
	}
}

func parseRestoreUses(raw string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0
	}
	return max(n, 0)
}

type saveForm struct {
	cmd          parsedCommand
	isEdit       bool
	originalName string
	renamed      bool
}

func commandTarget(f forms.Form, name, suffix string) contract.CommandView {
	return contract.CommandView{Name: name, CommandID: commandGuard(f.Text("expected_id" + suffix)), Revision: commandGuard(f.Text("expected_rev" + suffix))}
}
func commandGuard(raw string) int {
	if raw == "" {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return -1
	}
	return value
}

func parseSaveForm(f forms.Form) saveForm {
	cmd := parseCommand(f)
	isEdit := f.Text("edit") == "1"
	original := validate.NormName(f.Text("original_name"))
	cmd.input.IsActive = f.Checked("is_active")
	if isEdit {
		target := commandTarget(f, original, "")
		cmd.input.ExpectedID, cmd.input.ExpectedRev = target.CommandID, target.Revision
	} else {
		cmd.input.RestoreUses = parseRestoreUses(f.Text("restore_uses"))
		cmd.input.Restore = f.Text("restore") == "1" || cmd.input.RestoreUses > 0
	}
	return saveForm{cmd: cmd, isEdit: isEdit, originalName: original, renamed: isEdit && original != "" && original != cmd.input.Name}
}

func (s saveForm) renameFrom() string {
	if s.renamed {
		return s.originalName
	}
	return ""
}

func (s saveForm) validation() fieldErrors {
	return validateCommand(commandFields{
		name: s.cmd.input.Name, aliases: s.cmd.input.Aliases, response: s.cmd.input.Response, cooldown: s.cmd.cooldown,
		userCooldown: s.cmd.userCooldown, allowedUserID: s.cmd.allowedUserID, bumpCounter: s.cmd.bumpCounter,
	})
}

func guardSave(c actionCtx, s saveForm) *web.Response {
	ctx := c.r.Context()
	var (
		existing            []contract.CommandView
		recipes             map[string]bool
		listErr, recipesErr error
		wg                  sync.WaitGroup
	)
	wg.Go(func() { existing, listErr = c.svc.ListCommands(ctx, c.uid) })
	wg.Go(func() { recipes, recipesErr = c.svc.AutomationTimeLeftNames(ctx, c.uid) })
	wg.Wait()
	if err := errors.Join(listErr, recipesErr); err != nil {
		c.svc.Log.Error("[commands] save-guard failed")
		if s.isEdit && !s.renamed {
			return nil
		}
		return forms.Fail(c.r, http.StatusServiceUnavailable, map[string]any{"ok": false, "code": "unavailable"})
	}
	conflict := conflictFor(saveIntent{name: s.cmd.input.Name, aliases: s.cmd.input.Aliases, isEdit: s.isEdit, originalName: s.originalName}, existing, recipes)
	if conflict == nil {
		return nil
	}
	return c.saveConflict(*conflict)
}

func (c actionCtx) saveConflict(conflict saveConflict) *web.Response {
	return forms.Fail(c.r, http.StatusConflict, map[string]any{
		"ok": false, "code": string(conflict.Code), "field": conflict.Code.field(), "conflict": conflict.Name,
	})
}

func (c actionCtx) saveFailure(s saveForm, err error) *web.Response {
	if rpc.CodeOf(err) != rpc.CodeConflict {
		return c.failed(err, "save")
	}
	if s.cmd.input.ExpectedID != 0 {
		return forms.Fail(c.r, http.StatusConflict, map[string]any{"ok": false, "code": "conflict"})
	}
	return c.saveConflict(saveConflict{Code: conflictNameTaken, Name: s.cmd.input.Name})
}

func saveCommand(c actionCtx) *web.Response {
	s := parseSaveForm(c.form)
	if errs := s.validation(); len(errs) > 0 {
		body := map[string]any{"ok": false, "errors": errs.Map(), "error": errs.First()}
		return forms.Fail(c.r, http.StatusBadRequest, actionerrors.TranslateBody(c.svc.Catalog, c.locale, body))
	}
	if blocked := guardSave(c, s); blocked != nil {
		return blocked
	}
	row, err := c.svc.UpsertCommand(c.r.Context(), c.uid, s.cmd.input, s.renameFrom())
	if err != nil {
		return c.saveFailure(s, err)
	}
	action, audit := "created", "command:create"
	if s.isEdit {
		action, audit = "updated", "command:update"
	}
	c.audit(audit, s.cmd.input.Name)
	data := map[string]any{"ok": true, "action": action, "name": s.cmd.input.Name, "restored": s.cmd.input.Restore, "command": commandView{commandRow: commandRow(row)}}
	if s.renamed {
		data["original"] = s.originalName
	}
	return forms.Ok(c.r, data)
}

func toggleCommand(c actionCtx) *web.Response {
	name := validate.NormName(c.form.Text("name"))
	active := c.form.Checked("is_active")
	row, err := c.svc.SetCommandActive(c.r.Context(), c.uid, commandTarget(c.form, name, ""), active)
	if rpc.CodeOf(err) == rpc.CodeNotFound {
		return forms.Fail(c.r, http.StatusNotFound, map[string]any{"ok": false, "code": "missing"})
	}
	if err != nil {
		return c.failed(err, "toggle")
	}
	c.audit("command:toggle", fmt.Sprintf("%s=%t", name, active))
	return silentUpdate(c, commandView{commandRow: commandRow(row)})
}

func deleteCommand(c actionCtx) *web.Response {
	name := c.form.Text("name")
	if err := c.svc.DeleteCommand(c.r.Context(), c.uid, commandTarget(c.form, name, "")); err != nil {
		return c.failed(err, "delete")
	}
	c.audit("command:delete", name)
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "deleted", "name": name})
}

func bulkCommands(c actionCtx) *web.Response {
	op, names := bulkOp(c.form.Text("op")), uniqueNames(c.form.All("name"))
	if !validBulk(op, names) {
		return c.refuse(http.StatusBadRequest, "Invalid input.")
	}
	results, err := runBulk(c, op, names)
	if err != nil {
		return c.failed(err, "bulk")
	}
	c.audit("command:bulk_"+string(op), strings.Join(names, ","))
	return forms.Ok(c.r, map[string]any{"ok": true, "op": string(op), "results": results})
}

type builtinChange func(row *contract.ModuleView) (enabled bool, partial map[string]any)

func patchedRow(def catalog.BuiltinCommand, enabled bool, config map[string]string, partial map[string]any) (contract.ModuleView, error) {
	merged := make(map[string]any, len(config)+len(partial))
	for key, value := range config {
		merged[key] = value
	}
	for key, value := range partial {
		merged[key] = value
	}
	raw, err := codec.Marshal(merged)
	return contract.ModuleView{Name: def.ID, IsEnabled: enabled, Configs: raw}, err
}

func patchBuiltin(c actionCtx, def catalog.BuiltinCommand, change builtinChange) (commandView, error) {
	ctx := c.r.Context()
	for range builtinRetries {
		rows, err := c.svc.ListModulesForEditing(ctx, c.uid)
		if err != nil {
			return commandView{}, err
		}
		row := services.ModuleRow(rows, def.ID)
		config, revision := services.ModuleEditState(row)
		enabled, partial := change(row)
		result, err := c.svc.PatchModule(ctx, services.ModulePatch{UserID: c.uid, Name: def.ID, IsEnabled: enabled, Partial: partial, ExpectedRev: &revision})
		if err != nil {
			return commandView{}, err
		}
		if result.Conflict {
			continue
		}
		updated, err := patchedRow(def, enabled, config, partial)
		updated.Revision = result.Rev
		return builtinView(def, &updated), err
	}
	return commandView{}, fmt.Errorf("built-in command %s changed during save", def.ID)
}

func hasEditableReply(def catalog.BuiltinCommand) bool {
	return def.Editable && def.ReplyKey != ""
}

func (c actionCtx) premiumBlocked(def catalog.BuiltinCommand, active bool) bool {
	return def.Premium && active && !gate.AccountPremium(c.r.Context(), c.svc, c.uid)
}

func currentEnabled(def catalog.BuiltinCommand, row *contract.ModuleView) bool {
	if row == nil {
		return def.DefaultActive
	}
	return row.IsEnabled
}

func silentUpdate(c actionCtx, view commandView) *web.Response {
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "updated", "name": view.Name, "command": view, "silent": true})
}

func toggleBuiltin(c actionCtx) *web.Response {
	name := validate.NormName(c.form.Text("name"))
	def, ok := catalog.Builtin(name)
	if !ok {
		return c.refuse(http.StatusBadRequest, "Unknown built-in command.")
	}
	active := c.form.Checked("is_active")
	if c.premiumBlocked(def, active) {
		return c.refuse(http.StatusForbidden, "Premium only.")
	}
	view, err := patchBuiltin(c, def, func(*contract.ModuleView) (bool, map[string]any) { return active, map[string]any{} })
	if err != nil {
		return c.failed(err, "toggleBuiltin")
	}
	c.audit("command:builtin_toggle", fmt.Sprintf("%s=%t", name, active))
	return silentUpdate(c, view)
}

func saveBuiltinReply(c actionCtx) *web.Response {
	name := validate.NormName(c.form.Text("name"))
	def, ok := catalog.Builtin(name)
	if !ok || !hasEditableReply(def) {
		return c.refuse(http.StatusBadRequest, "This command has no editable reply.")
	}
	reply := strings.TrimSpace(c.form.Text("reply"))
	if importer.UTF16Len(reply) > responseMax {
		return c.refuse(http.StatusBadRequest, fmt.Sprintf("Reply is too long (max %d).", responseMax))
	}
	view, err := patchBuiltin(c, def, func(row *contract.ModuleView) (bool, map[string]any) {
		return currentEnabled(def, row), map[string]any{def.ReplyKey: reply}
	})
	if err != nil {
		return c.failed(err, "saveBuiltinReply")
	}
	c.audit("command:builtin_reply", name)
	return silentUpdate(c, view)
}

func saveBuiltinAccess(c actionCtx) *web.Response {
	name := validate.NormName(c.form.Text("name"))
	def, ok := catalog.Builtin(name)
	perm := parsePerm(c.form.Text("perm"), "")
	if !ok || perm == "" {
		return c.refuse(http.StatusBadRequest, "Invalid built-in command or access level.")
	}
	view, err := patchBuiltin(c, def, func(row *contract.ModuleView) (bool, map[string]any) {
		return currentEnabled(def, row), map[string]any{"permission": perm}
	})
	if err != nil {
		return c.failed(err, "saveBuiltinAccess")
	}
	c.audit("command:builtin_access", name+"="+perm)
	return silentUpdate(c, view)
}
