// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"ItsBagelBot/app/db/overlays/assets"
	"ItsBagelBot/app/db/overlays/repository"
	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
)

func SubscribeOverlays(w Wiring) error {
	read := w.Within(readBudget)
	return errors.Join(
		bus.ServeForUser(read, overlaysrpc.OverlayListSubject, w.overlayList),
		bus.ServeForUser(read, overlaysrpc.OverlayAddTemplateSubject, w.overlayAdd),
		bus.ServeForUser(read, overlaysrpc.OverlayGetSubject, w.overlayGet),
		bus.ServeForUser(read, overlaysrpc.OverlaySaveSubject, w.overlaySave),
		bus.ServeForUser(read, overlaysrpc.OverlayCreateCustomSubject, w.overlayCreateCustom),
		bus.ServeForUser(read, overlaysrpc.OverlayRotateSubject, w.overlayRotate),
		bus.ServeForUser(read, overlaysrpc.OverlayDeleteSubject, w.overlayDelete),
	)
}

func (w Wiring) overlayList(ctx context.Context, _ overlaysrpc.OverlayUserRequest, id uint64) (overlaysrpc.OverlayListReply, error) {
	list, err := w.visibleOverlays(ctx, id)
	if err != nil {
		return overlaysrpc.OverlayListReply{Refusal: refusal(err)}, nil
	}
	reply := overlaysrpc.OverlayListReply{Overlays: make([]overlaysrpc.OverlayView, len(list))}
	for i, overlay := range list {
		reply.Overlays[i] = overlayView(overlay, "")
		if overlay.Kind == string(overlays.KindSystem) {
			var doc overlays.Document
			if err := codec.Unmarshal(overlay.Document, &doc); err != nil {
				return overlaysrpc.OverlayListReply{}, err
			}
			reply.Overlays[i].Config = doc.Config
			reply.Overlays[i].Songs = doc.Songs
			reply.Overlays[i].Widget = doc.Widget
		}
		reply.Overlays[i].Document = nil
	}
	return reply, nil
}

func (w Wiring) overlayAdd(ctx context.Context, req overlaysrpc.OverlayAddTemplateRequest, id uint64) (overlaysrpc.OverlayView, error) {
	if repository.IsStarter(req.Template) {
		overlay, token, err := w.addStarter(ctx, req.Template, id)
		return overlayReply(overlay, token, err), nil
	}
	if err := w.authorizeSystem(ctx, id, req.Template); err != nil {
		return overlayReply(overlaysrpc.Overlay{}, "", err), nil
	}
	overlay, token, err := w.Repo.AddTemplate(ctx, id, req)
	return overlayReply(overlay, token, err), nil
}

func (w Wiring) addStarter(ctx context.Context, key string, id uint64) (overlaysrpc.Overlay, string, error) {
	if err := w.Assets.RequireAlpha(ctx, id); err != nil {
		return overlaysrpc.Overlay{}, "", err
	}
	return w.Repo.AddStarter(ctx, id, key)
}

func (w Wiring) overlayGet(ctx context.Context, req overlaysrpc.OverlayRefRequest, id uint64) (overlaysrpc.OverlayView, error) {
	overlay, err := w.Repo.GetOverlay(ctx, id, req.ID)
	if err == nil && alphaOnly(overlay) {
		overlay.Document, err = w.alphaDocument(ctx, id, overlay.Document)
	}
	return overlayReply(overlay, "", err), nil
}

func (w Wiring) visibleOverlays(ctx context.Context, id uint64) ([]overlaysrpc.Overlay, error) {
	list, err := w.Repo.ListOverlays(ctx, id)
	if err != nil || !slices.ContainsFunc(list, ranked) {
		return list, err
	}
	err = w.Assets.RequireAlpha(ctx, id)
	if errors.Is(err, assets.ErrAlphaRequired) {
		return slices.DeleteFunc(list, ranked), nil
	}
	return list, err
}

func ranked(overlay overlaysrpc.Overlay) bool {
	return overlay.Template == string(overlays.TemplateMCSR)
}
func (w Wiring) authorizeSystem(ctx context.Context, id uint64, template string) error {
	if overlays.Allowed(overlays.KindSystem, overlays.Template(template), false) {
		return nil
	}
	return w.Assets.RequireAlpha(ctx, id)
}
func alphaOnly(overlay overlaysrpc.Overlay) bool {
	return !overlays.Allowed(overlays.Kind(overlay.Kind), overlays.Template(overlay.Template), false)
}

func (w Wiring) alphaDocument(ctx context.Context, id uint64, document codec.RawMessage) (codec.RawMessage, error) {
	err := w.Assets.RequireAlpha(ctx, id)
	if errors.Is(err, assets.ErrAlphaRequired) {
		return nil, nil
	}
	return document, err
}

