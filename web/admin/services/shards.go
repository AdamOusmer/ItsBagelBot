// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"ItsBagelBot/web/dashboard/platform/fabric"
	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	shardTimeout  = 5 * time.Second
	shardCacheID  = "snapshot"
	emptyShardRaw = `{"generated_at":"","reporter":"","nodes":[],"shard_count":0,"shards":[],"desired_count":0,"target":0,"min_shards":0,"max_shards":0,"autoscale":false}`
)

var shardKey = fabric.Key[ShardSnapshot]{Prefix: "shards", Policy: fabric.PolicyLive}

type ShardSnapshot struct {
	DesiredCount int
	Autoscale    bool
	raw          json.RawMessage
}

func (s *ShardSnapshot) UnmarshalJSON(data []byte) error {
	var head struct {
		DesiredCount int  `json:"desired_count"`
		Autoscale    bool `json:"autoscale"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	*s = ShardSnapshot{DesiredCount: head.DesiredCount, Autoscale: head.Autoscale, raw: bytes.Clone(data)}
	return nil
}

func EmptyShardSnapshot() ShardSnapshot {
	return ShardSnapshot{raw: json.RawMessage(emptyShardRaw)}
}

func (s ShardSnapshot) MarshalJSON() ([]byte, error) {
	if len(s.raw) == 0 {
		return []byte("null"), nil
	}
	return s.raw, nil
}

type ShardFleet struct {
	Snapshot ShardSnapshot `json:"snapshot"`
	Degraded bool          `json:"degraded"`
}

func (s *Services) ShardSnapshot(ctx context.Context) (ShardSnapshot, error) {
	return fabric.Read(ctx, s.Fabric, shardKey, shardCacheID, func(ctx context.Context) (ShardSnapshot, error) {
		return rpc.Request[ShardSnapshot](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Shards, Timeout: shardTimeout})
	})
}

func (s *Services) ShardFleet(ctx context.Context) ShardFleet {
	snapshot, err := s.ShardSnapshot(ctx)
	if err != nil {
		return ShardFleet{Snapshot: EmptyShardSnapshot(), Degraded: true}
	}
	return ShardFleet{Snapshot: snapshot}
}

func (s *Services) shardWrite(ctx context.Context, subject string, body any) (ShardSnapshot, error) {
	snapshot, err := rpc.Request[ShardSnapshot](ctx, s.RPC, rpc.Call{Subject: subject, Body: body, Timeout: shardTimeout})
	if err == nil {
		fabric.Commit(s.Fabric, shardKey, shardCacheID, snapshot)
	}
	return snapshot, err
}

func (s *Services) ShardScale(ctx context.Context, count int) (ShardSnapshot, error) {
	return s.shardWrite(ctx, s.Config.Subjects.Scale, map[string]int{"count": count})
}

func (s *Services) ShardAutoscale(ctx context.Context, enabled bool) (ShardSnapshot, error) {
	return s.shardWrite(ctx, s.Config.Subjects.Autoscale, map[string]bool{"enabled": enabled})
}
