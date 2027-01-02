// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package urchin_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/providers/urchin"
	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/require"
)

const validBatch = `{"players":{"` + dashedUpperUUIDA + `":[{"tag_type":"known"}],"` + uuidB + `":[]}}`

func TestBatchRecoveryAfterInvalidReply(t *testing.T) {
	for _, failure := range []providertest.Reply{
		{Status: http.StatusBadRequest},
		{Status: http.StatusNotFound},
		{Body: `{}`},
		{Body: `{"players":null}`},
		{Body: `{"players":{"not-a-uuid":[]}}`},
		{Body: `{"players":{"` + uuidA + `":[],"` + dashedUpperUUIDA + `":[]}}`},
	} {
		upstream := providertest.NewSequence(t, failure, providertest.Reply{Body: validBatch})
		p := newProvider(t, upstream)
		req := gossiprpc.Request{Account: uuidA}
		first := providertest.Call[gossiprpc.UrchinTagsReply](t, p, "tags", req)
		require.Equal(t, "tags lookup failed", first.Error)
		next := providertest.Call[gossiprpc.UrchinTagsReply](t, p, "tags", req)
		require.Len(t, next.Tags, 1)
		require.Equal(t, 2, upstream.Hits())
	}
}

func TestBatchDoesNotRepopulateInvalidatedPlayer(t *testing.T) {
	deps := providertest.Deps(providertest.NewMemStore())
	key := core.Key("urchin", "playertags", uuidA)
	remote := providertest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := deps.Cache.DelJSON(r.Context(), key); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, validBatch)
	}))
	p := urchin.New(urchin.Config{BaseURL: remote, APIKey: "test-key"}, deps)
	reply := providertest.Call[gossiprpc.UrchinTagsReply](t, p, "tags", gossiprpc.Request{Account: uuidA})
	require.Len(t, reply.Tags, 1)
	exists, err := deps.Cache.Exists(t.Context(), key)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestBatchReadyWindowCanPassBlockedRequest(t *testing.T) {
	blocked, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	p := newProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), uuidA) {
			close(blocked)
			<-release
		}
		_, _ = io.WriteString(w, validBatch)
	}))
	tags := providertest.Endpoint(t, p, "tags")
	first := make(chan any, 1)
	go func() { first <- tags(t.Context(), gossiprpc.Request{Account: uuidA}) }()
	awaitSignal(t, blocked)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	reply := tags(ctx, gossiprpc.Request{Account: uuidB})
	require.Empty(t, providertest.ErrorOf(t, reply))
	unblock()
	require.Empty(t, providertest.ErrorOf(t, <-first))
}

func TestBatchDropsExpiredFillBeforeDispatch(t *testing.T) {
	rec := &batchRecorder{players: map[string][]batchTag{uuidB: {}}}
	p := urchin.New(urchin.Config{
		BaseURL: providertest.Upstream(t, rec.stubs(t)),
		APIKey:  "test-key", BatchWindow: 250 * time.Millisecond,
	}, providertest.Deps(providertest.NewMemStore()))
	tags := providertest.Endpoint(t, p, "tags")
	ctx, cancel := core.WithFetchTimeout(t.Context(), 40*time.Millisecond)
	defer cancel()
	require.NotEmpty(t, providertest.ErrorOf(t, tags(ctx, gossiprpc.Request{Account: uuidA})))
	res := tags(t.Context(), gossiprpc.Request{Account: uuidB})
	require.Empty(t, providertest.ErrorOf(t, res))
	require.Equal(t, [][]string{{uuidB}}, rec.all())
}

func TestBatchStopsWhenLastFillExpires(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	p := newProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		close(started)
		select {
		case <-r.Context().Done():
			close(stopped)
		case <-release:
		}
	}))
	ctx, cancel := core.WithFetchTimeout(t.Context(), 400*time.Millisecond)
	defer cancel()
	tags := providertest.Endpoint(t, p, "tags")
	reply := tags(ctx, gossiprpc.Request{Account: uuidA})
	require.NotEmpty(t, providertest.ErrorOf(t, reply))
	awaitSignal(t, started)
	awaitSignal(t, stopped)
}

func awaitSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("expected upstream signal")
	}
}
