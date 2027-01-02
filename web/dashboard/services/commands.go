// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	projectorrpc "ItsBagelBot/internal/domain/rpc/projector"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/swr"
	"ItsBagelBot/web/dashboard/platform/edgepurge"
)

const (
	unsyncedTTL             = 5 * time.Second
	projectorReplaceTimeout = 2 * time.Second
)

var (
	commandsKey = fabric.Key[[]contract.CommandView]{Prefix: string(fabric.FamilyCommands), Policy: fabric.PolicyProjected}
	modulesKey  = fabric.Key[[]contract.ModuleView]{Prefix: string(fabric.FamilyModules), Policy: fabric.PolicyProjected}
)

func newEdgePurger(s *Services) *edgepurge.Purger {
	zone := edgepurge.Zone{ID: s.Config.EdgePurge.ZoneID, Token: s.Config.EdgePurge.Token}
	return edgepurge.New(s.accountUsername, zone, s.Log)
}

type CommandInput struct {
	ExpectedID       int
	ExpectedRev      int
	Name             string
	Aliases          []string
	Response         string
	IsActive         bool
	StreamOnlineOnly bool
	Perm             string
	Cooldown         uint
	UserCooldown     uint
	AllowedUserID    string
	BumpCounter      string
	Restore          bool
	RestoreUses      int64
}

type ModuleWrite struct {
	Modules []contract.ModuleView
	Synced  bool
}

type ModulePatch struct {
	configOnly  bool
	UserID      string
	Name        string
	IsEnabled   bool
	Partial     map[string]any
	ExpectedRev *int
}

type ModulePatchResult struct {
	Rev      int
	Conflict bool
	Synced   bool
	Modules  []contract.ModuleView
}

type ModuleBlob struct {
	Enabled bool
	Configs map[string]any
}

func (s *Services) projectedCommands(ctx context.Context, userID twitchID) ([]contract.CommandView, bool) {
	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return nil, false
	}
	rows, projected, err := s.Projection.GetCommandsPrimary(ctx, id)
	return rows, err == nil && projected
}

func (s *Services) projectedModules(ctx context.Context, userID twitchID) ([]contract.ModuleView, bool) {
	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return nil, false
	}
	byName, projected, err := s.Projection.GetModulesPrimary(ctx, id)
	if err != nil || !projected {
		return nil, false
	}
	rows := projection.ModuleList(byName)
	slices.SortFunc(rows, func(a, b contract.ModuleView) int { return strings.Compare(a.Name, b.Name) })
	return rows, true
}

func (s *Services) projectorSubject(kind, verb string) string {
	return s.Config.Subjects.Projector + "." + kind + "." + verb
}

func (s *Services) loadCommands(ctx context.Context, userID twitchID) ([]contract.CommandView, error) {
	if rows, ok := s.projectedCommands(ctx, userID); ok {
		return rows, nil
	}
	reply, err := rpc.Request[contract.CommandsReply](ctx, s.RPC, rpc.Call{Subject: s.projectorSubject("commands", "get"), Body: projectorrpc.DashboardRequest{UserID: userID}, Timeout: rpc.ReadTimeout})
	return reply.Commands, err
}

func (s *Services) ListCommands(ctx context.Context, userID twitchID) ([]contract.CommandView, error) {
	return fabric.Read(ctx, s.Fabric, commandsKey, userID, func(ctx context.Context) ([]contract.CommandView, error) {
		return s.loadCommands(ctx, userID)
	})
}

func (s *Services) ListModules(ctx context.Context, userID twitchID) ([]contract.ModuleView, error) {
	return fabric.Read(ctx, s.Fabric, modulesKey, userID, func(ctx context.Context) ([]contract.ModuleView, error) {
		if rows, ok := s.projectedModules(ctx, userID); ok {
			return rows, nil
		}
		reply, err := rpc.Request[contract.ModulesReply](ctx, s.RPC, rpc.Call{Subject: s.projectorSubject("modules", "get"), Body: projectorrpc.DashboardRequest{UserID: userID}, Timeout: rpc.ReadTimeout})
		return reply.Modules, err
	})
}

func (s *Services) ListModulesForEditing(ctx context.Context, userID twitchID) ([]contract.ModuleView, error) {
	reply, err := rpc.Request[modulesrpc.DashboardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Modules + ".list", Body: map[string]string{"user_id": userID}, Timeout: rpc.ReadTimeout})
	return reply.Modules, err
}

