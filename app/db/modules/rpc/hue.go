// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"ItsBagelBot/app/db/modules/repository"
	huerpc "ItsBagelBot/internal/domain/rpc/hue"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/env/conf"
)

// Dashboard verbs must never echo the connection; only gossip's key.get returns it.
func wireHue(w bus.RPCWiring, creds *repository.HueCreds) error {
	if creds == nil {
		return nil
	}
	dash := env.Get("NATS_MODULES_HUE_SUBJECT_PREFIX", "rpc.modules.hue")
	internal := conf.HueKeyPrefix.Get()
	h := &hueRPC{creds: creds}

	custody := w.Within(custodyBudget)
	if err := errors.Join(
		bus.ServeForUser[huerpc.ConnectionSetRequest, huerpc.ConnectionMutateReply](custody, dash+".set", h.handleSet),
		bus.ServeForUser[huerpc.ConnectionClearRequest, huerpc.ConnectionMutateReply](custody, dash+".clear", h.handleClear),
		bus.ServeForUser[huerpc.ConnectionStatusRequest, huerpc.ConnectionStatusReply](custody, dash+".status", h.handleStatus),
		bus.ServeForUser[huerpc.ConnectionGetRequest, huerpc.ConnectionGetReply](custody, internal+".get", h.handleGet),
		bus.ServeForUser[huerpc.ConnectionRotateRequest, huerpc.ConnectionMutateReply](custody, internal+".rotate", h.handleRotate),
		bus.ServeForUser[huerpc.ConnectionDeadRequest, huerpc.ConnectionMutateReply](custody, internal+".dead", h.handleDead),
	); err != nil {
		return err
	}
	w.Log.Info("hue connection custody enabled", zap.String("dashboard_prefix", dash))
	return nil
}

type hueRPC struct {
	creds *repository.HueCreds
}

func (h *hueRPC) handleSet(ctx context.Context, req huerpc.ConnectionSetRequest, id uint64) (huerpc.ConnectionMutateReply, error) {
	return huerpc.ConnectionMutateReply{}, h.creds.Set(ctx, id, repository.HueConnection{RefreshToken: req.RefreshToken, AppKey: req.AppKey})
}

func (h *hueRPC) handleClear(ctx context.Context, _ huerpc.ConnectionClearRequest, id uint64) (huerpc.ConnectionMutateReply, error) {
	return huerpc.ConnectionMutateReply{}, h.creds.Clear(ctx, id)
}

func (h *hueRPC) handleStatus(ctx context.Context, _ huerpc.ConnectionStatusRequest, id uint64) (huerpc.ConnectionStatusReply, error) {
	status, err := h.creds.Status(ctx, id)
	return huerpc.ConnectionStatusReply{Present: status.Present, NeedsReconnect: status.NeedsReconnect}, err
}

func (h *hueRPC) handleGet(ctx context.Context, _ huerpc.ConnectionGetRequest, id uint64) (huerpc.ConnectionGetReply, error) {
	connection, err := h.creds.Connection(ctx, id)
	if errors.Is(err, repository.ErrNoHueConnection) {
		return huerpc.ConnectionGetReply{}, nil
	}
	return huerpc.ConnectionGetReply{RefreshToken: connection.RefreshToken, AppKey: connection.AppKey}, err
}

func (h *hueRPC) handleRotate(ctx context.Context, req huerpc.ConnectionRotateRequest, id uint64) (huerpc.ConnectionMutateReply, error) {
	return huerpc.ConnectionMutateReply{}, h.creds.Rotate(ctx, id, req.PrevToken, req.NewToken)
}

func (h *hueRPC) handleDead(ctx context.Context, req huerpc.ConnectionDeadRequest, id uint64) (huerpc.ConnectionMutateReply, error) {
	return huerpc.ConnectionMutateReply{}, h.creds.MarkDead(ctx, id, req.Token)
}
