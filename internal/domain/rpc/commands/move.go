// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commandsrpc

import (
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/codec"
)

const ModuleMoveSubject = "rpc.internal.modules.command_move"

type MoveRequest struct {
	UserID  string           `json:"user_id"`
	Command DashboardRequest `json:"command"`
	Change  ModuleChange     `json:"change"`
}

type ModuleChange struct {
	FromCommand    bool             `json:"from_command"`
	Enabled        bool             `json:"enabled"`
	AutomationID   string           `json:"automation_id,omitempty"`
	Revision       int64            `json:"revision,omitempty"`
	Name           string           `json:"name,omitempty"`
	Definition     codec.RawMessage `json:"definition,omitempty"`
	Preview        string           `json:"preview,omitempty"`
	Alert          string           `json:"alert,omitempty"`
	Message        string           `json:"message,omitempty"`
	ModuleRevision int              `json:"module_revision,omitempty"`
}

type ModuleMove struct {
	AccountCreatedAt int64        `json:"account_created_at,omitempty"`
	UserID           string       `json:"user_id"`
	Position         int          `json:"position"`
	Change           ModuleChange `json:"change"`
}

type MoveReply struct {
	Position   int                     `json:"position"`
	Applied    bool                    `json:"applied"`
	Rejected   rpc.Code                `json:"rejected,omitempty"`
	Issues     []automation.Issue      `json:"issues,omitempty"`
	Command    *projection.CommandView `json:"command,omitempty"`
	Automation *automation.Automation  `json:"automation,omitempty"`
	Module     *projection.ModuleView  `json:"module,omitempty"`
	rpc.Refusal
}
