// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"slices"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/balancecredit"
	"ItsBagelBot/app/db/loyalty/ent/freezebalance"
	"ItsBagelBot/app/db/loyalty/ent/snapshot"
	"ItsBagelBot/pkg/entutil"

	"entgo.io/ent/dialect/sql/schema"
)

var naturalKeys = map[string]string{
	"balances":        "balance_user_id_viewer_id",
	"counters":        "counter_user_id_name",
	"counter_entries": "counterentry_user_id_name_command_viewer_id",
}

func MigrateSchema(ctx context.Context, client *ent.Client, dialectName string) error {
	options := entutil.NaturalKeyMigration(dialectName, naturalKeys)
	options = append(options, schema.WithHooks(compositeKeys))
	if err := client.Schema.Create(ctx, options...); err != nil {
		return err
	}
	return client.WatchRetention.Create().SetID(1).SetFinalizedWindowMs(0).OnConflict().Ignore().Exec(ctx)
}

func compositeKeys(next schema.Creator) schema.Creator {
	return schema.CreateFunc(func(ctx context.Context, tables ...*schema.Table) error {
		keys := map[string][]string{
			balancecredit.Table: {balancecredit.FieldKeyHash},
			snapshot.Table:      {snapshot.FieldSnapshotID},
			freezebalance.Table: {freezebalance.FieldSnapshotID, freezebalance.FieldViewerID},
		}
		for _, t := range tables {
			for _, name := range keys[t.Name] {
				col, _ := t.Column(name)
				if !slices.Contains(t.PrimaryKey, col) {
					t.PrimaryKey = append(t.PrimaryKey, col)
				}
			}
		}
		return next.Create(ctx, tables...)
	})
}
