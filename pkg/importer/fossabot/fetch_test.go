// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/pkg/codec"
)

type testServer struct {
	mu    sync.Mutex
	paths []string
}

func (s *testServer) seen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.paths)
}

func serve(t *testing.T, handler http.HandlerFunc) *testServer {
	t.Helper()
	rec := &testServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		rec.paths = append(rec.paths, r.URL.Path)
		rec.mu.Unlock()
		handler(w, r)
	}))
	previousBase, previousTimeout := apiBase, fetchTimeout
	apiBase = srv.URL
	t.Cleanup(func() {
		apiBase, fetchTimeout = previousBase, previousTimeout
		srv.Close()
	})
	return rec
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = codec.NewEncoder(w).Encode(v)
}

const (
	bySlugPath   = "/api/v2/cached/channels/by-slug/myth"
	commandsPath = "/api/v2/cached/channels/30602/commands"
)

func liveFeed(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case bySlugPath:
		writeJSON(w, doc{"channel": doc{"id": "30602", "login": "myth", "slug": "myth"}, "parent": doc{}})
	case commandsPath:
		writeJSON(w, doc{"roles": roles, "commands": []any{fbRow(nil)}})
	default:
		http.NotFound(w, r)
	}
}

func requireErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestFetchResolvesSlugThenReadsDirectory(t *testing.T) {
	rec := serve(t, liveFeed)
	data, err := Fetch(context.Background(), "  MYTH  ")
	if err != nil {
		t.Fatal(err)
	}
	if got := rec.seen(); !slices.Equal(got, []string{bySlugPath, commandsPath}) {
		t.Errorf("paths = %v", got)
	}
	if res, err := Parse(data); err != nil || len(res.Manifest.Commands) != 1 {
		t.Errorf("parse err = %v", err)
	}
}

func TestFetchUnknownChannelReadsAsProse(t *testing.T) {
	serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	})
	_, err := Fetch(context.Background(), "nobody")
	if want := `fossabot: no Fossabot channel named "nobody"`; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestFetchRefusesMalformedNamesBeforeTransport(t *testing.T) {
	rec := serve(t, liveFeed)
	for name, want := range map[string]string{
		"   ":              "channel name is required",
		"has spaces":       "is not a channel name",
		"../../etc/passwd": "is not a channel name",
	} {
		_, err := Fetch(context.Background(), name)
		requireErrorContains(t, err, want)
	}
	if got := rec.seen(); len(got) != 0 {
		t.Errorf("paths = %v, want none", got)
	}
}

func hangUntilCancelled(_ http.ResponseWriter, r *http.Request) {
	<-r.Context().Done()
}

func writeOversizedBody(w http.ResponseWriter, _ *http.Request) {
	chunk := make([]byte, 1<<20)
	for range 17 {
		if _, err := w.Write(chunk); err != nil {
			return
		}
	}
}

func TestFetchUpstreamLimits(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		timeout time.Duration
		want    string
	}{
		{"a hanging upstream times out per call", hangUntilCancelled, 50 * time.Millisecond, "request timed out"},
		{"an oversized body is refused instead of being buffered", writeOversizedBody, 0, "body exceeds"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			serve(t, tc.handler)
			if tc.timeout > 0 {
				fetchTimeout = tc.timeout
			}
			_, err := Fetch(context.Background(), "myth")
			requireErrorContains(t, err, tc.want)
		})
	}
}
