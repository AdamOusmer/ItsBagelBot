// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package drawrpc

import "ItsBagelBot/internal/domain/rpc"

const QueuePrefix = "rpc.draw.queue"

const (
	VerbQueueOpen    = "open"
	VerbQueueClose   = "close"
	VerbQueueNext    = "next"
	VerbQueueRotate  = "rotate"
	VerbQueuePick    = "pick"
	VerbQueueAdd     = "add"
	VerbQueueRemove  = "remove"
	VerbQueueMove    = "move"
	VerbQueueShuffle = "shuffle"
	VerbQueueClear   = "clear"
)

type QueueRequest struct {
	UserID    string   `json:"user_id"`
	Source    string   `json:"source"`
	ActorID   string   `json:"actor_id"`
	ActorName string   `json:"actor_name,omitempty"`
	Access    string   `json:"access,omitempty"`
	Seconds   int      `json:"seconds,omitempty"`
	Count     int      `json:"count,omitempty"`
	Players   []string `json:"players,omitempty"`
	Player    string   `json:"player,omitempty"`
	Login     string   `json:"login,omitempty"`
	Name      string   `json:"name,omitempty"`
	Spot      int64    `json:"spot,omitempty"`
}

func (r QueueRequest) Requested() string { return r.UserID }

type QueueReply struct {
	Done   bool   `json:"done,omitempty"`
	Reason string `json:"reason,omitempty"`
	rpc.Refusal
}
