// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/internal/valkeytest"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func commandDTO(userID uint64, name, response string, aliases ...string) data.CommandChangedDTO {
	return data.CommandChangedDTO{
		UserID:   userID,
		Name:     name,
		Aliases:  aliases,
		Response: response,
		IsActive: true,
		Perm:     "everyone",
	}
}

func applyCommand(t *testing.T, store *Store, dto data.CommandChangedDTO) CommandFold {
	t.Helper()
	fold, err := store.SetCommand(t.Context(), dto)
	require.NoError(t, err)
	return fold
}

func TestCommandFoldRetiresOnlyDroppedAliases(t *testing.T) {
	store := NewStore(valkeytest.Spawn(t))
	ctx := t.Context()
	applyCommand(t, store, commandDTO(79, "ping", "pong", "p", "pi"))
	applyCommand(t, store, commandDTO(79, "ping", "updated", "p"))
	for alias, want := range map[string]bool{"p": true, "pi": false} {
		view, found, _, err := store.GetCommand(ctx, 79, alias)
		require.NoError(t, err)
		require.Equal(t, want, found)
		if found {
			require.Equal(t, "updated", view.Response)
		}
	}
}

func TestCommandFoldPreservesAliasesOnCorruptPriorRow(t *testing.T) {
	client := valkeytest.Spawn(t)
	store := NewStore(client)
	ctx := t.Context()
	applyCommand(t, store, commandDTO(79, "hello", "hi", "yo"))
	require.NoError(t, client.Do(ctx, client.B().Hset().Key("settings:79").FieldValue().FieldValue("command:hello", "{not json").Build()).Error())
	_, err := store.SetCommand(ctx, commandDTO(79, "hello", "new", "hi"))
	require.Error(t, err)
	fields, err := pkg_valkey.HashAll(ctx, client, "settings:79")
	require.NoError(t, err)
	assert.Equal(t, "hello", fields["cmdalias:yo"])
	assert.NotContains(t, fields, "cmdalias:hi")
}

func TestCommandSnapshotReplacesRowsAndAliases(t *testing.T) {
	store := NewStore(valkeytest.Spawn(t))
	ctx := t.Context()
	applyCommand(t, store, commandDTO(91, "gone", "old", "g"))
	snapshot := contract.CommandsReply{Commands: []CommandView{{Name: "Hello", Aliases: []string{"Hi"}, Response: "hi there"}}}
	require.NoError(t, store.SetCommandsWithTTL(ctx, 91, snapshot, DefaultTTL))
	rows, projected, err := store.GetCommandsPrimary(ctx, 91)
	require.NoError(t, err)
	require.True(t, projected)
	require.Equal(t, snapshot.Commands, rows)
	for name, want := range map[string]bool{"gone": false, "g": false, "hi": true} {
		_, found, known, err := store.GetCommand(ctx, 91, name)
		require.NoError(t, err)
		require.True(t, known)
		require.Equal(t, want, found)
	}
}

func TestSetCommandProjectsBothCooldownsBehindAliases(t *testing.T) {
	store := NewStore(valkeytest.Spawn(t))
	ctx := context.Background()
	client := NewClient(Config{Store: store, TTL: time.Minute, Log: zap.NewNop()})
	t.Cleanup(client.Close)

	dto := commandDTO(80, "lurk", "lurking", "afk")
	dto.Cooldown, dto.UserCooldown = 5, 60
	applyCommand(t, store, dto)
	applyCommand(t, store, commandDTO(80, "plain", "no limits"))

	cmd, found, err := client.Command(ctx, 80, "afk")
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, [2]uint{5, 60}, [2]uint{cmd.Cooldown, cmd.UserCooldown})
	fields, err := pkg_valkey.HashAll(ctx, store.primary, "settings:80")
	require.NoError(t, err)
	assert.NotContains(t, fields["command:plain"], "user_cooldown", "rows without a per-user limit keep their existing shape")
}

