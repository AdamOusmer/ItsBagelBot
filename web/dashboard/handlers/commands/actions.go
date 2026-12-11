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
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/forms"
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

func parseAliases(f forms.Form) []string {
	seen := map[string]bool{}
	aliases := []string{}
	for _, raw := range f.All("aliases") {
		if a := normName(raw); a != "" && !seen[a] {
			seen[a] = true
			aliases = append(aliases, a)
		}
	}
	return aliases
}

func parseCommand(f forms.Form) parsedCommand {
	allowed := strings.TrimSpace(f.Text("allowed_user_id"))
	cooldown, userCooldown := f.Seconds("cooldown"), f.Seconds("user_cooldown")
	bump := normName(f.Text("bump_counter"))
	return parsedCommand{
		input: services.CommandInput{
			Name: normName(f.Text("name")), Aliases: parseAliases(f), Response: normalizeCommandResponse(responseText(f.Text("response"))),
			Perm: parsePerm(f.Text("perm"), string(catalog.PermEveryone)), Cooldown: toUint(cooldown), UserCooldown: toUint(userCooldown),
			AllowedUserID: allowed, StreamOnlineOnly: f.Checked("stream_online_only"), BumpCounter: bump,
		},
		cooldown: cooldown, userCooldown: userCooldown, allowedUserID: allowed, bumpCounter: bump,
	}
}

func parseRestoreUses(raw string) int64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || !isFinite(n) {
		return 0
	}
	n = math.Floor(n)
	if isSafePositive(n) {
		return int64(n)
	}
	return 0
}

func isFinite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }

func isSafePositive(n float64) bool { return n > 0 && n <= kit.MaxSafeInteger }

type saveForm struct {
	cmd          parsedCommand
	isEdit       bool
	originalName string
	renamed      bool
}

func parseSaveForm(f forms.Form) saveForm {
	cmd := parseCommand(f)
	isEdit := f.Text("edit") == "1"
	original := normName(f.Text("original_name"))
	cmd.input.IsActive = f.Checked("is_active")
	if !isEdit {
		cmd.input.RestoreUses = parseRestoreUses(f.Text("restore_uses"))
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

func nonNil(rows []contract.CommandView) []contract.CommandView {
	if rows == nil {
		return []contract.CommandView{}
	}
	return rows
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
	wg.Go(func() { recipes, recipesErr = recipeTimeLeftNames(ctx, c.uid) })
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
	return forms.Fail(c.r, http.StatusConflict, map[string]any{
		"ok": false, "code": string(conflict.Code), "field": conflict.Code.field(), "conflict": conflict.Name,
	})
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
	res, err := c.svc.UpsertCommand(c.r.Context(), c.uid, s.cmd.input, s.renameFrom())
	if err != nil {
		return c.failed(err, "save")
	}
	action, audit := "created", "command:create"
	if s.isEdit {
		action, audit = "updated", "command:update"
	}
	c.audit(audit, s.cmd.input.Name)
	data := map[string]any{"ok": true, "action": action, "name": s.cmd.input.Name, "restored": res.Restored, "commands": nonNil(res.Commands)}
	if s.renamed {
		data["original"] = s.originalName
	}
	return forms.Ok(c.r, data)
}

func toggleCommand(c actionCtx) *web.Response {
	cmd := parseCommand(c.form)
	cmd.input.IsActive = c.form.Checked("is_active")
	res, err := c.svc.UpsertCommand(c.r.Context(), c.uid, cmd.input, "")
	if err != nil {
		return c.failed(err, "toggle")
	}
	c.audit("command:toggle", fmt.Sprintf("%s=%t", cmd.input.Name, cmd.input.IsActive))
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "updated", "name": cmd.input.Name, "commands": nonNil(res.Commands), "silent": true})
}

func deleteCommand(c actionCtx) *web.Response {
	name := c.form.Text("name")
	commands, err := c.svc.DeleteCommand(c.r.Context(), c.uid, name)
	if err != nil {
		return c.failed(err, "delete")
	}
	c.audit("command:delete", name)
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "deleted", "name": name, "commands": nonNil(commands)})
}

func bulkNames(f forms.Form) []string {
	seen := map[string]bool{}
	names := []string{}
	for _, raw := range f.All("name") {
		if n := normName(raw); n != "" && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	return names
}

func bulkCommands(c actionCtx) *web.Response {
	op, names := bulkOp(c.form.Text("op")), bulkNames(c.form)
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
		row := ModuleRow(rows, def.ID)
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

func builtinDone(c actionCtx, name string, view commandView) *web.Response {
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "updated", "name": name, "commands": []commandView{view}, "silent": true})
}

func toggleBuiltin(c actionCtx) *web.Response {
	name := normName(c.form.Text("name"))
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
	return builtinDone(c, name, view)
}

func saveBuiltinReply(c actionCtx) *web.Response {
	name := normName(c.form.Text("name"))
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
	return builtinDone(c, name, view)
}

func saveBuiltinAccess(c actionCtx) *web.Response {
	name := normName(c.form.Text("name"))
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
	return builtinDone(c, name, view)
}
