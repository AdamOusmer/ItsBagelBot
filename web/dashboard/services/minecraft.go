// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"regexp"
	"strings"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const uuidLookupTimeout = 3 * time.Second

var (
	undashedUUID = regexp.MustCompile(`(?i)^[0-9a-f]{32}$`)
	dashedUUID   = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

func canonicalMinecraftUUID(value string) string {
	s := strings.TrimSpace(value)
	if dashedUUID.MatchString(s) {
		s = strings.ReplaceAll(s, "-", "")
	}
	if !undashedUUID.MatchString(s) {
		return ""
	}
	return strings.ToLower(s)
}

func (s *Services) resolveMinecraftUUID(ctx context.Context, account string, premium bool) string {
	if typed := canonicalMinecraftUUID(account); typed != "" {
		return typed
	}
	reply, err := rpc.Request[gossiprpc.HypixelUUIDReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Gossip + ".hypixel.uuid", Body: gossiprpc.Request{Account: account, IsPremium: premium}, Timeout: uuidLookupTimeout})
	if err != nil {
		return ""
	}
	return canonicalMinecraftUUID(reply.UUID)
}

func (s *Services) storedLinkedUUID(ctx context.Context, userID, modID, account string) string {
	blob, err := s.ReadModuleBlob(ctx, userID, modID)
	if err != nil {
		return ""
	}
	name, _ := blob.Configs["account"].(string)
	if !strings.EqualFold(strings.TrimSpace(name), account) {
		return ""
	}
	uuid, _ := blob.Configs["accountUuid"].(string)
	return canonicalMinecraftUUID(uuid)
}

func linksMinecraftUUID(id string) bool {
	return id == catalog.ModUrchin || id == catalog.ModMcsr
}

type LinkedUUIDRequest struct {
	UserID  string
	Premium func() bool
}

func (s *Services) AttachLinkedUUID(ctx context.Context, def catalog.ModuleDef, config map[string]string, req LinkedUUIDRequest) map[string]string {
	if !linksMinecraftUUID(def.ID) {
		return config
	}
	account, present := config["account"]
	if !present {
		delete(config, "accountUuid")
		return config
	}
	account = strings.TrimSpace(account)
	config["account"] = account
	if account == "" {
		config["accountUuid"] = ""
		return config
	}
	uuid := s.resolveMinecraftUUID(ctx, account, req.Premium())
	if uuid == "" {
		uuid = s.storedLinkedUUID(ctx, req.UserID, def.ID, account)
	}
	config["accountUuid"] = uuid
	return config
}
