// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"errors"
	"slices"

	"ItsBagelBot/pkg/catalog"

	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

type bulkOp string

const (
	bulkEnable  bulkOp = "enable"
	bulkDisable bulkOp = "disable"
	bulkDelete  bulkOp = "delete"
	bulkMax            = 100
)

type bulkResult struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Missing bool   `json:"missing,omitempty"`
}

func validBulk(op bulkOp, names []string) bool {
	known := slices.Contains([]bulkOp{bulkEnable, bulkDisable, bulkDelete}, op)
	return known && len(names) > 0 && len(names) <= bulkMax
}

func (c actionCtx) bulkToggle(name string, active bool) error {
	ctx := c.r.Context()
	if catalog.IsBuiltinName(name) {
		_, err := c.svc.SetModuleEnabled(ctx, c.uid, name, active)
		return err
	}
	_, err := c.svc.SetCommandActive(ctx, c.uid, name, active)
	return err
}

func (c actionCtx) bulkAction(op bulkOp) (func(string) error, error) {
	if op != bulkDelete {
		return func(name string) error { return c.bulkToggle(name, op == bulkEnable) }, nil
	}
	rows, err := c.svc.ListCommands(c.r.Context(), c.uid)
	if err != nil {
		return nil, err
	}
	custom := make(map[string]bool, len(rows))
	for _, row := range rows {
		custom[row.Name] = true
	}
	return func(name string) error {
		if !custom[name] || catalog.IsBuiltinName(name) {
			return errors.New("not deletable")
		}
		return c.svc.DeleteCommand(c.r.Context(), c.uid, name)
	}, nil
}

func runBulk(c actionCtx, op bulkOp, names []string) ([]bulkResult, error) {
	apply, err := c.bulkAction(op)
	if err != nil {
		return nil, err
	}
	results := make([]bulkResult, 0, len(names))
	for _, name := range names {
		err := apply(name)
		missing := rpc.CodeOf(err) == rpc.CodeNotFound && !catalog.IsBuiltinName(name)
		if err != nil && !missing {
			c.svc.Log.Error("[commands] bulk failed", zap.String("op", string(op)), zap.Error(err))
		}
		results = append(results, bulkResult{Name: name, OK: err == nil, Missing: missing})
	}
	return results, nil
}