func (s *Services) replaceProjectedModules(ctx context.Context, userID string, rows []contract.ModuleView) ModuleWrite {
	reply, err := rpc.Request[contract.ModulesReply](ctx, s.RPC, rpc.Call{Subject: s.projectorSubject("modules", "replace"), Body: projectorrpc.DashboardRequest{UserID: userID, Modules: rows}, Timeout: projectorReplaceTimeout})
	// A delayed reply can predate another writer's invalidation. Refill from the primary.
	s.Fabric.Invalidate(modulesKey.For(userID))
	s.EdgePurger.SchedulePurgeChannel(context.WithoutCancel(ctx), userID)
	if err != nil {
		s.Log.Error("projector replace failed", zap.String("kind", "modules"), zap.Error(err))
		return ModuleWrite{Modules: rows}
	}
	return ModuleWrite{Modules: reply.Modules, Synced: true}
}

func (s *Services) watchLoyaltyToggle(ctx context.Context, userID, name string, enabled bool) func() {
	if name != catalog.ModLoyalty {
		return func() {}
	}
	rows, err := s.ListModules(ctx, userID)
	row := ModuleRow(rows, name)
	before := row != nil && row.IsEnabled
	return func() {
		if err != nil || before != enabled {
			s.EdgePurger.ScheduleLeaderboardPurge(context.WithoutCancel(ctx), userID)
		}
	}
}

func nonEmptyConfig(raw codec.RawMessage) codec.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) == 0 {
		return nil
	}
	return raw
}

type ModuleUpsert struct {
	UserID  string
	Name    string
	Enabled bool
	Configs codec.RawMessage
}

func (s *Services) UpsertModule(ctx context.Context, up ModuleUpsert) (ModuleWrite, error) {
	afterWrite := s.watchLoyaltyToggle(ctx, up.UserID, up.Name, up.Enabled)
	request := modulesrpc.DashboardRequest{UserID: up.UserID, Name: up.Name, IsEnabled: up.Enabled, Configs: nonEmptyConfig(up.Configs)}
	reply, err := rpc.Request[modulesrpc.DashboardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Modules + ".upsert", Body: request, Timeout: rpc.WriteTimeout})
	if err != nil {
		return ModuleWrite{}, err
	}
	afterWrite()
	return s.replaceProjectedModules(ctx, up.UserID, reply.Modules), nil
}

func (s *Services) PatchModule(ctx context.Context, p ModulePatch) (ModulePatchResult, error) {
	afterWrite := func() {}
	if !p.configOnly {
		afterWrite = s.watchLoyaltyToggle(ctx, p.UserID, p.Name, p.IsEnabled)
	}
	partial, err := codec.Marshal(p.Partial)
	if err != nil {
		return ModulePatchResult{}, err
	}
	request := modulesrpc.DashboardRequest{UserID: p.UserID, Name: p.Name, IsEnabled: p.IsEnabled, Configs: partial, ExpectedRev: p.ExpectedRev}
	reply, err := rpc.Request[modulesrpc.DashboardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Modules + ".patch", Body: request, Timeout: rpc.WriteTimeout})
	if err != nil {
		return ModulePatchResult{}, err
	}
	expected := 0
	if p.ExpectedRev != nil {
		expected = *p.ExpectedRev
	}
	if reply.Conflict {
		s.Fabric.Invalidate(modulesKey.For(p.UserID))
		rev := reply.Rev
		if rev == 0 {
			rev = expected
		}
		return ModulePatchResult{Rev: rev, Conflict: true}, nil
	}
	afterWrite()
	rev := reply.Rev
	if rev == 0 {
		rev = expected + 1
	}
	written := s.replaceProjectedModules(ctx, p.UserID, reply.Modules)
	return ModulePatchResult{Rev: rev, Synced: written.Synced, Modules: written.Modules}, nil
}

func (s *Services) PatchOrRefuse(ctx context.Context, patch ModulePatch) (ModulePatchResult, error) {
	result, err := s.PatchModule(ctx, patch)
	if result.Conflict {
		return result, rpc.Refusal("module settings changed", rpc.CodeConflict)
	}
	return result, err
}

