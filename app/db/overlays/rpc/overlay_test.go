// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc_test

import (
	"testing"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOverlayRPCLifecycle(t *testing.T) {
	nc := serve(t)
	user := overlaysrpc.OverlayUserRequest{UserID: "1001"}
	added := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayAddTemplateSubject, overlaysrpc.OverlayAddTemplateRequest{OverlayUserRequest: user, Template: "powered", Instance: true, Style: "tide"})
	require.Equal(t, domainrpc.CodeOK, added.Code, added.Error)
	require.Contains(t, added.URL, overlaysrpc.OverlayURLPrefix)
	ref := overlaysrpc.OverlayRefRequest{OverlayUserRequest: user, ID: added.ID}

	list := request[overlaysrpc.OverlayListReply](t, nc, overlaysrpc.OverlayListSubject, user)
	require.Len(t, list.Overlays, 1)
	require.NotNil(t, list.Overlays[0].Config)
	assert.Equal(t, overlaysrpc.PoweredTide, list.Overlays[0].Config.Style)

	assert.Equal(t, [2]string{"system", "powered"}, [2]string{list.Overlays[0].Kind, list.Overlays[0].Template})

	rotated := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayRotateSubject, ref)
	require.Equal(t, domainrpc.CodeOK, rotated.Code, rotated.Error)
	assert.NotEqual(t, added.URL, rotated.URL)

	deleted := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayDeleteSubject, ref)
	require.Equal(t, domainrpc.CodeOK, deleted.Code, deleted.Error)
	after := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayGetSubject, ref)
	assert.Equal(t, domainrpc.CodeNotFound, after.Code)
}

func TestOverlayRPCRefusals(t *testing.T) {
	nc := serve(t)
	created := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayAddTemplateSubject,
		overlaysrpc.OverlayAddTemplateRequest{OverlayUserRequest: overlaysrpc.OverlayUserRequest{UserID: "1001"}, Template: "powered"})
	owned := overlaysrpc.OverlayRefRequest{OverlayUserRequest: overlaysrpc.OverlayUserRequest{UserID: "1001"}, ID: created.ID}
	foreign := overlaysrpc.OverlayRefRequest{OverlayUserRequest: overlaysrpc.OverlayUserRequest{UserID: "1002"}, ID: created.ID}
	invalid := overlaysrpc.DefaultPoweredConfig()
	invalid.Directions = nil

	cases := []struct {
		name    string
		subject string
		req     any
		want    domainrpc.Code
	}{
		{"missing user", overlaysrpc.OverlayListSubject, overlaysrpc.OverlayUserRequest{}, domainrpc.CodeInvalid},
		{"unknown template", overlaysrpc.OverlayAddTemplateSubject, overlaysrpc.OverlayAddTemplateRequest{OverlayUserRequest: owned.OverlayUserRequest, Template: "nope"}, domainrpc.CodeInvalid},
		{"another account", overlaysrpc.OverlayGetSubject, foreign, domainrpc.CodeNotFound},
		{"stale revision", overlaysrpc.OverlaySaveSubject, overlaysrpc.OverlaySaveRequest{OverlayRefRequest: owned, Config: overlaysrpc.DefaultPoweredConfig(), Revision: 9}, domainrpc.CodeConflict},
		{"invalid config", overlaysrpc.OverlaySaveSubject, overlaysrpc.OverlaySaveRequest{OverlayRefRequest: owned, Config: invalid, Revision: created.Revision}, domainrpc.CodeInvalid},
		{"saved", overlaysrpc.OverlaySaveSubject, overlaysrpc.OverlaySaveRequest{OverlayRefRequest: owned, Config: overlaysrpc.DefaultPoweredConfig(), Revision: created.Revision}, domainrpc.CodeOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reply := request[overlaysrpc.OverlayView](t, nc, tc.subject, tc.req)
			require.Equal(t, tc.want, reply.Code, reply.Error)
		})
	}
}

func TestOwnerLookupByTemplate(t *testing.T) {
	nc := serve(t)
	added := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayAddTemplateSubject,
		overlaysrpc.OverlayAddTemplateRequest{OverlayUserRequest: overlaysrpc.OverlayUserRequest{UserID: "1001"}, Template: "pet"})
	require.Equal(t, domainrpc.CodeOK, added.Code, added.Error)

	for _, tc := range []struct {
		user string
		want domainrpc.Code
	}{
		{"1001", domainrpc.CodeOK},
		{"1002", domainrpc.CodeNotFound},
		{"nobody", domainrpc.CodeNotFound},
	} {
		reply := request[overlaysrpc.OwnerPoweredReply](t, nc, overlaysrpc.OwnerPoweredByTokenSubject,
			overlaysrpc.OwnerPoweredByTokenRequest{UserID: tc.user, Template: "pet"})
		require.Equal(t, tc.want, reply.Code, tc.user)
	}
}

