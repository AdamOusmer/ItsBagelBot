// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commandsrpc

import (
	"ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/internal/domain/rpc/projection"
)

type DashboardRequest struct {
	ExpectedID       int      `json:"expected_id,omitempty"`
	ExpectedRev      int      `json:"expected_rev,omitempty"`
	UserID           string   `json:"user_id"`
	Name             string   `json:"name"`
	Aliases          []string `json:"aliases"`
	Response         string   `json:"response"`
	IsActive         bool     `json:"is_active"`
	StreamOnlineOnly bool     `json:"stream_online_only"`
	Perm             string   `json:"perm"`
	Cooldown         uint     `json:"cooldown"`
	UserCooldown     uint     `json:"user_cooldown"`
	AllowedUserID    string   `json:"allowed_user_id"`
	BumpCounter      string   `json:"bump_counter"`
	OriginalName     string   `json:"original_name"`
	RestoreUses      int64    `json:"restore_uses,omitempty"`
}

type DashboardReply struct {
	Command  *projection.CommandView  `json:"command,omitempty"`
	Commands []projection.CommandView `json:"commands"`
	Restored bool                     `json:"restored,omitempty"`
	rpc.Refusal
}

type SetActiveRequest struct {
	ExpectedID  int    `json:"expected_id,omitempty"`
	ExpectedRev int    `json:"expected_rev,omitempty"`
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	IsActive    bool   `json:"is_active"`
}

type SetActiveReply struct {
	Command projection.CommandView `json:"command"`
	rpc.Refusal
}
