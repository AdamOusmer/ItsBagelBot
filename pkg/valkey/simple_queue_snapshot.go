// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"strconv"

	valkey_go "github.com/valkey-io/valkey-go"
)

const (
	queueLinePrefix = "queue:line:"
	queueOpenPrefix = "queue:open:"
)

type QueueSnapshot struct {
	Open    bool
	Total   int64
	Members []valkey_go.ZScore
}

func (q SimpleQueue) Snapshot(ctx context.Context, client valkey_go.Client, n int64) (QueueSnapshot, error) {
	results := ExecMulti(ctx, client,
		client.B().Exists().Key(q.Open).Build(),
		client.B().Zcard().Key(q.Line).Build(),
		client.B().Zrange().Key(q.Line).Min("0").Max(strconv.FormatInt(n-1, 10)).Withscores().Build(),
	)
	open, err := results[0].AsInt64()
	if err != nil {
		return QueueSnapshot{}, err
	}
	total, err := results[1].AsInt64()
	if err != nil {
		return QueueSnapshot{}, err
	}
	members, err := results[2].AsZScores()
	return QueueSnapshot{Open: open == 1, Total: total, Members: members}, err
}

func ChannelQueue(broadcasterID string) SimpleQueue {
	return SimpleQueue{Line: queueLinePrefix + broadcasterID, Open: queueOpenPrefix + broadcasterID}
}