func TestCommandChangeFencesDelayedEvents(t *testing.T) {
	f := liveFixture{user: 99, ctx: t.Context(), store: NewStore(valkeytest.Spawn(t))}
	first := commandDTO(f.user, "old", "hi", "hi")
	first.CommandID, first.Revision, first.ChangeID = 1, 1, 1
	renamed := commandDTO(f.user, "new", "hello", "hello")
	renamed.CommandID, renamed.Revision, renamed.PreviousName, renamed.ChangeID = 1, 2, "old", 2
	used := renamed
	used.PreviousName, used.Uses, used.ChangeID = "", 9007199254740993, 0
	recreated := commandDTO(f.user, "old", "replacement", "hi")
	recreated.CommandID, recreated.Revision, recreated.ChangeID = 2, 1, 3
	for _, event := range []data.CommandChangedDTO{first, renamed, used, recreated, first, renamed} {
		applyCommand(t, f.store, event)
	}
	for name, id := range map[string]int{"old": 2, "hi": 2, "new": 1, "hello": 1} {
		row, found, _, err := f.store.GetCommand(f.ctx, f.user, name)
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, id, row.CommandID)
		if id == 1 {
			require.Equal(t, used.Uses, row.Uses)
		}
	}
	removed := renamed
	removed.Deleted, removed.Revision, removed.ChangeID = true, 3, 4
	for _, event := range []data.CommandChangedDTO{removed, used} {
		applyCommand(t, f.store, event)
	}
	_, found, _, err := f.store.GetCommand(f.ctx, f.user, "hello")
	require.NoError(t, err)
	require.False(t, found)
}

func TestSnapshotFencesFormerOwnersAndPreservesLaterDeletes(t *testing.T) {
	ctx := t.Context()
	store := NewStore(valkeytest.Spawn(t))
	const big = 9007199254740992
	live := commandDTO(91, "foo", "replacement", "hi")
	live.CommandID, live.ChangeID, live.Revision = big+1, big, big
	snapshot := contract.CommandsReply{ChangeID: big, Commands: []CommandView{commandViewFromEvent(live)}}
	require.NoError(t, store.SetCommandsWithTTL(ctx, 91, snapshot, DefaultTTL))
	stale := commandDTO(91, "foo", "old", "hi")
	stale.CommandID, stale.ChangeID, stale.Revision = big, big-1, 1
	legacy := commandDTO(91, "foo", "legacy")
	for _, event := range []data.CommandChangedDTO{stale, legacy} {
		applyCommand(t, store, event)
	}
	require.NoError(t, store.SetCommandsWithTTL(ctx, 91, contract.CommandsReply{}, DefaultTTL))
	rows, _, err := store.GetCommandsPrimary(ctx, 91)
	require.NoError(t, err)
	require.Equal(t, snapshot.Commands, rows)
	live.Deleted, live.ChangeID, live.Revision = true, big+1, big+1
	applyCommand(t, store, live)
	require.NoError(t, store.SetCommandsWithTTL(ctx, 91, snapshot, DefaultTTL))
	for _, name := range []string{"foo", "hi"} {
		_, found, projected, err := store.GetCommand(ctx, 91, name)
		require.NoError(t, err)
		require.True(t, projected)
		require.False(t, found)
	}
}

func TestEarlyUseNeverClaimsOrRetiresNames(t *testing.T) {
	ctx := t.Context()
	store := NewStore(valkeytest.Spawn(t))
	first := commandDTO(42, "foo", "old", "oldalias")
	first.CommandID, first.Revision, first.ChangeID = 11, 1, 10
	second := commandDTO(42, "bar", "other", "baralias")
	second.CommandID, second.Revision, second.ChangeID = 12, 1, 11
	renamed := commandDTO(42, "bar", "new", "newalias")
	renamed.CommandID, renamed.Revision, renamed.ChangeID, renamed.PreviousName = 11, 2, 13, "foo"
	usage := renamed
	usage.ChangeID, usage.Uses = 0, 9007199254740993
	for _, event := range []data.CommandChangedDTO{first, second, usage} {
		applyCommand(t, store, event)
	}
	for name, want := range map[string]int{"foo": 11, "oldalias": 11, "bar": 12, "baralias": 12} {
		row, _, _, err := store.GetCommand(ctx, 42, name)
		require.NoError(t, err)
		require.Equal(t, want, row.CommandID)
	}
	second.Deleted, second.Revision, second.ChangeID = true, 2, 12
	applyCommand(t, store, second)
	applyCommand(t, store, renamed)
	row, _, _, err := store.GetCommand(ctx, 42, "newalias")
	require.NoError(t, err)
	require.Equal(t, usage.Uses, row.Uses)
	require.Equal(t, "new", row.Response)
}

