// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"testing"
	"time"

	"ItsBagelBot/internal/domain/overlays/feed"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/testnats"

	"github.com/stretchr/testify/require"
)

func TestShowSongsPublishesWithoutPresenceSubscription(t *testing.T) {
	nc := testnats.Connect(t)
	frames, err := nc.SubscribeSync(overlaysrpc.StateSubject("7"))
	require.NoError(t, err)

	pages := new(songPages)
	pages.conn.Store(nc)
	frame := feed.SongFrame{Playing: true}
	require.NoError(t, pages.ShowSongs(t.Context(), 7, frame))
	msg, err := frames.NextMsg(time.Second)
	require.NoError(t, err)
	require.Contains(t, string(msg.Data), `"playing":true`)

	nc.Close()
	require.ErrorIs(t, pages.ShowSongs(t.Context(), 7, frame), errSongPagesDown)
}
