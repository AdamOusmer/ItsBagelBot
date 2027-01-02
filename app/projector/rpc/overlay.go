// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"strconv"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/overlays"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus"
)

type overlayEntry struct {
	overlay overlaysrpc.Overlay
	found   bool
}

func (s *poweredRPC) handleOverlayResolve(ctx context.Context, req overlaysrpc.OverlayResolveRequest) overlaysrpc.OverlayResolveReply {
	lookup, ok := s.lookupOf(req)
	if !ok {
		return overlayNotFound()
	}
	entry, err := s.overlays.GetOrLoad(ctx, lookup.key, lookup.load)
	if err != nil {
		return overlaysrpc.OverlayResolveReply{Refusal: domainrpc.Fail(err)}
	}
	if !entry.found {
		return overlayNotFound()
	}
	premium, err := s.premiumOf(ctx, entry.overlay.UserID)
	if err != nil {
		return overlaysrpc.OverlayResolveReply{Refusal: domainrpc.Fail(err)}
	}
	alpha, err := s.alphaOf(ctx, entry.overlay.UserID)
	if err != nil {
		return overlaysrpc.OverlayResolveReply{Refusal: domainrpc.Fail(err)}
	}
	return resolveReply(entry.overlay, premium, alpha)
}

func resolveReply(o overlaysrpc.Overlay, premium, alpha bool) overlaysrpc.OverlayResolveReply {
	reply := overlaysrpc.OverlayResolveReply{
		UserID: o.UserID, OverlayID: o.ID, Kind: o.Kind, Template: o.Template,
		Revision: o.Revision, Generation: o.Generation, Premium: premium,
		Allowed: overlays.Allowed(overlays.Kind(o.Kind), overlays.Template(o.Template), alpha), Usage: overlays.UsageOf(o.Document, nil),
	}
	if reply.Allowed {
		reply.Document = o.Document
	}
	return reply
}

func overlayNotFound() overlaysrpc.OverlayResolveReply {
	return overlaysrpc.OverlayResolveReply{Refusal: domainrpc.Refused(domainrpc.CodeNotFound, "overlay not found")}
}

type overlayLookup struct {
	key  string
	load func(context.Context) (overlayEntry, error)
}

func (s *poweredRPC) lookupOf(req overlaysrpc.OverlayResolveRequest) (overlayLookup, bool) {
	if req.TokenHash.Valid() {
		return overlayLookup{key: string(req.TokenHash), load: func(ctx context.Context) (overlayEntry, error) {
			return s.loadOverlay(ctx, req.TokenHash)
		}}, true
	}
	userID, err := strconv.ParseUint(req.UserID, 10, 64)
	if err != nil || req.Template == "" {
		return overlayLookup{}, false
	}
	owner := overlaysrpc.OwnerPoweredByTokenRequest{UserID: req.UserID, Template: req.Template}
	return overlayLookup{key: overlaysrpc.OwnerKey(userID, req.Template), load: func(ctx context.Context) (overlayEntry, error) {
		return s.ownerOverlay(ctx, owner)
	}}, true
}

func (s *poweredRPC) loadOverlay(ctx context.Context, hash overlaysrpc.TokenHash) (overlayEntry, error) {
	overlay, found, err := s.store.OverlayByHash(ctx, hash)
	if err != nil || found {
		return overlayEntry{overlay: overlay, found: found}, err
	}
	entry, err := s.ownerOverlay(ctx, overlaysrpc.OwnerPoweredByTokenRequest{TokenHash: hash})
	if err != nil || !entry.found {
		return entry, err
	}
	if _, err := s.store.FoldOverlay(ctx, data.OverlayChangedDTO{Overlay: entry.overlay}); err != nil {
		return overlayEntry{}, err
	}
	return entry, nil
}

func (s *poweredRPC) ownerOverlay(ctx context.Context, req overlaysrpc.OwnerPoweredByTokenRequest) (overlayEntry, error) {
	reply, err := bus.RequestJSONTimeout[overlaysrpc.OwnerPoweredReply](ctx, s.nc, overlaysrpc.OwnerPoweredByTokenSubject, req, poweredOwnerTimeout)
	if bus.NotFoundReply(err) {
		return overlayEntry{}, nil
	}
	if err != nil || reply.Unified == nil {
		return overlayEntry{}, err
	}
	return overlayEntry{overlay: *reply.Unified, found: true}, nil
}