func TestSongOverlaySavesItsOwnSettings(t *testing.T) {
	nc := serve(t)
	user := overlaysrpc.OverlayUserRequest{UserID: "1001"}
	added := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayAddTemplateSubject,
		overlaysrpc.OverlayAddTemplateRequest{OverlayUserRequest: user, Template: "songqueue"})
	require.Equal(t, domainrpc.CodeOK, added.Code, added.Error)
	ref := overlaysrpc.OverlayRefRequest{OverlayUserRequest: user, ID: added.ID}

	cases := []struct {
		name  string
		songs overlaysrpc.SongsConfig
		want  domainrpc.Code
	}{
		{"unknown style", overlaysrpc.SongsConfig{Style: "neon"}, domainrpc.CodeInvalid},
		{"bad gradient", overlaysrpc.SongsConfig{Style: overlaysrpc.SongStylePoster, Background: &overlaysrpc.SongBackground{Kind: "linear", Stops: []overlaysrpc.SongStop{{Color: "#445566"}, {Color: "url(foo)", Position: 100}}}}, domainrpc.CodeInvalid},
		{"transparent poster", overlaysrpc.SongsConfig{Style: overlaysrpc.SongStylePoster, Background: &overlaysrpc.SongBackground{Kind: "random", Stops: []overlaysrpc.SongStop{{Color: "#445566"}, {Color: "#abcdef", Position: 100}}, Angle: 150, Seed: 345, Fade: 80}}, domainrpc.CodeOK},
		{"cover colors", overlaysrpc.SongsConfig{Style: overlaysrpc.SongStylePoster, Background: &overlaysrpc.SongBackground{Kind: "cover", Stops: []overlaysrpc.SongStop{}, Angle: 150, Seed: 345, Fade: 80}}, domainrpc.CodeOK},
		{"cover with stops", overlaysrpc.SongsConfig{Style: overlaysrpc.SongStylePoster, Background: &overlaysrpc.SongBackground{Kind: "cover", Stops: []overlaysrpc.SongStop{{Color: "#445566"}}}}, domainrpc.CodeInvalid},
		{"strip without up next", overlaysrpc.SongsConfig{Style: overlaysrpc.SongStyleStrip}, domainrpc.CodeOK},
	}
	revision := added.Revision
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			saved := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlaySaveSubject,
				overlaysrpc.OverlaySaveRequest{OverlayRefRequest: ref, Songs: tc.songs, Revision: revision})
			require.Equal(t, tc.want, saved.Code, saved.Error)
			if tc.want != domainrpc.CodeOK {
				return
			}
			revision = saved.Revision
			got := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayGetSubject, ref)
			want, err := codec.Marshal(tc.songs)
			require.NoError(t, err)
			assert.JSONEq(t, string(want), songsOf(t, got))
		})
	}
}

func songsOf(t *testing.T, view overlaysrpc.OverlayView) string {
	t.Helper()
	var doc struct {
		Songs codec.RawMessage `json:"songs"`
	}
	require.NoError(t, codec.Unmarshal(view.Document, &doc))
	return string(doc.Songs)
}

func TestOwnerOverlayLookupFollowsTheCurrentLink(t *testing.T) {
	nc := serve(t)
	created := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayAddTemplateSubject,
		overlaysrpc.OverlayAddTemplateRequest{OverlayUserRequest: overlaysrpc.OverlayUserRequest{UserID: "1001"}, Template: "powered"})
	hash := func(v overlaysrpc.OverlayView) overlaysrpc.TokenHash {
		return overlaysrpc.HashToken(v.URL[len(overlaysrpc.OverlayURLPrefix):])
	}
	rotated := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayRotateSubject,
		overlaysrpc.OverlayRefRequest{OverlayUserRequest: overlaysrpc.OverlayUserRequest{UserID: "1001"}, ID: created.ID})

	cases := []struct {
		name string
		hash overlaysrpc.TokenHash
		want domainrpc.Code
	}{
		{"current link", hash(rotated), domainrpc.CodeOK},
		{"replaced link", hash(created), domainrpc.CodeNotFound},
		{"malformed hash", "abc", domainrpc.CodeNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reply := request[overlaysrpc.OwnerPoweredReply](t, nc, overlaysrpc.OwnerPoweredByTokenSubject, overlaysrpc.OwnerPoweredByTokenRequest{TokenHash: tc.hash})
			require.Equal(t, tc.want, reply.Code, reply.Error)
			require.Equal(t, tc.want == domainrpc.CodeOK, reply.Unified != nil)
		})
	}
}

func TestTemplateAlphaRevocation(t *testing.T) {
	for _, tc := range []struct {
		add      overlaysrpc.OverlayAddTemplateRequest
		settings map[string]any
	}{
		{overlaysrpc.OverlayAddTemplateRequest{Template: "mcsr", Style: "bastion", Instance: true}, map[string]any{"layout": "compact"}},
		{overlaysrpc.OverlayAddTemplateRequest{Template: "pet"}, map[string]any{"animal": "rex"}},
	} {
		t.Run(tc.add.Template, func(t *testing.T) { assertRevoked(t, tc.add, tc.settings) })
	}
}

func assertRevoked(t *testing.T, add overlaysrpc.OverlayAddTemplateRequest, settings map[string]any) {
	t.Helper()
	nc, access := serveLapsing(t)
	user := overlaysrpc.OverlayUserRequest{UserID: "1001"}
	add.OverlayUserRequest = user
	added := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayAddTemplateSubject, add)
	require.Equal(t, domainrpc.CodeOK, added.Code, added.Error)
	ref := overlaysrpc.OverlayRefRequest{OverlayUserRequest: user, ID: added.ID}
	save := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: ref, Revision: added.Revision, Widget: &overlaysrpc.WidgetConfig{Kind: add.Template, Settings: settings}}
	access.now(t)
	for _, tc := range []struct {
		subject string
		req     any
	}{
		{overlaysrpc.OverlayAddTemplateSubject, add}, {overlaysrpc.OverlayRotateSubject, ref}, {overlaysrpc.OverlaySaveSubject, save},
	} {
		reply := request[overlaysrpc.OverlayView](t, nc, tc.subject, tc.req)
		assert.Equal(t, domainrpc.CodeForbidden, reply.Code, tc.subject)
	}
	list := request[overlaysrpc.OverlayListReply](t, nc, overlaysrpc.OverlayListSubject, user)
	assert.Empty(t, list.Overlays)
	view := request[overlaysrpc.OverlayView](t, nc, overlaysrpc.OverlayGetSubject, ref)
	assert.Empty(t, view.Document)
}
