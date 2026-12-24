// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package outgress

import (
	"time"

	"ItsBagelBot/internal/domain/rpc"
)

type FollowageRequest struct {
	BroadcasterID string `json:"broadcaster_id"`
	TargetID      string `json:"target_id,omitempty"`
	TargetLogin   string `json:"target_login,omitempty"`
	Trial         bool   `json:"trial,omitempty"`
}

type FollowageReply struct {
	TargetID         string    `json:"target_id,omitempty"`
	UserFound        bool      `json:"user_found"`
	Following        bool      `json:"following"`
	MissingScope     bool      `json:"missing_scope,omitempty"`
	FollowedAt       time.Time `json:"followed_at,omitempty"`
	Error            string    `json:"error,omitempty"`
	RetryAtUnixMilli int64     `json:"retry_at_unix_milli,omitempty"`
}

const MaxUserLookup = 100

type AccountAgeRequest struct {
	TargetLogins []string `json:"target_logins,omitempty"`
	TargetID     string   `json:"target_id,omitempty"`
	TargetLogin  string   `json:"target_login,omitempty"`
}

type AccountAgeReply struct {
	ViewerIDs        map[string]string `json:"viewer_ids,omitempty"`
	TargetID         string            `json:"target_id,omitempty"`
	Login            string            `json:"login,omitempty"`
	DisplayName      string            `json:"display_name,omitempty"`
	UserFound        bool              `json:"user_found"`
	CreatedAt        time.Time         `json:"created_at,omitempty"`
	Error            string            `json:"error,omitempty"`
	RetryAtUnixMilli int64             `json:"retry_at_unix_milli,omitempty"`
}

type UptimeRequest struct {
	BroadcasterID string `json:"broadcaster_id"`
}

type UptimeReply struct {
	Live      bool      `json:"live"`
	StartedAt time.Time `json:"started_at,omitempty"`
	Error     string    `json:"error,omitempty"`
}

type StreamInfoRequest struct {
	BroadcasterID       string `json:"broadcaster_id,omitempty"`
	TargetLogin         string `json:"target_login,omitempty"`
	CallerBroadcasterID string `json:"caller_broadcaster_id,omitempty"`
}

type StreamInfoReply struct {
	UserFound   bool      `json:"user_found"`
	Live        bool      `json:"live"`
	Title       string    `json:"title,omitempty"`
	GameName    string    `json:"game_name,omitempty"`
	ViewerCount int       `json:"viewer_count,omitempty"`
	StartedAt   time.Time `json:"started_at,omitempty"`
	Error       string    `json:"error,omitempty"`
}

type ChannelCountsRequest struct {
	BroadcasterID string `json:"broadcaster_id"`
}

type ChannelCountsReply struct {
	Followers   int    `json:"followers"`
	FollowersOK bool   `json:"followers_ok"`
	Subs        int    `json:"subs"`
	SubsOK      bool   `json:"subs_ok"`
	Error       string `json:"error,omitempty"`
}

type ExtensionTokenRequest struct {
	Token string `json:"token"`
}

type ExtensionViewerReply struct {
	ChannelID uint64 `json:"channel_id,omitempty"`
	ViewerID  string `json:"viewer_id,omitempty"`
	rpc.Refusal
}

type ExtensionReceiptReply struct {
	TransactionID string `json:"transaction_id,omitempty"`
	SKU           string `json:"sku,omitempty"`
	DisplayName   string `json:"display_name,omitempty"`
	rpc.Refusal
}
