// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strings"
	"time"

	"ItsBagelBot/internal/domain/invalidate"
	fetchkeyrpc "ItsBagelBot/internal/domain/rpc/fetchkey"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

const fetchTestTimeout = 8 * time.Second

type FetchList struct {
	Defs []fetchkeyrpc.FetchView `json:"defs"`
	Keys []fetchkeyrpc.KeyView   `json:"keys"`
}

type FetchDefInput struct {
	Name         string
	URL          string
	JSONPath     []string
	IsActive     bool
	KeyLabel     string
	OriginalName string
}

type FetchTestReply struct {
	Status string   `json:"status"`
	Values []string `json:"values"`
	MS     int      `json:"ms"`
	Sample string   `json:"sample"`
}

func fetchesKey(userID twitchID) string { return fabric.FamilyFetches.Key(userID) }

func (s *Services) FetchList(ctx context.Context, userID twitchID, fresh bool) (FetchList, error) {
	if fresh {
		s.Fabric.Invalidate(fetchesKey(userID))
	}
	return fabric.ReadKey(ctx, s.Fabric, fetchesKey(userID), fabric.PolicyEntity, func(ctx context.Context) (FetchList, error) {
		reply, err := rpc.Request[fetchkeyrpc.FetchListReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + ".fetch_list", Body: fetchkeyrpc.FetchListRequest{UserID: userID}, Timeout: rpc.ReadTimeout})
		list := FetchList{Defs: reply.Fetches, Keys: reply.Keys}
		if list.Defs == nil {
			list.Defs = []fetchkeyrpc.FetchView{}
		}
		if list.Keys == nil {
			list.Keys = []fetchkeyrpc.KeyView{}
		}
		return list, err
	})
}

func (s *Services) writeFetches(ctx context.Context, userID, verb string, body any) error {
	_, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + "." + verb, Body: body, Timeout: rpc.WriteTimeout})
	if err != nil {
		return err
	}
	s.Fabric.Broadcast(ctx, invalidate.ScopeFetches, userID)
	return nil
}

func (s *Services) FetchDefUpsert(ctx context.Context, userID twitchID, def FetchDefInput) (FetchList, error) {
	body := fetchkeyrpc.FetchDefSetRequest{UserID: userID, Name: def.Name, OriginalName: def.OriginalName, URL: def.URL, JSONPath: def.JSONPath, KeyLabel: def.KeyLabel, IsActive: def.IsActive}
	if err := s.writeFetches(ctx, userID, "fetch_set_def", body); err != nil {
		return FetchList{}, err
	}
	list, err := s.FetchList(ctx, userID, false)
	if err != nil {
		return FetchList{Defs: []fetchkeyrpc.FetchView{}, Keys: []fetchkeyrpc.KeyView{}}, nil
	}
	return list, nil
}

func (s *Services) FetchDefDelete(ctx context.Context, userID, name string) error {
	return s.writeFetches(ctx, userID, "fetch_delete", fetchkeyrpc.FetchDeleteRequest{UserID: userID, Kind: "def", Name: name})
}

func (s *Services) FetchKeyDelete(ctx context.Context, userID, label string) error {
	return s.writeFetches(ctx, userID, "fetch_delete", fetchkeyrpc.FetchDeleteRequest{UserID: userID, Kind: "key", Label: label})
}

func (s *Services) FetchKeySet(ctx context.Context, userID, label, value string) (string, error) {
	reply, err := rpc.Request[fetchkeyrpc.FetchKeySetReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + ".fetch_set_key", Body: fetchkeyrpc.FetchKeySetRequest{UserID: userID, Label: label, Value: value}, Timeout: rpc.WriteTimeout})
	if err != nil {
		return "", err
	}
	s.Fabric.Broadcast(ctx, invalidate.ScopeFetches, userID)
	return reply.Last4, nil
}

func fetchStatusOf(raw gossiprpc.FetchStatus) string {
	switch status := gossiprpc.FetchStatus(strings.ToLower(string(raw))); status {
	case gossiprpc.FetchOK, gossiprpc.FetchDenied, gossiprpc.FetchLimited, gossiprpc.FetchUpstreamError, gossiprpc.FetchTimeout, gossiprpc.FetchBadDef:
		return string(status)
	}
	return string(gossiprpc.FetchUpstreamError)
}

func (s *Services) FetchRehearse(ctx context.Context, userID twitchID, def FetchDefInput) (FetchTestReply, error) {
	body := gossiprpc.Request{
		ChannelID: userID,
		Def:       &gossiprpc.FetchDef{Name: def.Name, URL: def.URL, JSONPath: def.JSONPath, KeyLabel: def.KeyLabel, IsActive: true},
		DryRun:    true,
		Fresh:     true,
	}
	reply, err := rpc.Request[gossiprpc.CustomFetchReply](ctx, s.RPC, rpc.Call{Subject: gossiprpc.Subject(s.Config.Subjects.Gossip, "custom", "fetch"), Body: body, Timeout: fetchTestTimeout})
	if err != nil {
		return FetchTestReply{}, err
	}
	values := reply.Values
	if values == nil {
		values = []string{}
	}
	return FetchTestReply{Status: fetchStatusOf(reply.Status), Values: values, MS: reply.MS, Sample: reply.Sample}, nil
}
