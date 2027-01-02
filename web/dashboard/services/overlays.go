// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"slices"

	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
)

type OverlayView struct {
	Widget   *overlaysrpc.WidgetConfig  `json:"widget,omitempty"`
	Config   *overlaysrpc.PoweredConfig `json:"config,omitempty"`
	Songs    *overlaysrpc.SongsConfig   `json:"songs,omitempty"`
	ID       uint64                     `json:"id"`
	Kind     string                     `json:"kind"`
	Template string                     `json:"template,omitempty"`
	Name     string                     `json:"name"`
	Revision uint64                     `json:"revision"`
	URL      string                     `json:"url,omitempty"`
}

type SystemSettings struct {
	Widget   *overlaysrpc.WidgetConfig `json:"widget,omitempty"`
	ID       uint64                    `json:"id"`
	Config   overlaysrpc.PoweredConfig `json:"config"`
	Songs    overlaysrpc.SongsConfig   `json:"songs"`
	Revision uint64                    `json:"revision"`
}

type SystemSave struct {
	Widget   *overlaysrpc.WidgetConfig `json:"widget,omitempty"`
	ID       uint64
	Config   overlaysrpc.PoweredConfig
	Songs    overlaysrpc.SongsConfig
	Revision uint64
}

func (s *Services) overlaySubject(verb string) string { return s.Config.Subjects.Overlays + "." + verb }

func overlayOwner(cur *session.Session) overlaysrpc.OverlayUserRequest {
	return overlaysrpc.OverlayUserRequest{UserID: cur.EffectiveID()}
}

func overlayRef(cur *session.Session, id uint64) overlaysrpc.OverlayRefRequest {
	return overlaysrpc.OverlayRefRequest{OverlayUserRequest: overlayOwner(cur), ID: id}
}

func displaySongs(songs *overlaysrpc.SongsConfig) *overlaysrpc.SongsConfig {
	if songs == nil || slices.Contains(overlaysrpc.SongStyles(), songs.Style) {
		return songs
	}
	fallback := *songs
	fallback.Style = overlaysrpc.DefaultSongsConfig().Style
	return &fallback
}

func SupportsOverlayTemplate(template overlays.Template) bool {
	return slices.Contains([]overlays.Template{overlays.TemplatePowered, overlays.TemplateSongs, overlays.TemplateMCSR, overlays.TemplatePet}, template)
}

func dashboardOverlay(wire overlaysrpc.OverlayView) bool {
	return wire.Kind == string(overlays.KindSystem) && SupportsOverlayTemplate(overlays.Template(wire.Template))
}

func overlayViewOf(wire overlaysrpc.OverlayView) OverlayView {
	return OverlayView{Widget: wire.Widget, Config: wire.Config, Songs: displaySongs(wire.Songs), ID: wire.ID, Kind: wire.Kind, Template: wire.Template, Name: wire.Name, Revision: wire.Revision, URL: wire.URL}
}

type systemDocument struct {
	Widget *overlaysrpc.WidgetConfig  `json:"widget"`
	Config *overlaysrpc.PoweredConfig `json:"config"`
	Songs  *overlaysrpc.SongsConfig   `json:"songs"`
}

func systemSettingsOf(wire overlaysrpc.OverlayView) SystemSettings {
	settings := SystemSettings{ID: wire.ID, Revision: wire.Revision, Config: overlaysrpc.DefaultPoweredConfig(), Songs: overlaysrpc.DefaultSongsConfig()}
	var document systemDocument
	if len(wire.Document) == 0 || codec.Unmarshal(wire.Document, &document) != nil {
		return settings
	}
	settings.Widget = document.Widget
	if document.Config != nil {
		settings.Config = *document.Config
	}
	if document.Songs != nil {
		settings.Songs = *displaySongs(document.Songs)
	}
	return settings
}

func (s *Services) OverlayList(ctx context.Context, cur *session.Session) ([]OverlayView, error) {
	reply, err := rpc.Request[overlaysrpc.OverlayListReply](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("overlay.list"), Body: overlayOwner(cur), Timeout: rpc.ReadTimeout})
	views := make([]OverlayView, 0, len(reply.Overlays))
	for _, wire := range reply.Overlays {
		if dashboardOverlay(wire) {
			views = append(views, overlayViewOf(wire))
		}
	}
	return views, err
}

func (s *Services) overlayWrite(ctx context.Context, verb string, payload any) (overlaysrpc.OverlayView, error) {
	return rpc.Request[overlaysrpc.OverlayView](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject(verb), Body: payload, Timeout: rpc.WriteTimeout})
}

func (s *Services) OverlayAddTemplate(ctx context.Context, cur *session.Session, req overlaysrpc.OverlayAddTemplateRequest) (OverlayView, error) {
	req.OverlayUserRequest = overlayOwner(cur)
	wire, err := s.overlayWrite(ctx, "overlay.add_template", req)
	return overlayViewOf(wire), err
}

func (s *Services) changeSystemLink(ctx context.Context, cur *session.Session, id uint64, verb string) (OverlayView, error) {
	item, err := s.overlayRead(ctx, cur, id)
	if err != nil {
		return OverlayView{}, err
	}
	if !dashboardOverlay(item) {
		return OverlayView{}, errors.New("unavailable overlay")
	}
	wire, err := s.overlayWrite(ctx, verb, overlayRef(cur, id))
	return overlayViewOf(wire), err
}

func (s *Services) OverlayRotate(ctx context.Context, cur *session.Session, id uint64) (OverlayView, error) {
	return s.changeSystemLink(ctx, cur, id, "overlay.rotate")
}

func (s *Services) OverlayDelete(ctx context.Context, cur *session.Session, id uint64) error {
	_, err := s.changeSystemLink(ctx, cur, id, "overlay.delete")
	return err
}

func (s *Services) overlayRead(ctx context.Context, cur *session.Session, id uint64) (overlaysrpc.OverlayView, error) {
	return rpc.Request[overlaysrpc.OverlayView](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("overlay.get"), Body: overlayRef(cur, id), Timeout: rpc.ReadTimeout})
}

func (s *Services) SystemGet(ctx context.Context, cur *session.Session, id uint64) (SystemSettings, error) {
	wire, err := s.overlayRead(ctx, cur, id)
	return systemSettingsOf(wire), err
}

func (s *Services) SystemSave(ctx context.Context, cur *session.Session, save SystemSave) (SystemSettings, error) {
	request := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: overlayRef(cur, save.ID), Widget: save.Widget, Config: save.Config, Songs: save.Songs, Revision: save.Revision}
	wire, err := s.overlayWrite(ctx, "overlay.save", request)
	return systemSettingsOf(wire), err
}
