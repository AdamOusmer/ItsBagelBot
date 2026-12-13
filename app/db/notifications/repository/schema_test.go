package repository_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"ItsBagelBot/app/db/notifications/ent"
	"ItsBagelBot/app/db/notifications/ent/notification"
	"ItsBagelBot/app/db/notifications/ent/notificationread"
	"ItsBagelBot/app/db/notifications/repository"
	"ItsBagelBot/internal/testdb"

	atlas "ariga.io/atlas/sql/schema"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	entschema "entgo.io/ent/dialect/sql/schema"
	"github.com/stretchr/testify/require"
)

func TestReadIncarnationMigrationUpgradesOnlyObsoleteIndex(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open(testdb.Driver, testdb.MemDSN(testdb.Name(t.Name())))
	require.NoError(t, err)
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { client.Close() })
	require.NoError(t, client.Schema.Create(ctx, entschema.WithHooks(legacyReadSchema)))
	parent := client.Notification.Create().SetScope(notification.ScopeBroadcast).SetTitle("announcement").SetBody("body").SetCreatedBy(1).SetCreatedByLogin("admin").SaveX(ctx)
	require.NoError(t, repository.MigrateSchema(ctx, client))
	require.NoError(t, client.NotificationRead.Create().SetUserID(alice).SetReadAt(time.Now().Add(-time.Hour)).SetNotificationID(parent.ID).Exec(ctx))
	require.NoError(t, repository.MigrateSchema(ctx, client), "upgrade is idempotent")
	require.NoError(t, client.Schema.Create(ctx, entschema.WithDiffHook(func(next entschema.Differ) entschema.Differ {
		return entschema.DiffFunc(func(current, desired *atlas.Schema) ([]atlas.Change, error) {
			table, ok := current.Table(notificationread.Table)
			require.True(t, ok)
			_, old := table.Index("notificationread_user_id_notification_reads")
			_, kept := table.Index("keep_read_history_index")
			require.Equal(t, [2]bool{false, true}, [2]bool{old, kept})
			return nil, nil
		})
	})))
	repo := repository.New(client)
	require.NoError(t, repo.MarkReadForIncarnation(ctx, parent.ID, repository.Recipient{UserID: alice, Incarnation: "123"}, time.Now().Add(time.Hour)))
	require.NoError(t, repo.MarkReadForIncarnation(ctx, parent.ID, repository.Recipient{UserID: alice, Incarnation: "456"}, time.Now().Add(time.Hour)))
	require.Equal(t, 3, client.NotificationRead.Query().Where(notificationread.UserIDEQ(alice)).CountX(ctx), "legacy and replacement acknowledgments coexist without rebinding another incarnation")
}

func legacyReadSchema(next entschema.Creator) entschema.Creator {
	return entschema.CreateFunc(func(ctx context.Context, tables ...*entschema.Table) error {
		migrated := make([]*entschema.Table, len(tables))
		for i, table := range tables {
			migrated[i] = legacyReadTable(table)
		}
		return next.Create(ctx, migrated...)
	})
}
func legacyReadTable(table *entschema.Table) *entschema.Table {
	if table.Name != "notification_reads" {
		return table
	}
	clone := copyReadSchemaTable(table)
	clone.Columns = nil
	for _, column := range table.Columns {
		if column.Name != "incarnation" {
			clone.AddColumn(column)
		}
	}
	clone.AddIndex("keep_read_history_index", false, []string{"read_at"})
	clone.AddIndex("notificationread_user_id_notification_reads", true, []string{"user_id", "notification_reads"})
	return clone
}

func copyReadSchemaTable(table *entschema.Table) *entschema.Table {
	clone := entschema.NewTable(table.Name).SetSchema(table.Schema).SetAnnotation(table.Annotation).SetComment(table.Comment).SetPos(table.Pos)
	clone.PrimaryKey, clone.ForeignKeys = table.PrimaryKey, table.ForeignKeys
	clone.View = table.View
	for _, column := range table.Columns {
		clone.AddColumn(column)
	}
	return clone
}

func TestDeletionAudiencePreservesReadDraining(t *testing.T) {
	for _, operation := range []string{"admin", "expired"} {
		t.Run(operation, func(t *testing.T) {
			f := newFixture(t)
			past := time.Now().Add(-time.Hour)
			row := f.send(t, func(p *repository.CreateParams) {
				p.ExpiresAt, p.TargetUserID, p.Incarnation = &past, &[]uint64{alice}[0], "123"
			})
			seedCleanupReads(t, f, row.ID)
			var deleted repository.DeletedNotifications
			var err error
			switch operation {
			case "admin":
				deleted, err = f.repo.DeleteWithAudience(f.ctx, row.ID)
			default:
				deleted, err = f.repo.DeleteExpiredWithAudience(f.ctx, time.Now())
			}
			require.NoError(t, err)
			require.Equal(t, repository.DeletedNotifications{Count: 1, TargetUserIDs: []*uint64{&[]uint64{alice}[0]}}, deleted)
			require.Equal(t, []int{0, 0}, []int{f.client.Notification.Query().CountX(f.ctx), f.client.NotificationRead.Query().CountX(f.ctx)})
		})
	}
}
