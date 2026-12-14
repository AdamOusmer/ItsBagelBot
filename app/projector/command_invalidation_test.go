// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"testing"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/cache"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestCommandChangeReportsFailedInvalidationAfterProjection(t *testing.T) {
	nc := bustest.NATS(t)
	hub := bus.NewInvalidations(nc, "cache", nil)
	nc.Close()
	store := projection.NewStore(testValkey(t))
	projector := NewProjector(Deps{Store: store, Invalidations: hub, Log: zap.NewNop()})
	dto := data.CommandChangedDTO{UserID: 42, Name: "hello", Response: "updated", Perm: "everyone", IsActive: true}
	err := projector.HandleCommandChanged(message(t, "command", dto))
	require.ErrorIs(t, err, nats.ErrConnectionClosed)
	row, found, _, err := store.GetCommand(t.Context(), 42, "hello")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "updated", row.Response)
}

func TestCommandChangeInvalidatesRemovedAliases(t *testing.T) {
	hub := bus.NewInvalidations(nil, "", nil)
	var events []cache.Event
	hub.Watch(invalidate.ScopeCommands, func(e cache.Event) { events = append(events, e) })
	p := NewProjector(Deps{Store: projection.NewStore(testValkey(t)), Invalidations: hub, Log: zap.NewNop()})
	dto := data.CommandChangedDTO{UserID: 42, Name: "hello", Response: "hello", Perm: "everyone", Aliases: []string{"greet"}, IsActive: true}
	for _, id := range []int{0, 7} {
		dto.CommandID, dto.ChangeID = id, id
		dto.Revision++
		require.NoError(t, p.HandleCommandChanged(message(t, "command", dto)))
	}
	want := cache.Event{Scope: invalidate.ScopeCommands, ID: 42}
	require.Equal(t, []cache.Event{want, want}, events)
}

func TestCommandUseInvalidatesCurrentNamesOnly(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	hub := bus.NewInvalidations(nil, "", nil)
	p := NewProjector(Deps{Store: store, Invalidations: hub, Log: zap.NewNop()})
	client := projection.NewClient(projection.Config{Store: store, Invalidations: hub, TTL: time.Hour, Log: zap.NewNop()})
	t.Cleanup(client.Close)

	current := data.CommandChangedDTO{UserID: 42, CommandID: 7, Revision: 2, ChangeID: 3, Name: "hello", Aliases: []string{"hi"}, Response: "welcome", Perm: "everyone"}
	other := data.CommandChangedDTO{UserID: 42, CommandID: 8, Revision: 1, ChangeID: 4, Name: "old", Response: "unrelated", Perm: "everyone"}
	for _, event := range []data.CommandChangedDTO{current, other} {
		require.NoError(t, p.HandleCommandChanged(message(t, "create", event)))
	}
	check := func(name string, uses int64) {
		cmd, found, err := client.Command(t.Context(), 42, name)
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, uses, cmd.Uses)
	}
	for _, name := range []string{"hello", "hi", "old"} {
		check(name, 0)
	}
	other.Uses, other.ChangeID = 9, 0
	_, err := store.SetCommand(t.Context(), other)
	require.NoError(t, err)

	late := current
	late.Name, late.Aliases, late.Revision, late.ChangeID, late.Uses = "old", nil, 1, 0, 12
	require.NoError(t, p.HandleCommandChanged(message(t, "late-use", late)))
	check("old", 0)
	check("hello", 12)
	check("hi", 12)
}
