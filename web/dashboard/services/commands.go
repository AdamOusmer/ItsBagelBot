// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"encoding/json"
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

	"ItsBagelBot/web/dashboard/platform/edgepurge"
	"ItsBagelBot/web/dashboard/platform/fabric"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/swr"
)

const (
	unsyncedTTL             = 5 * time.Second
	projectorReplaceTimeout = 2 * time.Second
)

var (
	commandsKey = fabric.Key[[]contract.CommandView]{Prefix: "commands", Policy: fabric.PolicyProjected}
	modulesKey  = fabric.Key[[]contract.ModuleView]{Prefix: "modules", Policy: fabric.PolicyProjected}
)

func newEdgePurger(s *Services) *edgepurge.Purger {
	zone := edgepurge.Zone{ID: s.Config.EdgePurge.ZoneID, Token: s.Config.EdgePurge.Token}
	return edgepurge.New(s.accountUsername, zone, s.Log)
}

type CommandInput struct {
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
	RestoreUses      int64
}

type CommandsResult struct {
	Commands []contract.CommandView
	Restored bool
}

type ModuleWrite struct {
	Modules []contract.ModuleView
	Synced  bool
}

type ModulePatch struct {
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

func (s *Services) projectedStore() *projection.Store { return projection.NewStore(s.Valkey) }

func (s *Services) projectedCommands(ctx context.Context, userID twitchID) ([]contract.CommandView, bool) {
	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return nil, false
	}
	rows, projected, err := s.projectedStore().GetCommands(ctx, id)
	return rows, err == nil && projected
}

func (s *Services) projectedModules(ctx context.Context, userID twitchID) ([]contract.ModuleView, bool) {
	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return nil, false
	}
	byName, projected, err := s.projectedStore().GetModules(ctx, id)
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

