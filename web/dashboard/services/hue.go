// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	huerpc "ItsBagelBot/internal/domain/rpc/hue"

	"ItsBagelBot/web/console/platform/rpc"
)

const hueExchangeLimit = 16 * time.Second

func (s *Services) hueConnection(ctx context.Context, userID string) LightConnection {
	reply, err := rpc.Request[huerpc.ConnectionStatusReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.HueKey + ".status", Body: huerpc.ConnectionStatusRequest{UserID: userID}, Timeout: lightsKeyTimeout})
	return LightConnection{KeyPresent: err == nil && reply.Present, KeyUnknown: err != nil, NeedsReconnect: reply.NeedsReconnect}
}

func (s *Services) HueExchange(ctx context.Context, userID, code string) (gossiprpc.HueExchangeReply, error) {
	request := gossiprpc.Request{ChannelID: userID, Code: code}
	return rpc.Reply[gossiprpc.HueExchangeReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Gossip + ".hue.exchange", Body: request, Timeout: hueExchangeLimit})
}

func (s *Services) HueConnect(ctx context.Context, request huerpc.ConnectionSetRequest) error {
	return s.changeHue(ctx, request.UserID, rpc.Call{Subject: s.Config.Subjects.HueKey + ".set", Body: request, Timeout: lightsKeyTimeout})
}

func (s *Services) HueDisconnect(ctx context.Context, userID string) error {
	return s.changeHue(ctx, userID, rpc.Call{Subject: s.Config.Subjects.HueKey + ".clear", Body: huerpc.ConnectionClearRequest{UserID: userID}, Timeout: lightsKeyTimeout})
}

func (s *Services) changeHue(ctx context.Context, userID string, call rpc.Call) error {
	if _, err := rpc.Request[huerpc.ConnectionMutateReply](ctx, s.RPC, call); err != nil {
		return err
	}
	s.Fabric.Broadcast(ctx, "modules", userID)
	return nil
}
