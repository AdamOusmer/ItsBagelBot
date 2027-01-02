// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package emotes

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"ItsBagelBot/app/twitch/sesame/engine/scope"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var healthyProviderBodies = map[string]string{
	"/bttv": `[{"id":"1","code":"KEKW"},{"id":"2","code":"OMEGALUL"}]`,
	"/ffz":  `{"sets":{"3":{"emoticons":[{"name":"LUL"},{"name":"KEKW"}]}}}`,
	"/7tv":  `{"emotes":[{"name":"PagMan"},{"name":"Clap"}]}`,
}

var healthyCatalog = scope.EmoteSets{
	SevenTV: []string{"Clap", "PagMan"},
	BTTV:    []string{"KEKW", "OMEGALUL"},
	FFZ:     []string{"KEKW", "LUL"},
}

type emoteProviders struct {
	mu     sync.Mutex
	bodies map[string]string
}

func (p *emoteProviders) set(bodies map[string]string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	maps.Copy(p.bodies, bodies)
}

func (p *emoteProviders) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	body, ok := p.bodies[r.URL.Path]
	p.mu.Unlock()
	if !ok || body == "" {
		http.Error(w, "stalled", http.StatusGatewayTimeout)
		return
	}
	_, _ = w.Write([]byte(body))
}

func emoteServer(t *testing.T) (*httptest.Server, *emoteProviders) {
	t.Helper()
	providers := &emoteProviders{bodies: maps.Clone(healthyProviderBodies)}
	srv := httptest.NewServer(providers)
	t.Cleanup(srv.Close)
	return srv, providers
}

func endpointsFor(base string) Endpoints {
	return Endpoints{BTTV: base + "/bttv", FFZ: base + "/ffz", SVTV: base + "/7tv"}
}

type refreshOutcome struct {
	failed    bool
	allFailed bool
	result    RefreshResult
	catalog   scope.EmoteSets
}

func refreshed(codes, failed int) RefreshResult {
	return RefreshResult{Codes: codes, Failed: failed, Providers: 3}
}

func observeRefresh(f *Fetcher) refreshOutcome {
	res, err := f.Refresh(context.Background())
	return refreshOutcome{
		failed:    err != nil,
		allFailed: res.AllFailed(),
		result:    res,
		catalog:   f.Emotes(),
	}
}

func TestRefreshPublishesTheCatalog(t *testing.T) {
	srv, _ := emoteServer(t)
	f := NewFetcher(srv.Client(), endpointsFor(srv.URL))

	assert.Empty(t, f.Emotes().SevenTV, "the catalog is empty before the first refresh")
	assert.Empty(t, NewFetcher(nil, DefaultEndpoints).Emotes().SevenTV, "a nil client falls back to the default")

	got := observeRefresh(f)

	assert.Equal(t, refreshOutcome{
		result: refreshed(6, 0), catalog: healthyCatalog,
	}, got)
}

func TestRefreshReplacesOnlyTheProvidersThatAnswered(t *testing.T) {
	updatedBTTV := `[{"id":"1","code":"KEKW"},{"id":"9","code":"POGGERS"}]`
	tests := []struct {
		name   string
		first  map[string]string
		second map[string]string
		want   refreshOutcome
	}{
		{
			name:   "a failed provider keeps its codes while a healthy one updates",
			second: map[string]string{"/bttv": updatedBTTV, "/ffz": ""},
			want: refreshOutcome{failed: true, result: refreshed(6, 1), catalog: scope.EmoteSets{
				SevenTV: healthyCatalog.SevenTV, BTTV: []string{"KEKW", "POGGERS"}, FFZ: healthyCatalog.FFZ,
			}},
		},
		{
			name:   "every provider failing keeps the whole set",
			second: map[string]string{"/bttv": "", "/ffz": "", "/7tv": ""},
			want: refreshOutcome{
				failed: true, allFailed: true, result: refreshed(6, 3), catalog: healthyCatalog,
			},
		},
		{
			name:   "a successful empty response clears that provider",
			second: map[string]string{"/ffz": `{"sets":{}}`},
			want: refreshOutcome{result: refreshed(4, 0), catalog: scope.EmoteSets{
				SevenTV: healthyCatalog.SevenTV, BTTV: healthyCatalog.BTTV, FFZ: []string{},
			}},
		},
		{
			name:   "an empty success beside failures publishes the emptied set",
			first:  map[string]string{"/bttv": "", "/7tv": ""},
			second: map[string]string{"/ffz": `{"sets":{}}`},
			want: refreshOutcome{
				failed: true, result: refreshed(0, 2),
				catalog: scope.EmoteSets{FFZ: []string{}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, providers := emoteServer(t)
			f := NewFetcher(srv.Client(), endpointsFor(srv.URL))
			providers.set(tt.first)
			_, err := f.Refresh(context.Background())
			require.Equal(t, tt.first != nil, err != nil, "first refresh error")
			providers.set(tt.second)

			assert.Equal(t, tt.want, observeRefresh(f))
		})
	}
}
