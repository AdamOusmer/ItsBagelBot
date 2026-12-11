// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/nats-io/nats.go"

	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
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

func TestCustomGetIsNilForASystemOverlay(t *testing.T) {
	svc := overlayServices(t, "rpc.overlays.overlay.get", `{"id":8,"kind":"system","name":"x","revision":1}`)
	got, err := svc.CustomGet(context.Background(), overlaysOwner, 8)
	if err != nil || got != nil {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestCustomSaveReturnsTheHeldDocumentOnConflict(t *testing.T) {
	svc := overlayServices(t, "rpc.overlays.overlay.save", `{"id":8,"kind":"custom","name":"A","revision":5,"document":{"rev":5},"error":"conflict","code":"conflict"}`)
	_, current, err := svc.CustomSave(context.Background(), overlaysOwner, services.CustomSave{ID: 8, Document: overlays.Document{Rev: 3}})
	if current == nil {
		t.Fatalf("no held document, err %v", err)
	}
	if rpc.CodeOf(err) != rpc.CodeConflict || current.Revision != 5 {
		t.Fatalf("current %+v, err %v", current, err)
	}
}

func TestFeedControlNamesTheChannelAndTheActor(t *testing.T) {
	nc := bustest.NATS(t)
	seen := make(chan string, 1)
	sub, err := nc.Subscribe("rpc.overlays.feed.control", func(msg *nats.Msg) {
		seen <- string(msg.Data)
		_ = msg.Respond([]byte(`{"control":{"paused":true,"muted":false,"skip":0},"subathon":{}}`))
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sub.Unsubscribe() })
	svc := &services.Services{Config: services.Config{Subjects: services.Subjects{Overlays: "rpc.overlays"}}, RPC: rpc.NewClient(nc)}

	state, err := svc.FeedControl(context.Background(), overlaysOwner, overlaysrpc.FeedPause, overlaysrpc.FeedControlArgs{})
	body := <-seen
	observed := []bool{err == nil, state.Control.Paused, strings.Contains(body, `"user_id":"42"`), strings.Contains(body, `"actor":"42"`)}
	if slices.Contains(observed, false) {
		t.Fatalf("state %+v, err %v, body %s", state, err, body)
	}
}

func TestRelayUploadPartForwardsTheBodyAndTheServiceAnswer(t *testing.T) {
	var gotPath, gotQuery, gotBody string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		gotPath, gotQuery, gotBody = r.URL.Path, r.URL.RawQuery, string(data)
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		_, _ = w.Write([]byte(`{"error":"too_large"}`))
	}))
	t.Cleanup(upstream.Close)

	part := services.UploadPart{Kind: services.UploadAssets, Ticket: "T1T1T1T1T1T1T1T1.sig", Query: "part=2", Size: 3, Body: strings.NewReader("abc")}
	status, body, err := (&services.Services{Config: services.Config{OverlaysInternal: services.OverlaysInternal{URL: upstream.URL}}}).RelayUploadPart(context.Background(), part)
	want := []string{"/assets/T1T1T1T1T1T1T1T1.sig", "part=2", "abc", `{"error":"too_large"}`}
	got := []string{gotPath, gotQuery, gotBody, string(body)}
	if relayed := []bool{err == nil, status == http.StatusRequestEntityTooLarge, slices.Equal(got, want)}; slices.Contains(relayed, false) {
		t.Fatalf("status %d err %v got %v", status, err, got)
	}
}
