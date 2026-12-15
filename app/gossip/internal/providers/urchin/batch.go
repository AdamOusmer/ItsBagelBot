// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package urchin

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/pkg/codec"
)

const (
	batchWindowDefault = 2 * time.Millisecond
	batchLimit         = 100
)

type playerUUID string

type batchRequest struct {
	UUIDs []playerUUID `json:"uuids"`
}

type batchResponse struct {
	Players map[playerUUID][]playerTag `json:"players"`
}

type tagBatch struct {
	members map[playerUUID]int
	active  int
	timer   *time.Timer
	cancel  context.CancelFunc
	done    chan struct{}
	players map[playerUUID][]playerTag
	err     error
}

type tagsBatcher struct {
	http   *core.HTTPClient
	window time.Duration

	mu      sync.Mutex
	pending *tagBatch
}

func canonicalUUID(a account) (playerUUID, bool) {
	s := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(string(a))), "-", "")
	if len(s) != 32 {
		return "", false
	}
	var raw [16]byte
	if _, err := hex.Decode(raw[:], []byte(s)); err != nil {
		return "", false
	}
	return playerUUID(s), true
}

func (b *tagsBatcher) await(ctx context.Context, uuid playerUUID) (tagsResponse, error) {
	if err := ctx.Err(); err != nil {
		return tagsResponse{}, err
	}
	group := b.join(uuid)
	select {
	case <-ctx.Done():
		b.leave(group, uuid)
		return tagsResponse{}, ctx.Err()
	case <-group.done:
	}
	if err := ctx.Err(); err != nil {
		return tagsResponse{}, err
	}
	return group.result(uuid)
}

func (b *tagsBatcher) join(uuid playerUUID) *tagBatch {
	b.mu.Lock()
	defer b.mu.Unlock()
	group := b.pending
	if group == nil {
		group = &tagBatch{members: make(map[playerUUID]int), done: make(chan struct{})}
		b.pending = group
		group.timer = time.AfterFunc(b.window, func() { b.flush(group) })
	}
	group.members[uuid]++
	group.active++
	if len(group.members) == batchLimit {
		group.timer.Stop()
		b.launch(group)
	}
	return group
}

func (b *tagsBatcher) flush(group *tagBatch) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pending == group {
		b.launch(group)
	}
}

func (b *tagsBatcher) leave(group *tagBatch, uuid playerUUID) {
	b.mu.Lock()
	defer b.mu.Unlock()
	group.active--
	if b.pending != group && group.active == 0 {
		group.cancel()
	}
	if b.pending != group {
		return
	}
	group.members[uuid]--
	if group.members[uuid] == 0 {
		delete(group.members, uuid)
	}
	if group.active == 0 {
		group.timer.Stop()
		b.pending = nil
	}
}

func (b *tagsBatcher) launch(group *tagBatch) {
	b.pending = nil
	ctx, cancel := context.WithTimeout(context.Background(), httpTimeout)
	group.cancel = cancel
	go func() {
		defer cancel()
		defer close(group.done)
		uuids := make([]playerUUID, 0, len(group.members))
		for uuid := range group.members {
			uuids = append(uuids, uuid)
		}
		slices.Sort(uuids)
		group.players, group.err = b.fetchBatch(ctx, uuids)
	}()
}

func (b *tagsBatcher) fetchBatch(ctx context.Context, uuids []playerUUID) (map[playerUUID][]playerTag, error) {
	body, err := codec.Marshal(batchRequest{UUIDs: uuids})
	if err != nil {
		return nil, err
	}
	var resp batchResponse
	err = b.http.Do(ctx, core.Request{
		Method:      http.MethodPost,
		Path:        "/v3/players",
		Body:        body,
		DecodeError: batchError,
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.Players == nil {
		return nil, errors.New("missing players in batch response")
	}
	return resp.canonicalPlayers()
}

func (resp batchResponse) canonicalPlayers() (map[playerUUID][]playerTag, error) {
	for key, tags := range resp.Players {
		id, ok := canonicalUUID(account(key))
		if !ok {
			return nil, errors.New("invalid player id in batch response")
		}
		if key == id {
			continue
		}
		if _, duplicate := resp.Players[id]; duplicate {
			return nil, errors.New("ambiguous player id in batch response")
		}
		delete(resp.Players, key)
		resp.Players[id] = tags
	}
	return resp.Players, nil
}

func batchError(upstream *core.UpstreamError, _ []byte) error {
	if upstream.Status == http.StatusBadRequest || upstream.Status == http.StatusNotFound {
		return fmt.Errorf("player batch rejected with status %d", upstream.Status)
	}
	return upstream
}

func (g *tagBatch) result(uuid playerUUID) (tagsResponse, error) {
	if g.err != nil {
		return tagsResponse{}, g.err
	}
	tags, found := g.players[uuid]
	if !found {
		return tagsResponse{}, &core.UpstreamError{Status: http.StatusNotFound, Message: "player not found"}
	}
	return tagsResponse{UUID: string(uuid), Tags: tags}, nil
}