func (s *Services) ListCommands(ctx context.Context, userID twitchID) ([]contract.CommandView, error) {
	return fabric.Read(ctx, s.Fabric, commandsKey, userID, func(ctx context.Context) ([]contract.CommandView, error) {
		if rows, ok := s.projectedCommands(ctx, userID); ok {
			return rows, nil
		}
		reply, err := rpc.Request[contract.CommandsReply](ctx, s.RPC, rpc.Call{Subject: s.projectorSubject("commands", "get"), Body: projectorrpc.DashboardRequest{UserID: userID}, Timeout: rpc.ReadTimeout})
		return reply.Commands, err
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

func optimistic[T any](key fabric.Key[T], synced bool) fabric.Key[T] {
	if !synced {
		key.Policy = swr.Policy{Fresh: unsyncedTTL}
	}
	return key
}

func (s *Services) replaceProjectedModules(ctx context.Context, userID string, rows []contract.ModuleView) bool {
	reply, err := rpc.Request[contract.ModulesReply](ctx, s.RPC, rpc.Call{Subject: s.projectorSubject("modules", "replace"), Body: projectorrpc.DashboardRequest{UserID: userID, Modules: rows}, Timeout: projectorReplaceTimeout})
	if err != nil {
		s.Log.Error("projector replace failed", zap.String("kind", "modules"), zap.Error(err))
	}
	s.EdgePurger.SchedulePurgeChannel(context.WithoutCancel(ctx), userID)
	synced := err == nil
	if synced {
		rows = reply.Modules
	}
	fabric.Commit(s.Fabric, optimistic(modulesKey, synced), userID, rows)
	return synced
}

func (s *Services) replaceProjectedCommands(ctx context.Context, userID string, rows []contract.CommandView) bool {
	_, err := rpc.Request[contract.CommandsReply](ctx, s.RPC, rpc.Call{Subject: s.projectorSubject("commands", "replace"), Body: projectorrpc.DashboardRequest{UserID: userID, Commands: rows}, Timeout: projectorReplaceTimeout})
	if err != nil {
		s.Log.Error("projector replace failed", zap.String("kind", "commands"), zap.Error(err))
	}
	return err == nil
}

func (s *Services) watchLoyaltyToggle(ctx context.Context, userID, name string, enabled bool) func() {
	if name != catalog.ModLoyalty {
		return func() {}
	}
	rows, err := s.ListModules(ctx, userID)
	before, _ := moduleRow(rows, name)
	return func() {
		if err != nil || before.IsEnabled != enabled {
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
	return ModuleWrite{Modules: reply.Modules, Synced: s.replaceProjectedModules(ctx, up.UserID, reply.Modules)}, nil
}

func (s *Services) PatchModule(ctx context.Context, p ModulePatch) (ModulePatchResult, error) {
	afterWrite := s.watchLoyaltyToggle(ctx, p.UserID, p.Name, p.IsEnabled)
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
	return ModulePatchResult{Rev: rev, Synced: s.replaceProjectedModules(ctx, p.UserID, reply.Modules), Modules: reply.Modules}, nil
}

func (s *Services) PatchModuleConfig(ctx context.Context, userID, name string, partial map[string]any) error {
	rows, err := s.ListModulesForEditing(ctx, userID)
	if err != nil {
		return err
	}
	row, _ := moduleRow(rows, name)
	_, err = s.PatchModule(ctx, ModulePatch{UserID: userID, Name: name, IsEnabled: row.IsEnabled, Partial: partial})
	return err
}

func (s *Services) ReadModuleBlob(ctx context.Context, userID, modID string) (ModuleBlob, error) {
	rows, err := s.ListModules(ctx, userID)
	if err != nil {
		return ModuleBlob{}, err
	}
	blob := ModuleBlob{Configs: map[string]any{}}
	if row, found := moduleRow(rows, modID); found {
		blob.Enabled = row.IsEnabled
		_ = json.Unmarshal(row.Configs, &blob.Configs)
		if blob.Configs == nil {
			blob.Configs = map[string]any{}
		}
	}
	return blob, nil
}

func (s *Services) SetModuleEnabled(ctx context.Context, userID, modID string, enabled bool) (*contract.ModuleView, error) {
	written, err := s.PatchModule(ctx, ModulePatch{UserID: userID, Name: modID, IsEnabled: enabled, Partial: map[string]any{}})
	if err != nil {
		return nil, err
	}
	if row, found := moduleRow(written.Modules, modID); found {
		return &row, nil
	}
	return nil, nil
}

func commandView(cmd CommandInput) contract.CommandView {
	return contract.CommandView{
		Name: cmd.Name, Aliases: cmd.Aliases, Response: cmd.Response, IsActive: cmd.IsActive,
		StreamOnlineOnly: cmd.StreamOnlineOnly, Perm: cmd.Perm, Cooldown: cmd.Cooldown, UserCooldown: cmd.UserCooldown,
		AllowedUserID: cmd.AllowedUserID, BumpCounter: cmd.BumpCounter,
	}
}

func upsertRequest(userID string, cmd CommandInput, originalName string, canRestore bool) commandsrpc.DashboardRequest {
	request := commandsrpc.DashboardRequest{
		UserID: userID, Name: cmd.Name, Aliases: cmd.Aliases, Response: cmd.Response, IsActive: cmd.IsActive,
		StreamOnlineOnly: cmd.StreamOnlineOnly, Perm: cmd.Perm, Cooldown: cmd.Cooldown, UserCooldown: cmd.UserCooldown,
		AllowedUserID: cmd.AllowedUserID, BumpCounter: cmd.BumpCounter, OriginalName: originalName,
	}
	if canRestore {
		request.RestoreUses = cmd.RestoreUses
	}
	return request
}

func upsertedView(cmd CommandInput, previous *contract.CommandView, restored bool) contract.CommandView {
	view := commandView(cmd)
	switch {
	case restored:
		view.Uses = cmd.RestoreUses
	case previous != nil:
		view.Uses = previous.Uses
	}
	if previous != nil {
		view.CreatedAt = previous.CreatedAt
	}
	return view
}

func mergeUpserted(current []contract.CommandView, upserted contract.CommandView, originalName string) []contract.CommandView {
	renamedFrom := ""
	if originalName != "" && originalName != upserted.Name {
		renamedFrom = originalName
	}
	kept := slices.DeleteFunc(slices.Clone(current), func(c contract.CommandView) bool { return renamedFrom != "" && c.Name == renamedFrom })
	if i := slices.IndexFunc(kept, func(c contract.CommandView) bool { return c.Name == upserted.Name }); i >= 0 {
		kept[i] = upserted
		return kept
	}
	return append(kept, upserted)
}

func (s *Services) editProjectedCommands(ctx context.Context, userID string, edit func([]contract.CommandView) []contract.CommandView) []contract.CommandView {
	s.EdgePurger.SchedulePurgeChannel(context.WithoutCancel(ctx), userID)
	current, err := s.ListCommands(ctx, userID)
	s.Fabric.Invalidate(commandsKey.For(userID))
	if err != nil {
		return []contract.CommandView{}
	}
	commands := edit(current)
	synced := s.replaceProjectedCommands(ctx, userID, commands)
	fabric.Commit(s.Fabric, optimistic(commandsKey, synced), userID, commands)
	return commands
}

func (s *Services) UpsertCommand(ctx context.Context, userID string, cmd CommandInput, originalName string) (CommandsResult, error) {
	canRestore := originalName == "" && cmd.RestoreUses > 0
	reply, err := rpc.Request[commandsrpc.DashboardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + ".upsert", Body: upsertRequest(userID, cmd, originalName, canRestore), Timeout: rpc.WriteTimeout})
	if err != nil {
		return CommandsResult{}, err
	}
	restored := canRestore && reply.Restored
	lookup := cmd.Name
	if originalName != "" {
		lookup = originalName
	}
	commands := s.editProjectedCommands(ctx, userID, func(current []contract.CommandView) []contract.CommandView {
		var previous *contract.CommandView
		if i := slices.IndexFunc(current, func(c contract.CommandView) bool { return c.Name == lookup }); i >= 0 {
			previous = &current[i]
		}
		return mergeUpserted(current, upsertedView(cmd, previous, restored), originalName)
	})
	return CommandsResult{Commands: commands, Restored: restored}, nil
}

func (s *Services) DeleteCommand(ctx context.Context, userID, name string) ([]contract.CommandView, error) {
	if _, err := rpc.Request[commandsrpc.DashboardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + ".delete", Body: map[string]string{"user_id": userID, "name": name}, Timeout: rpc.WriteTimeout}); err != nil {
		return nil, err
	}
	return s.editProjectedCommands(ctx, userID, func(current []contract.CommandView) []contract.CommandView {
		return slices.DeleteFunc(slices.Clone(current), func(c contract.CommandView) bool { return c.Name == name })
	}), nil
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
