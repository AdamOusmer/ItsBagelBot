// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	goveerpc "ItsBagelBot/internal/domain/rpc/govee"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/console/platform/rpc"
)

const (
	KeyInvalid   = "key_invalid"
	KeyUnchecked = "key_unchecked"
)

type GoveeKeyResult struct {
	Error string
	Code  string
}

func (r GoveeKeyResult) OK() bool { return r.Error == "" && r.Code == "" }

func (s *Services) goveeConnection(ctx context.Context, userID string) LightConnection {
	reply, err := rpc.Request[goveerpc.KeyStatusReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.GoveeKey + ".status", Body: goveerpc.KeyStatusRequest{UserID: userID}, Timeout: lightsKeyTimeout})
	return LightConnection{KeyPresent: err == nil && reply.Present, KeyUnknown: err != nil}
}

type GoveeKeys struct {
	svc    *Services
	userID string
}

func (s *Services) GoveeKeys(userID string) GoveeKeys { return GoveeKeys{svc: s, userID: userID} }

func (g GoveeKeys) mutate(ctx context.Context, verb string, body any) (GoveeKeyResult, error) {
	reply, err := rpc.Reply[goveerpc.KeyMutateReply](ctx, g.svc.RPC, rpc.Call{Subject: g.svc.Config.Subjects.GoveeKey + "." + verb, Body: body, Timeout: lightsKeyTimeout})
	if err != nil || reply.Error != "" {
		return GoveeKeyResult{Error: reply.Error}, err
	}
	g.svc.Fabric.Broadcast(ctx, "modules", g.userID)
	return GoveeKeyResult{}, nil
}

func (g GoveeKeys) works(ctx context.Context) string {
	lookup := g.svc.LightStore(catalog.ModGovee, g.userID).lookup("devices", gossiprpc.Request{Fresh: true})
	reply, err := rpc.Reply[gossiprpc.LightDevicesReply](ctx, g.svc.RPC, lookup)
	switch {
	case err != nil:
		return Unreachable
	case reply.Devices != nil:
		return "ok"
	case reply.KeyRejected:
		return "rejected"
	}
	return Unreachable
}

func (g GoveeKeys) Set(ctx context.Context, key string) (GoveeKeyResult, error) {
	set, err := g.mutate(ctx, "set", goveerpc.KeySetRequest{UserID: g.userID, Key: key})
	if err != nil || !set.OK() {
		return set, err
	}
	switch g.works(ctx) {
	case "rejected":
		_, err := g.Clear(ctx)
		return GoveeKeyResult{Code: KeyInvalid}, err
	case Unreachable:
		return GoveeKeyResult{Code: KeyUnchecked}, nil
	}
	return GoveeKeyResult{}, nil
}

func (g GoveeKeys) Clear(ctx context.Context) (GoveeKeyResult, error) {
	return g.mutate(ctx, "clear", goveerpc.KeyClearRequest{UserID: g.userID})
}
