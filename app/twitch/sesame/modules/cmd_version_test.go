// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"testing"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/enttest"
	commandsrepo "ItsBagelBot/app/db/commands/repository"
	commandsserver "ItsBagelBot/app/db/commands/rpc"
	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/testdb"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"

	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const stillUpdating = "@alice the command hello is still updating, try again in a moment"

type commandsChannel struct {
	page *commandsrepo.Commands
	proj *fakeProj
	chat module.Module
}

func pageCommand(change func(*commandsrepo.CommandSpec)) commandsrepo.CommandSpec {
	spec := commandsrepo.CommandSpec{Name: "hello", Response: "Hi!", IsActive: true, Perm: "everyone"}
	change(&spec)
	return spec
}

func newCommandsChannel(t *testing.T) commandsChannel {
	t.Helper()
	client := testdb.Open(t, testdb.Name(t.Name()), func(name, dsn string) *ent.Client {
		driver, err := entsql.Open(name, dsn)
		require.NoError(t, err)
		driver.DB().SetMaxOpenConns(1)
		return enttest.NewClient(t, enttest.WithOptions(ent.Driver(driver)))
	})
	nc := bustest.NATS(t)
	page := commandsrepo.NewCommands(client, bustest.NewPublisher(), nil, zap.NewNop())
	t.Cleanup(func() { require.NoError(t, page.Close(context.Background())) })
	wiring := commandsserver.Wiring{RPCWiring: bus.RPCWiring{NC: nc, Log: zap.NewNop()}, Commands: page}
	require.NoError(t, commandsserver.SubscribeDashboard(wiring, "commands"))
	require.NoError(t, page.Upsert(100, pageCommand(func(*commandsrepo.CommandSpec) {})))
	proj := &fakeProj{}
	s := commandsChannel{page: page, proj: proj, chat: Cmd(cmdDeps(proj, engine.NewCommandsRPC(nc, "commands")))}
	s.project(t)
	return s
}

func (s commandsChannel) stored(t *testing.T) []commandsrepo.CommandView {
	t.Helper()
	snapshot, err := s.page.Snapshot(t.Context(), 100)
	require.NoError(t, err)
	return snapshot.Commands
}

func (s commandsChannel) project(t *testing.T) {
	t.Helper()
	s.proj.commands = map[string]projection.Command{}
	for _, row := range s.stored(t) {
		s.proj.commands[row.Name] = projection.Command{
			CommandID: row.CommandID, Revision: row.Revision,
			Name: row.Name, Response: row.Response, IsActive: row.IsActive, Perm: row.Perm,
		}
	}
}

func (s commandsChannel) say(t *testing.T, text string) string {
	t.Helper()
	out := runChat(t, s.chat, chatCtx("42", "alice", "moderator"), text)
	require.Len(t, out, 1)
	return out[0].Text
}

func TestCmdChangesOnlyTheVersionItRead(t *testing.T) {
	cases := []struct {
		name   string
		change func(context.Context, commandsChannel) error
	}{
		{"limited to moderators on the page", func(ctx context.Context, s commandsChannel) error {
			return s.page.UpsertContext(ctx, 100, pageCommand(func(c *commandsrepo.CommandSpec) { c.Perm = "mod" }))
		}},
		{"deleted on the page", func(ctx context.Context, s commandsChannel) error {
			return s.page.Delete(ctx, 100, "hello")
		}},
		{"deleted and made again on the page", func(ctx context.Context, s commandsChannel) error {
			if err := s.page.Delete(ctx, 100, "hello"); err != nil {
				return err
			}
			return s.page.UpsertContext(ctx, 100, pageCommand(func(c *commandsrepo.CommandSpec) { c.Response = "Other" }))
		}},
		{"renamed on the page", func(ctx context.Context, s commandsChannel) error {
			return s.page.Rename(ctx, 100, "hello", pageCommand(func(c *commandsrepo.CommandSpec) { c.Name = "hola" }))
		}},
		{"projected without an id", func(_ context.Context, s commandsChannel) error {
			s.proj.commands["hello"] = projection.Command{Name: "hello", Response: "Hi!", IsActive: true, Perm: "everyone"}
			return nil
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newCommandsChannel(t)
			require.NoError(t, tc.change(t.Context(), s))
			want := s.stored(t)

			for _, text := range []string{"!cmd edit hello New", "!cmd enable hello", "!cmd disable hello", "!cmd perm hello sub", "!cmd remove hello"} {
				assert.Equal(t, stillUpdating, s.say(t, text), text)
				assert.Equal(t, want, s.stored(t), text)
			}
		})
	}
}

func TestCmdFollowsItsOwnEditOnceProjected(t *testing.T) {
	s := newCommandsChannel(t)

	replies := []string{s.say(t, "!cmd edit hello New"), s.say(t, "!cmd perm hello mod")}
	s.project(t)
	replies = append(replies, s.say(t, "!cmd perm hello mod"))
	s.project(t)
	edited := s.proj.commands["hello"]
	replies = append(replies, s.say(t, "!cmd remove hello"))

	assert.Equal(t, []string{
		"@alice the command hello has been modified",
		stillUpdating,
		"@alice who can use hello is now set to mod",
		"@alice the command hello has been removed",
	}, replies)
	assert.Equal(t, []string{"New", "mod"}, []string{edited.Response, edited.Perm})
	assert.Empty(t, s.stored(t))
}
