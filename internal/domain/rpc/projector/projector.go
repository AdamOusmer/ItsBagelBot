// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projectorrpc

import "ItsBagelBot/internal/domain/rpc/projection"

type DashboardRequest struct {
	UserID  string                  `json:"user_id"`
	Modules []projection.ModuleView `json:"modules,omitempty"`
}

type StatusRequest struct {
	BroadcasterID string `json:"broadcaster_id"`
}

type StatusReply struct {
	RuntimeAllowed *bool  `json:"runtime_allowed,omitempty"`
	BroadcasterID  string `json:"broadcaster_id"`
	Tier           string `json:"tier"`
	Banned         bool   `json:"banned"`
	Error          string `json:"error,omitempty"`
}

type LiveRequest struct {
	BroadcasterID string `json:"broadcaster_id"`
}

type LiveReply struct {
	BroadcasterID string `json:"broadcaster_id"`
	Live          bool   `json:"live"`
	Known         bool   `json:"known"`
	Version       int64  `json:"version,omitempty"`
	Error         string `json:"error,omitempty"`
}

type LiveListRequest struct{}

type LiveListReply struct {
	IDs   []uint64 `json:"ids"`
	Error string   `json:"error,omitempty"`
}

type StreamInfoRequest struct {
	BroadcasterID string `json:"broadcaster_id"`
}

type StreamInfoReply struct {
	BroadcasterID string `json:"broadcaster_id"`
	Live          bool   `json:"live"`
	Known         bool   `json:"known"`
	Error         string `json:"error,omitempty"`
}
