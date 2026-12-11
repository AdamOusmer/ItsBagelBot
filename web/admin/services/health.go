// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"sync"
	"time"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const healthTimeout = 1500 * time.Millisecond

type ServiceHealth struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	OK    bool   `json:"ok"`
	MS    int64  `json:"ms"`
	Error string `json:"error,omitempty"`
}

type healthProbe struct{ id, label string }

var healthProbes = []healthProbe{
	{"users", "Users"},
	{"admin", "Admin"},
	{"commands", "Commands"},
	{"modules", "Modules"},
	{"loyalty", "Loyalty"},
	{"projector", "Projector"},
	{"sesame", "Sesame"},
	{"gossip", "Gossip"},
	{"ingress", "Ingress"},
	{"outgress", "Outgress"},
	{"transactions", "Transactions"},
	{"notifications", "Notifications"},
}

func (s *Services) probe(ctx context.Context, p healthProbe) ServiceHealth {
	started := time.Now()
	_, err := rpc.Request[any](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Health + "." + p.id, Timeout: healthTimeout})
	result := ServiceHealth{ID: p.id, Label: p.label, OK: err == nil, MS: time.Since(started).Milliseconds()}
	if err != nil {
		result.Error = failureText(err)
	}
	return result
}

func failureText(err error) string {
	if text := err.Error(); text != "" {
		return text
	}
	return "unreachable"
}

func (s *Services) Health(ctx context.Context) []ServiceHealth {
	results := make([]ServiceHealth, len(healthProbes))
	var group sync.WaitGroup
	for i, p := range healthProbes {
		group.Go(func() { results[i] = s.probe(ctx, p) })
	}
	group.Wait()
	return results
}