func TestUseBeforeCreateAndOutOfOrderAliasTransfer(t *testing.T) {
	store := NewStore(valkeytest.Spawn(t))
	ctx := t.Context()
	old := commandDTO(42, "foo", "first", "shared")
	old.CommandID, old.Revision, old.ChangeID = 1, 1, 1
	next := commandDTO(42, "bar", "second", "shared")
	next.CommandID, next.Revision, next.ChangeID = 2, 1, 3
	use := next
	use.ChangeID, use.Uses = 0, 7
	applyCommand(t, store, use)
	_, found, _, err := store.GetCommand(ctx, 42, "bar")
	require.NoError(t, err)
	require.False(t, found)
	release := old
	release.Revision, release.ChangeID, release.Aliases = 2, 2, nil
	for _, event := range []data.CommandChangedDTO{next, old, release} {
		applyCommand(t, store, event)
		row, _, _, err := store.GetCommand(ctx, 42, "shared")
		require.NoError(t, err)
		require.Equal(t, next.CommandID, row.CommandID)
		require.Equal(t, use.Uses, row.Uses)
	}
}

func TestNameReusePreservesDisplacedAliases(t *testing.T) {
	store := NewStore(valkeytest.Spawn(t))
	ctx := t.Context()
	for index, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		id := uint64(index + 1)
		old := commandDTO(id, "foo", "first", "carry", "transfer")
		old.CommandID, old.Revision, old.ChangeID = 1, 1, 5
		snapshot := contract.CommandsReply{ChangeID: 5, Commands: []CommandView{commandViewFromEvent(old)}}
		require.NoError(t, store.SetCommandsWithTTL(ctx, id, snapshot, DefaultTTL))
		rename := commandDTO(id, "bar", "first", "carry")
		rename.CommandID, rename.Revision, rename.ChangeID, rename.PreviousName = 1, 2, 10, "foo"
		reuse := commandDTO(id, "foo", "second", "transfer")
		reuse.CommandID, reuse.Revision, reuse.ChangeID = 2, 1, 11
		edit := commandDTO(id, "foo", "second", "transfer", "extra")
		edit.CommandID, edit.Revision, edit.ChangeID = 2, 2, 12
		events := []data.CommandChangedDTO{rename, reuse, edit}
		for _, i := range order {
			applyCommand(t, store, events[i])
		}
		for name, want := range map[string]int{"foo": 2, "bar": 1, "carry": 1, "transfer": 2, "extra": 2} {
			row, _, _, err := store.GetCommand(ctx, id, name)
			require.NoError(t, err)
			require.Equal(t, want, row.CommandID, "order %v, lookup %s", order, name)
		}
	}
}

func TestSnapshotCompactsDeletedUsesAndKeepsEarlyCounts(t *testing.T) {
	ctx := t.Context()
	store := NewStore(valkeytest.Spawn(t))
	old := commandDTO(42, "foo", "first", "carry")
	old.CommandID, old.Revision, old.ChangeID = 2, 1, 1
	applyCommand(t, store, old)
	old.Deleted, old.Revision, old.ChangeID = true, 2, 2
	applyCommand(t, store, old)
	empty := contract.CommandsReply{ChangeID: 2}
	require.NoError(t, store.SetCommandsWithTTL(ctx, 42, empty, DefaultTTL))
	usage := commandDTO(42, "foo", "future")
	usage.Revision, usage.Uses = 1, 9007199254740993
	for _, id := range []int{2, 1} {
		usage.CommandID = id
		applyCommand(t, store, usage)
	}
	require.NoError(t, store.SetCommandsWithTTL(ctx, 42, empty, DefaultTTL))
	fields, err := pkg_valkey.HashAll(ctx, store.primary, "settings:42")
	require.NoError(t, err)
	for _, field := range []string{"cmduse:2", "cmdslot:foo", "cmdid:2", "cmdaliaspos:carry"} {
		require.NotContains(t, fields, field)
	}
	create := usage
	create.ChangeID, create.Uses = 3, 0
	applyCommand(t, store, create)
	row, _, _, err := store.GetCommand(ctx, 42, "foo")
	require.NoError(t, err)
	require.Equal(t, usage.Uses, row.Uses)
}