func (s *Services) editModule(ctx context.Context, userID twitchID, name string, edit func([]contract.ModuleView) (ModulePatch, error)) error {
	rows, err := s.ListModulesForEditing(ctx, userID)
	if err != nil {
		return err
	}
	patch, err := edit(rows)
	if err != nil {
		return err
	}
	_, revision := ModuleEditState(ModuleRow(rows, name))
	patch.UserID, patch.Name, patch.ExpectedRev = userID, name, &revision
	_, err = s.PatchOrRefuse(ctx, patch)
	return err
}

func (s *Services) PatchModuleConfig(ctx context.Context, userID, name string, partial map[string]any) error {
	return s.EditModuleConfig(ctx, userID, name, func(codec.RawMessage) (map[string]any, error) { return partial, nil })
}

func (s *Services) EditModuleConfig(ctx context.Context, userID, name string, edit func(stored codec.RawMessage) (map[string]any, error)) error {
	return s.editModule(ctx, userID, name, func(rows []contract.ModuleView) (ModulePatch, error) {
		var stored contract.ModuleView
		if row := ModuleRow(rows, name); row != nil {
			stored = *row
		}
		partial, err := edit(stored.Configs)
		return ModulePatch{IsEnabled: stored.IsEnabled, Partial: partial, configOnly: true}, err
	})
}

func (s *Services) ReadModuleBlob(ctx context.Context, userID, modID string) (ModuleBlob, error) {
	rows, err := s.ListModules(ctx, userID)
	if err != nil {
		return ModuleBlob{}, err
	}
	return ModuleBlobFromRows(rows, modID), nil
}

func ModuleBlobFromRows(rows []contract.ModuleView, modID string) ModuleBlob {
	blob := ModuleBlob{Configs: map[string]any{}}
	if row := ModuleRow(rows, modID); row != nil {
		blob.Enabled = row.IsEnabled
		_ = json.Unmarshal(row.Configs, &blob.Configs)
		if blob.Configs == nil {
			blob.Configs = map[string]any{}
		}
	}
	return blob
}

func (s *Services) SetModuleEnabled(ctx context.Context, userID, modID string, enabled bool) (*contract.ModuleView, error) {
	written, err := s.PatchOrRefuse(ctx, ModulePatch{UserID: userID, Name: modID, IsEnabled: enabled, Partial: map[string]any{}})
	if err != nil {
		return nil, err
	}
	return ModuleRow(written.Modules, modID), nil
}

func commandView(cmd CommandInput) contract.CommandView {
	return contract.CommandView{
		Name: cmd.Name, Aliases: cmd.Aliases, Response: cmd.Response, IsActive: cmd.IsActive,
		StreamOnlineOnly: cmd.StreamOnlineOnly, Perm: cmd.Perm, Cooldown: cmd.Cooldown, UserCooldown: cmd.UserCooldown,
		AllowedUserID: cmd.AllowedUserID, BumpCounter: cmd.BumpCounter,
	}
}

func upsertRequest(userID twitchID, cmd CommandInput, originalName string) commandsrpc.DashboardRequest {
	return commandsrpc.DashboardRequest{
		ExpectedID: cmd.ExpectedID, ExpectedRev: cmd.ExpectedRev, UserID: userID, Name: cmd.Name, Aliases: cmd.Aliases, Response: cmd.Response, IsActive: cmd.IsActive,
		StreamOnlineOnly: cmd.StreamOnlineOnly, Perm: cmd.Perm, Cooldown: cmd.Cooldown, UserCooldown: cmd.UserCooldown,
		AllowedUserID: cmd.AllowedUserID, BumpCounter: cmd.BumpCounter, OriginalName: originalName, RestoreUses: cmd.RestoreUses,
	}
}

func withCommandStats(row contract.CommandView, current []contract.CommandView, originalName string) contract.CommandView {
	lookup := cmp.Or(originalName, row.Name)
	for _, prev := range current {
		if prev.Name == lookup {
			row.CreatedAt, row.Uses = prev.CreatedAt, prev.Uses
			break
		}
	}
	return row
}

type commandChange struct {
	before    swr.Snapshot[[]contract.CommandView]
	row       contract.CommandView
	target    contract.CommandView
	keepStats bool
}

