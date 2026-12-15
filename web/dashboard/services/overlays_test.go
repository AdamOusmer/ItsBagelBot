// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"slices"
	"testing"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

func overlayServices(t *testing.T, subject, reply string) *services.Services {
	t.Helper()
	nc := bustest.NATS(t)
	bustest.Respond(t, nc, subject, reply)
	return &services.Services{
		Config: services.Config{Subjects: services.Subjects{Overlays: "rpc.overlays"}},
		RPC:    rpc.NewClient(nc),
	}
}

var overlaysOwner = &session.Session{UserID: "42"}

func TestOverlayListDropsDocumentsAndKeepsAnEmptyList(t *testing.T) {
	cases := []struct {
		name  string
		reply string
		want  []services.OverlayView
	}{
		{"projects the view", `{"overlays":[{"id":7,"kind":"system","template":"powered","name":"P","revision":9,"document":{"x":1}}]}`,
			[]services.OverlayView{{ID: 7, Kind: "system", Template: "powered", Name: "P", Revision: 9}}},
		{"custom stays outside the dashboard", `{"overlays":[{"id":8,"kind":"custom"}]}`, []services.OverlayView{}},
		{"chatbox stays outside the dashboard", `{"overlays":[{"id":9,"kind":"system","template":"chatbox"}]}`, []services.OverlayView{}},
		{"empty stays a list", `{}`, []services.OverlayView{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := overlayServices(t, "rpc.overlays.overlay.list", c.reply)
			got, err := svc.OverlayList(context.Background(), overlaysOwner)
			if err != nil || !slices.Equal(got, c.want) {
				t.Fatalf("got %v, %v want %v", got, err, c.want)
			}
		})
	}
}

func TestSystemGetFallsBackToTheDefaults(t *testing.T) {
	cases := []struct {
		name  string
		reply string
		want  overlaysrpc.PoweredConfig
		songs overlaysrpc.SongsConfig
	}{
		{"stored config", `{"id":7,"revision":9,"document":{"config":{"every_minutes":30,"show_seconds":8,"directions":["left"],"align":"center"}}}`,
			overlaysrpc.PoweredConfig{EveryMinutes: 30, ShowSeconds: 8, Directions: []overlaysrpc.Direction{"left"}, Align: "center"}, overlaysrpc.DefaultSongsConfig()},
		{"stored songs", `{"id":7,"revision":9,"document":{"songs":{"style":"deck","up_next":false}}}`,
			overlaysrpc.DefaultPoweredConfig(), overlaysrpc.SongsConfig{Style: overlaysrpc.SongStyleDeck}},
		{"retired style keeps settings", `{"id":7,"revision":9,"document":{"songs":{"style":"spectrum","up_next":false,"progress_color":"#112233"}}}`,
			overlaysrpc.DefaultPoweredConfig(), overlaysrpc.SongsConfig{Style: overlaysrpc.SongStyleGlass, ProgressColor: "#112233"}},
		{"no document", `{"id":7,"revision":9}`, overlaysrpc.DefaultPoweredConfig(), overlaysrpc.DefaultSongsConfig()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := overlayServices(t, "rpc.overlays.overlay.get", c.reply)
			got, err := svc.SystemGet(context.Background(), overlaysOwner, 7)
			if seen := [5]any{err, got.Config.EveryMinutes, got.Config.Align, got.Songs, got.Revision}; seen != [5]any{nil, c.want.EveryMinutes, c.want.Align, c.songs, uint64(9)} {
				t.Fatalf("got %+v, %v want %+v %+v", got, err, c.want, c.songs)
			}
		})
	}
}
