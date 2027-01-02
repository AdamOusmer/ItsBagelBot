// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"sync"
	"time"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	trialTimeout = 5 * time.Second
)

type TrialChannel struct {
	BroadcasterID              string   `json:"broadcaster_id"`
	Generation                 string   `json:"generation,omitempty"`
	DisplayName                string   `json:"display_name,omitempty"`
	Enabled                    bool     `json:"enabled"`
	State                      string   `json:"state"`
	Slot                       *int     `json:"slot,omitempty"`
	Error                      string   `json:"error,omitempty"`
	Received                   *int64   `json:"received,omitempty"`
	Decoded                    *int64   `json:"decoded,omitempty"`
	Processed                  *int64   `json:"processed,omitempty"`
	Failed                     *int64   `json:"failed,omitempty"`
	Retried                    *int64   `json:"retried,omitempty"`
	BlockedActions             *int64   `json:"blocked_actions,omitempty"`
	AverageProcessingLatencyNS *float64 `json:"average_processing_latency_ns,omitempty"`
}

type TrialSnapshot struct {
	Version      int            `json:"version"`
	ActiveCount  *int           `json:"active_count,omitempty"`
	MaxChannels  *int           `json:"max_channels,omitempty"`
	SocketTarget *int           `json:"socket_target,omitempty"`
	Trials       []TrialChannel `json:"trials"`
}

type TrialChange struct {
	BroadcasterID string `json:"broadcaster_id"`
	Enabled       *bool  `json:"enabled,omitempty"`
}

type trialReply struct {
	BroadcasterID string `json:"broadcaster_id"`
	State         string `json:"state"`
}

func (s *Services) TrialList(ctx context.Context) (TrialSnapshot, error) {
	snapshot, err := rpc.Request[TrialSnapshot](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.Trials + ".list",
		Timeout: trialTimeout,
	})
	if err != nil {
		return TrialSnapshot{}, err
	}
	counts := make([]map[string]int64, len(snapshot.Trials))
	var group sync.WaitGroup
	for i := range snapshot.Trials {
		group.Go(func() { counts[i] = s.trialCounters(ctx, snapshot.Trials[i].BroadcasterID) })
	}
	group.Wait()
	for i := range snapshot.Trials {
		withTrialCounters(&snapshot.Trials[i], counts[i])
	}
	return snapshot, nil
}

func (s *Services) TrialsOrNil(ctx context.Context) *TrialSnapshot {
	snapshot, err := s.TrialList(ctx)
	if err != nil {
		return nil
	}
	return &snapshot
}

func (s *Services) trialCounters(ctx context.Context, broadcasterID string) map[string]int64 {
	reply, err := rpc.Request[loyaltyrpc.Reply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.Loyalty + "." + loyaltyrpc.VerbCounterTrial,
		Body:    map[string]string{"user_id": broadcasterID},
		Timeout: trialTimeout,
	})
	if err != nil {
		return nil
	}
	counts := make(map[string]int64, len(reply.Counters))
	for _, counter := range reply.Counters {
		if counter.Value < 0 || counter.Value > kit.MaxSafeInteger {
			return nil
		}
		counts[counter.Name] = counter.Value
	}
	return counts
}

func withTrialCounters(row *TrialChannel, counts map[string]int64) {
	if counts == nil {
		return
	}
	count := func(name string) *int64 {
		value := counts["trial_"+name]
		return &value
	}
	failed := *count("failed")
	if row.Failed != nil {
		failed += *row.Failed
	}
	row.Decoded, row.Processed, row.Retried, row.BlockedActions = count("decoded"), count("processed"), count("retried"), count("blocked")
	row.Failed = &failed
	average := 0.0
	if samples := *count("latency_ns_samples"); samples > 0 {
		average = float64(*count("latency_ns_total")) / float64(samples)
	}
	row.AverageProcessingLatencyNS = &average
}

func (s *Services) trialMutate(ctx context.Context, verb string, change TrialChange) error {
	_, err := rpc.Request[trialReply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.Trials + "." + verb,
		Body:    change,
		Timeout: trialTimeout,
	})
	return err
}

func (s *Services) TrialAdd(ctx context.Context, broadcasterID string) error {
	return s.trialMutate(ctx, "add", TrialChange{BroadcasterID: broadcasterID})
}

func (s *Services) TrialRemove(ctx context.Context, broadcasterID string) error {
	return s.trialMutate(ctx, "remove", TrialChange{BroadcasterID: broadcasterID})
}

func (s *Services) TrialSetEnabled(ctx context.Context, broadcasterID string, enabled bool) error {
	return s.trialMutate(ctx, "set_enabled", TrialChange{BroadcasterID: broadcasterID, Enabled: &enabled})
}