func (s *Services) commandEdit(userID twitchID, target contract.CommandView) commandChange {
	return commandChange{
		before: swr.Capture[[]contract.CommandView](s.Fabric.Cache, commandsKey.For(userID)),
		target: target,
	}
}

func (change commandChange) matches(current contract.CommandView) bool {
	if current.Name == change.target.Name || current.Name == change.row.Name {
		return true
	}
	return current.CommandID != 0 && current.CommandID == change.row.CommandID
}

func (change commandChange) superseded(current contract.CommandView) bool {
	if !change.matches(current) {
		return false
	}
	next := change.row
	if next.Name == "" {
		next = change.target
	}
	if current.CommandID != 0 && current.CommandID != next.CommandID {
		return true
	}
	return current.Revision > next.Revision
}

func (s *Services) cacheCommandChange(ctx context.Context, userID twitchID, change commandChange) contract.CommandView {
	s.EdgePurger.SchedulePurgeChannel(context.WithoutCancel(ctx), userID)
	current := change.before.Value
	var err error
	if !change.before.Found {
		current, err = s.loadCommands(ctx, userID)
	}
	if err != nil {
		return change.row
	}
	row := change.row
	if change.keepStats {
		row = withCommandStats(row, current, change.target.Name)
	}
	if slices.ContainsFunc(current, change.superseded) {
		return row
	}
	kept := slices.DeleteFunc(slices.Clone(current), change.matches)
	if row.Name != "" {
		kept = append(kept, row)
	}
	change.before.Commit(kept, swr.Policy{Fresh: unsyncedTTL})
	return row
}

func (s *Services) UpsertCommand(ctx context.Context, userID twitchID, cmd CommandInput, originalName string) (contract.CommandView, error) {
	verb := ".upsert"
	if cmd.Restore {
		verb = ".restore"
	}
	change := s.commandEdit(userID, contract.CommandView{Name: originalName, CommandID: cmd.ExpectedID, Revision: cmd.ExpectedRev})
	request := upsertRequest(userID, cmd, originalName)
	reply, err := rpc.Request[commandsrpc.DashboardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + verb, Body: request, Timeout: rpc.WriteTimeout})
	if err != nil {
		return contract.CommandView{}, err
	}
	if reply.Command != nil {
		change.row = *reply.Command
	} else {
		change.row = commandView(cmd)
		change.row.Uses = cmd.RestoreUses
		change.keepStats = !cmd.Restore
	}
	return s.cacheCommandChange(ctx, userID, change), nil
}

func (s *Services) SetCommandActive(ctx context.Context, userID twitchID, target contract.CommandView, active bool) (contract.CommandView, error) {
	change := s.commandEdit(userID, target)
	request := commandsrpc.SetActiveRequest{UserID: userID, Name: target.Name, ExpectedID: target.CommandID, ExpectedRev: target.Revision, IsActive: active}
	reply, err := rpc.Request[commandsrpc.SetActiveReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + ".set_active", Body: request, Timeout: rpc.WriteTimeout})
	if err != nil {
		s.Fabric.Invalidate(commandsKey.For(userID))
		return contract.CommandView{}, err
	}
	if reply.Command.Name != target.Name {
		return contract.CommandView{}, errors.New("command toggle returned a different name")
	}
	change.row = reply.Command
	return s.cacheCommandChange(ctx, userID, change), nil
}

func (s *Services) DeleteCommand(ctx context.Context, userID twitchID, row contract.CommandView) error {
	change := s.commandEdit(userID, row)
	req := commandsrpc.DashboardRequest{UserID: userID, Name: row.Name, ExpectedID: row.CommandID, ExpectedRev: row.Revision}
	if _, err := rpc.Request[commandsrpc.DashboardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + ".delete", Body: req, Timeout: rpc.WriteTimeout}); err != nil {
		return err
	}
	s.cacheCommandChange(ctx, userID, change)
	return nil
}

func ModuleEditState(row *contract.ModuleView) (config map[string]string, revision int) {
	config = map[string]string{}
	if row == nil {
		return config, 0
	}
	var stored map[string]any
	_ = json.Unmarshal(row.Configs, &stored)
	for key, value := range stored {
		if key != "__rev" {
			config[key] = JSString(value)
		}
	}
	if row.Revision != 0 {
		return config, row.Revision
	}
	mirror, _ := stored["__rev"].(float64)
	return config, int(mirror)
}
