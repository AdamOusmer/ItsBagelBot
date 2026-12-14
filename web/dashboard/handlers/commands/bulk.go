// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"errors"
	"slices"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"go.uber.org/zap"

	"ItsBagelBot/web/console/platform/rpc"
)

type bulkOp string

const (
	bulkEnable  bulkOp = "enable"
	bulkDisable bulkOp = "disable"
	bulkDelete  bulkOp = "delete"
	bulkMax            = 100
)

type bulkResult struct {
	Revision int    `json:"revision,omitempty"`
	Name     string `json:"name"`
	OK       bool   `json:"ok"`
	Missing  bool   `json:"missing,omitzero"`
}

func validBulk(op bulkOp, names []string) bool {
	known := slices.Contains([]bulkOp{bulkEnable, bulkDisable, bulkDelete}, op)
	return known && len(names) > 0 && len(names) <= bulkMax
}

func (c actionCtx) bulkToggle(name string, active bool) (int, error) {
	ctx := c.r.Context()
	if catalog.IsBuiltinName(name) {
		_, err := c.svc.SetModuleEnabled(ctx, c.uid, name, active)
		return 0, err
	}
	row, err := c.svc.SetCommandActive(ctx, c.uid, commandTarget(c.form, name, "_"+name), active)
	return row.Revision, err
}

func (c actionCtx) bulkAction(op bulkOp) (func(string) (int, error), error) {
	if op != bulkDelete {
		return func(name string) (int, error) { return c.bulkToggle(name, op == bulkEnable) }, nil
	}
	rows, err := c.svc.ListCommands(c.r.Context(), c.uid)
	if err != nil {
		return nil, err
	}
	custom := make(map[string]contract.CommandView, len(rows))
	for _, row := range rows {
		custom[row.Name] = row
	}
	return func(name string) (int, error) {
		row, ok := custom[name]
		if !ok || catalog.IsBuiltinName(name) {
			return 0, errors.New("not deletable")
		}
		target := commandTarget(c.form, name, "_"+name)
		if target.CommandID == 0 && target.Revision == 0 {
			target = row
		}
		return 0, c.svc.DeleteCommand(c.r.Context(), c.uid, target)
	}, nil
}

func runBulk(c actionCtx, op bulkOp, names []string) ([]bulkResult, error) {
	apply, err := c.bulkAction(op)
	if err != nil {
		return nil, err
	}
	results := make([]bulkResult, 0, len(names))
	for _, name := range names {
		revision, err := apply(name)
		missing := rpc.CodeOf(err) == rpc.CodeNotFound && !catalog.IsBuiltinName(name)
		if err != nil && !missing {
			c.svc.Log.Error("[commands] bulk failed", zap.String("op", string(op)), zap.Error(err))
		}
		results = append(results, bulkResult{Name: name, OK: err == nil, Missing: missing, Revision: revision})
	}
	return results, nil
}
