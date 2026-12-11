// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"cmp"
	"errors"
	"slices"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/services"
)

type bulkOp string

const (
	bulkEnable  bulkOp = "enable"
	bulkDisable bulkOp = "disable"
	bulkDelete  bulkOp = "delete"
	bulkMax            = 100
)

type bulkResult struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
}

func validBulk(op bulkOp, names []string) bool {
	known := slices.Contains([]bulkOp{bulkEnable, bulkDisable, bulkDelete}, op)
	return known && len(names) > 0 && len(names) <= bulkMax
}

func customByName(rows []contract.CommandView) map[string]contract.CommandView {
	out := make(map[string]contract.CommandView, len(rows))
	for _, c := range rows {
		out[c.Name] = c
	}
	return out
}

func toggleInput(c contract.CommandView, active bool) services.CommandInput {
	return services.CommandInput{
		Name: c.Name, Aliases: c.Aliases, Response: c.Response, IsActive: active, StreamOnlineOnly: c.StreamOnlineOnly,
		Perm: cmp.Or(c.Perm, string(catalog.PermEveryone)), Cooldown: c.Cooldown, UserCooldown: c.UserCooldown, AllowedUserID: c.AllowedUserID, BumpCounter: c.BumpCounter,
	}
}

type bulkRun struct {
	c      actionCtx
	custom map[string]contract.CommandView
}

func (b bulkRun) toggle(name string, active bool) error {
	ctx := b.c.r.Context()
	if catalog.IsBuiltinName(name) {
		_, err := b.c.svc.PatchModule(ctx, services.ModulePatch{UserID: b.c.uid, Name: name, IsEnabled: active, Partial: map[string]any{}})
		return err
	}
	row, ok := b.custom[name]
	if !ok {
		return errors.New("unknown command")
	}
	_, err := b.c.svc.UpsertCommand(ctx, b.c.uid, toggleInput(row, active), "")
	return err
}

func (b bulkRun) remove(name string) error {
	if _, ok := b.custom[name]; catalog.IsBuiltinName(name) || !ok {
		return errors.New("not deletable")
	}
	_, err := b.c.svc.DeleteCommand(b.c.r.Context(), b.c.uid, name)
	return err
}

func (b bulkRun) one(op bulkOp, name string) error {
	if op == bulkDelete {
		return b.remove(name)
	}
	return b.toggle(name, op == bulkEnable)
}

func runBulk(c actionCtx, op bulkOp, names []string) ([]bulkResult, error) {
	rows, err := c.svc.ListCommands(c.r.Context(), c.uid)
	if err != nil {
		return nil, err
	}
	run := bulkRun{c: c, custom: customByName(rows)}
	results := make([]bulkResult, 0, len(names))
	for _, name := range names {
		err := run.one(op, name)
		if err != nil {
			c.svc.Log.Error("[commands] bulk failed", zap.String("op", string(op)), zap.Error(err))
		}
		results = append(results, bulkResult{Name: name, OK: err == nil})
	}
	return results, nil
}