func (w Wiring) overlaySave(ctx context.Context, req overlaysrpc.OverlaySaveRequest, id uint64) (overlaysrpc.OverlayView, error) {
	if len(req.Document) > 0 && req.ID == 0 {
		overlay, token, err := w.createCustom(ctx, req.Document, id)
		return overlayReply(overlay, token, err), nil
	}
	if len(req.Document) > 0 {
		overlay, err := w.saveCustom(ctx, req, id)
		return overlayReply(overlay, "", err), nil
	}
	if req.Widget != nil {
		if err := w.authorizeSystem(ctx, id, req.Widget.Kind); err != nil {
			return overlayReply(overlaysrpc.Overlay{}, "", err), nil
		}
	}
	overlay, err := w.Repo.SaveOverlay(ctx, id, req)
	return overlayReply(overlay, "", err), nil
}

func (w Wiring) saveCustom(ctx context.Context, req overlaysrpc.OverlaySaveRequest, id uint64) (overlaysrpc.Overlay, error) {
	if err := w.Assets.RequireAlpha(ctx, id); err != nil {
		return overlaysrpc.Overlay{}, err
	}
	return w.Repo.SaveCustom(ctx, id, repository.CustomSave{ID: req.ID, Revision: req.Revision, Document: req.Document})
}

func (w Wiring) overlayCreateCustom(ctx context.Context, req overlaysrpc.OverlayCreateCustomRequest, id uint64) (overlaysrpc.OverlayView, error) {
	overlay, token, err := w.createCustom(ctx, req.Document, id)
	return overlayReply(overlay, token, err), nil
}

func (w Wiring) createCustom(ctx context.Context, raw codec.RawMessage, id uint64) (overlaysrpc.Overlay, string, error) {
	if err := w.Assets.RequireAlpha(ctx, id); err != nil {
		return overlaysrpc.Overlay{}, "", err
	}
	doc, err := overlays.Parse(raw)
	if err != nil {
		return overlaysrpc.Overlay{}, "", fmt.Errorf("%w: %w", repository.ErrInvalidDocument, err)
	}
	return w.Repo.CreateCustom(ctx, id, doc)
}

func (w Wiring) overlayRotate(ctx context.Context, req overlaysrpc.OverlayRefRequest, id uint64) (overlaysrpc.OverlayView, error) {
	if err := w.authorizeRotation(ctx, id, req.ID); err != nil {
		return overlayReply(overlaysrpc.Overlay{}, "", err), nil
	}
	overlay, token, err := w.Repo.RotateOverlay(ctx, id, req.ID)
	return overlayReply(overlay, token, err), nil
}

func (w Wiring) authorizeRotation(ctx context.Context, id, overlayID uint64) error {
	overlay, err := w.Repo.GetOverlay(ctx, id, overlayID)
	if err != nil || !alphaOnly(overlay) {
		return err
	}
	return w.Assets.RequireAlpha(ctx, id)
}

func (w Wiring) overlayDelete(ctx context.Context, req overlaysrpc.OverlayRefRequest, id uint64) (overlaysrpc.OverlayView, error) {
	return overlaysrpc.OverlayView{Refusal: refusal(w.Repo.DeleteOverlay(ctx, id, req.ID))}, nil
}

func (w Wiring) ownerUnified(ctx context.Context, hash overlaysrpc.TokenHash) overlaysrpc.OwnerPoweredReply {
	overlay, err := w.Repo.OverlayByHash(ctx, hash)
	if err != nil {
		return overlaysrpc.OwnerPoweredReply{Refusal: refusal(err)}
	}
	return overlaysrpc.OwnerPoweredReply{Unified: &overlay}
}

// A conflict carries the stored document and revision so the editor can reconcile.
func overlayReply(overlay overlaysrpc.Overlay, token string, err error) overlaysrpc.OverlayView {
	if errors.Is(err, repository.ErrRevisionConflict) && overlay.ID != 0 {
		view := overlayView(overlay, "")
		view.Refusal = refusal(err)
		return view
	}
	if err != nil {
		return overlaysrpc.OverlayView{Refusal: refusal(err)}
	}
	return overlayView(overlay, token)
}

func overlayView(overlay overlaysrpc.Overlay, token string) overlaysrpc.OverlayView {
	view := overlaysrpc.OverlayView{
		ID: overlay.ID, Kind: overlay.Kind, Template: overlay.Template, Name: overlay.Name,
		Revision: overlay.Revision, Document: overlay.Document,
	}
	if token != "" {
		view.URL = overlaysrpc.OverlayURLPrefix + token
	}
	return view
}
