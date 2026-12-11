// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automationsrpc

import (
	"ItsBagelBot/internal/domain/rpc"
	autocore "ItsBagelBot/pkg/automation"
)

type RehearseRequest struct {
	Definition autocore.Definition `json:"definition"`
	Scenario   *autocore.Scenario  `json:"scenario,omitempty"`
	Overrides  autocore.Overrides  `json:"overrides,omitempty"`
	Locale     string              `json:"locale,omitempty"`
}

type RehearseReply struct {
	autocore.Result
	rpc.Refusal
}

const (
	SubjectRehearse = "rpc.automations.rehearse"
	SubjectRun      = "rpc.automations.run"
	SourceDashboard = "dashboard"
)

type RunRequest struct {
	BroadcasterID string            `json:"broadcaster_id"`
	Name          string            `json:"name"`
	Args          map[string]string `json:"args,omitempty"`
	Source        string            `json:"source"`
	RequestID     string            `json:"request_id"`
}

type RunReply struct {
	Accepted bool   `json:"accepted"`
	RunID    string `json:"run_id,omitempty"`
	rpc.Refusal
}