func TestCommandEventsAndSnapshotsCannotRestoreDeletedOwner(t *testing.T) {
	store := NewStore(valkeytest.Spawn(t))
	ctx := t.Context()
	old := commandDTO(79, "cmd", "old", "oldalias")
	old.AccountCreatedAt, old.CommandID, old.ChangeID, old.Revision = 100, 1, 10, 1
	_, err := store.RestoreAccount(ctx, 79, 100)
	require.NoError(t, err)
	applyCommand(t, store, old)
	_, err = store.DeleteAccount(ctx, 79, 100)
	require.NoError(t, err)
	snapshot := contract.CommandsReply{Commands: []CommandView{commandViewFromEvent(old)}, ChangeID: 11}
	replay := func() {
		applyCommand(t, store, old)
		require.NoError(t, store.SetCommandsWithTTL(ctx, 79, snapshot, time.Hour))
		_, found, _, err := store.GetCommand(ctx, 79, "oldalias")
		require.NoError(t, err)
		require.False(t, found)
	}
	replay()
	_, err = store.RestoreAccount(ctx, 79, 101)
	require.NoError(t, err)
	current := commandDTO(79, "cmd", "new", "newalias")
	current.AccountCreatedAt, current.CommandID, current.ChangeID, current.Revision = 101, 2, 9, 1
	applyCommand(t, store, current)
	replay()
	old.AccountCreatedAt = 0
	snapshot.Commands[0].AccountCreatedAt = 0
	replay()
	view, found, _, err := store.GetCommand(ctx, 79, "newalias")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "new", view.Response)
}

func TestCommandChurnCompactsBehindSnapshotFloor(t *testing.T) {
	ctx := t.Context()
	store := NewStore(valkeytest.Spawn(t))
	snapshots := 0
	for id := 1; id <= 384; id++ {
		name := strconv.Itoa(id)
		dto := commandDTO(42, "name"+name, "body", "alias"+name)
		dto.CommandID, dto.ChangeID, dto.Revision = id, id*2-1, 1
		applyCommand(t, store, dto)
		dto.Deleted, dto.Revision, dto.ChangeID = true, 2, id*2
		if applyCommand(t, store, dto).Refresh {
			snapshot := contract.CommandsReply{ChangeID: dto.ChangeID}
			require.NoError(t, store.SetCommandsWithTTL(ctx, 42, snapshot, DefaultTTL))
			snapshots++
		}
	}
	require.GreaterOrEqual(t, snapshots, 2)
	fields, err := pkg_valkey.HashAll(ctx, store.primary, "settings:42")
	require.NoError(t, err)
	require.Less(t, len(fields), 384)
	stale := commandDTO(42, "name1", "stale", "alias1")
	stale.CommandID, stale.ChangeID, stale.Revision = 1, 1, 1
	applyCommand(t, store, stale)
	rows, ready, err := store.GetCommandsPrimary(ctx, 42)
	require.NoError(t, err)
	require.True(t, ready)
	require.Empty(t, rows)
}

func TestGetCommandsPrimaryReturnsOnlyLiveRowsAcrossScanPages(t *testing.T) {
	store := NewStore(valkeytest.Spawn(t))
	ctx := t.Context()
	snapshot := contract.CommandsReply{ChangeID: 1}
	for id := 1; id <= 300; id++ {
		label := strconv.Itoa(id)
		snapshot.Commands = append(snapshot.Commands, CommandView{
			CommandID: id, Revision: 1, Name: "name" + label, Aliases: []string{"alias" + label}, Response: "a response",
		})
	}
	require.NoError(t, store.SetCommandsWithTTL(ctx, 42, snapshot, DefaultTTL))
	rows, ready, err := store.GetCommandsPrimary(ctx, 42)
	require.NoError(t, err)
	require.True(t, ready)
	require.ElementsMatch(t, snapshot.Commands, rows)
}
