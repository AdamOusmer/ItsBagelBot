// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strconv"
	"strings"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const feedBoardSize = 5

type FeedBoardEntry struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count string `json:"count"`
}

type FeedBoard struct {
	Total   string           `json:"total"`
	Ranked  string           `json:"ranked"`
	Entries []FeedBoardEntry `json:"entries"`
}

func (s *Services) FeedBoard(ctx context.Context) (FeedBoard, error) {
	reply, err := rpc.Request[modulesrpc.FeedBoardReply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.Modules + ".personality.feed.board",
		Body:    modulesrpc.FeedBoardRequest{Limit: feedBoardSize},
		Timeout: rpc.ReadTimeout,
	})
	if err != nil {
		return FeedBoard{}, err
	}
	board := FeedBoard{
		Total:   strconv.FormatInt(reply.Total, 10),
		Ranked:  strconv.FormatUint(reply.Ranked, 10),
		Entries: make([]FeedBoardEntry, 0, len(reply.Entries)),
	}
	for _, entry := range reply.Entries {
		board.Entries = append(board.Entries, FeedBoardEntry{
			ID:    strconv.FormatUint(entry.BroadcasterID, 10),
			Name:  strings.TrimSpace(entry.Name),
			Count: strconv.FormatInt(entry.Count, 10),
		})
	}
	return board, nil
}
