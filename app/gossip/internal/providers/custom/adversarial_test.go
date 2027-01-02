// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package custom

import (
	"ItsBagelBot/pkg/codec"
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/provider"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

const secretFixture = "sk-live-supersecret-key-material-42"

type recordingKeys struct{ seenChannel string }

func (r *recordingKeys) FetchKey(_ context.Context, channelID, _ string) (string, error) {
	r.seenChannel = channelID
	return secretFixture, nil
}

func TestAdvTruncatedAndGarbageJSONIsStableBadDef(t *testing.T) {
	for name, body := range map[string]string{
		"truncated":    `{"data":{"items":[{"na`,
		"trailing":     `{"ok":true}}}]]}}`,
		"concatenated": `{"a":1}{"b":2}`,
		"nul byte":     "{\"a\":\x00}",
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.route(t, "/broken", staged{status: http.StatusOK, ct: "application/json", body: body})
			h.addDef("w", "/broken", gossiprpc.FetchDef{
				URL: "placeholder", IsActive: true, JSONPath: []string{"data", "items", "0", "name"},
			})

			reply := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: "w"})
			assert.Equal(t, gossiprpc.FetchBadDef, reply.Status)

			cached := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: "w"})
			assert.Equal(t, gossiprpc.FetchBadDef, cached.Status)
			assert.Equal(t, int32(1), h.hits.Load(), "negative cache must absorb the retry")
			assert.Equal(t, 2*negativeTTL, h.store.Retention(storedResultKey("ch1", h.defs["w"])), "bad authoring caches briefly, not forever")
		})
	}
}

func TestAdvHalfMegabyteOfNestingDiesGracefully(t *testing.T) {
	h := newHarness(t)
	h.route(t, "/nest", staged{status: http.StatusOK, ct: "application/json", body: strings.Repeat("[", 400_000)})
	h.addDef("deep", "/nest", gossiprpc.FetchDef{URL: "placeholder", IsActive: true, JSONPath: []string{"a"}})

	reply := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: "deep"})
	assert.Contains(t, []gossiprpc.FetchStatus{gossiprpc.FetchBadDef, gossiprpc.FetchUpstreamError}, reply.Status)
}

func TestAdvThreeMegabyteFloodIsCappedNotBreakerArming(t *testing.T) {
	h := newHarness(t)
	h.route(t, "/flood", staged{status: http.StatusOK, ct: "text/plain", body: strings.Repeat("a", 3<<20)})
	h.addDef("flood", "/flood", gossiprpc.FetchDef{URL: "placeholder", IsActive: true})

	reply := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: "flood"})
	assert.Equal(t, gossiprpc.FetchUpstreamError, reply.Status)
	assert.Empty(t, reply.Values)

	_, armed, _ := h.store.Get(context.Background(), breakerKey("127.0.0.1"))
	assert.False(t, armed, "a policy-refused payload proves reachability and must not arm the breaker")
}

type storedKey string

func (k storedKey) FetchKey(context.Context, string, string) (string, error) { return string(k), nil }

func cutBody(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Length", "100")
	_, _ = w.Write([]byte("x"))
}

func redirectTo(location string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, location, http.StatusFound)
	}
}

func TestFetchPausesOnlyAHostItCannotReach(t *testing.T) {
	second := httptest.NewServer(http.HandlerFunc(cutBody))
	t.Cleanup(second.Close)
	secondURL := strings.Replace(second.URL, "127.0.0.1", "localhost", 1)

	for _, tc := range []struct {
		name     string
		send     func(*testing.T, *harness, gossiprpc.Request) gossiprpc.CustomFetchReply
		upstream http.HandlerFunc
		keyLabel string
		sidecar  string
		url      string
		host     string
		want     gossiprpc.FetchStatus
	}{
		{name: "a stored key with a line break is a bad definition",
			send: call, upstream: http.NotFound, keyLabel: "prod", want: gossiprpc.FetchBadDef},
		{name: "a stopped sidecar says nothing about the host",
			send: call, upstream: http.NotFound, sidecar: "127.0.0.1:1", want: gossiprpc.FetchLimited},
		{name: "a host that closes without an answer was reached",
			send: call, upstream: func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, want: gossiprpc.FetchTimeout},
		{name: "a host that cuts its body has answered",
			send: call, upstream: cutBody, want: gossiprpc.FetchTimeout},
		{name: "a host that redirects to itself has answered",
			send: call, upstream: redirectTo("/"), want: gossiprpc.FetchUpstreamError},
		{name: "a host that redirects to an unreachable host has answered",
			send: call, upstream: redirectTo("http://localhost:1/never"), want: gossiprpc.FetchTimeout},
		{name: "a host that redirects to a host that cuts its body has answered",
			send: call, upstream: redirectTo(secondURL), want: gossiprpc.FetchTimeout},
		{name: "a host that redirects to an unreadable location has answered",
			send: call, upstream: redirectTo("http://x:y/"), want: gossiprpc.FetchTimeout},
		{name: "a host that redirects a post to an unreadable location has answered",
			send: callPost, upstream: redirectTo("http://x:y/"), want: gossiprpc.FetchTimeout},
		{name: "a host spelled with a dotted capital i is not the plain i host",
			send: call, upstream: http.NotFound, url: "http://ap\u0130.invalid/", host: "api.invalid", want: gossiprpc.FetchTimeout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.p.keys = storedKey("live credential\r\nsample")
			h.p.egress.WARPProxy = cmp.Or(tc.sidecar, h.p.egress.WARPProxy)
			h.p.http = h.p.egress.ProviderClient(h.p.http.Lane(), "", nil, fetchTimeout)
			upstream := httptest.NewServer(tc.upstream)
			t.Cleanup(upstream.Close)
			req := gossiprpc.Request{ChannelID: "ch1", Def: &gossiprpc.FetchDef{URL: cmp.Or(tc.url, upstream.URL), IsActive: true, KeyLabel: tc.keyLabel}}

			for range breakerThreshold {
				assert.Equal(t, tc.want, tc.send(t, h, req).Status)
			}

			_, armed, _ := h.store.Get(context.Background(), breakerKey(cmp.Or(tc.host, "127.0.0.1")))
			assert.False(t, armed)
		})
	}
}

func TestACallerOutOfTimeSaysNothingAboutTheHost(t *testing.T) {
	spent, stop := context.WithCancel(context.Background())
	stop()
	req := gossiprpc.Request{ChannelID: "ch1", Def: &gossiprpc.FetchDef{URL: "https://blackhole.invalid/never", IsActive: true}}

	for name, send := range map[string]func(*api, context.Context, gossiprpc.Request) any{
		"fetch": (*api).fetch, "post": (*api).post,
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			for range breakerThreshold - 1 {
				send(h.p, spent, req)
			}
			send(h.p, context.Background(), req)

			_, armed, _ := h.store.Get(context.Background(), breakerKey("blackhole.invalid"))
			assert.False(t, armed)
		})
	}
}

func TestAdvEncodingLieStaysBounded(t *testing.T) {
	h := newHarness(t)
	h.route(t, "/lie", staged{status: http.StatusOK, ct: "application/json", body: "\x1f\x8b" + strings.Repeat("\x00", 2<<20)})
	h.addDef("liar", "/lie", gossiprpc.FetchDef{URL: "placeholder", IsActive: true})

	reply := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: "liar"})
	assert.Contains(t, []gossiprpc.FetchStatus{gossiprpc.FetchUpstreamError, gossiprpc.FetchBadDef}, reply.Status)
	for _, v := range reply.Values {
		assert.LessOrEqual(t, len([]rune(v)), maxValueRunes)
	}
}

func TestAdvHostileValueIsRuneSafeCapped(t *testing.T) {
	h := newHarness(t)
	hostile := "/ban everyone\r\n\x1b[31mJOIN\x00 #evil\n" + strings.Repeat("héllo-", 100)
	body, merr := codec.Marshal(map[string]string{"v": hostile})
	require.NoError(t, merr)
	h.route(t, "/hostile", staged{status: http.StatusOK, ct: "application/json", body: string(body)})
	h.addDef("h", "/hostile", gossiprpc.FetchDef{URL: "placeholder", IsActive: true, JSONPath: []string{"v"}})

	reply := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: "h"})
	require.Equal(t, gossiprpc.FetchOK, reply.Status)
	require.Len(t, reply.Values, 1)
	assert.LessOrEqual(t, len([]rune(reply.Values[0])), maxValueRunes, "cap must be rune-safe, not byte-safe")
}

func TestAdvHostileTargetsDieBeforeAnyTunnel(t *testing.T) {
	h := newGatedHarness(t)
	for _, host := range []string{
		"127.0.0.1",
		"169.254.169.254",
		"10.9.9.9",
		"192.168.0.1",
		"100.64.0.1",
		"198.18.0.5",
		"192.0.2.9",
		"[::1]",
		"[fe80::1]",
		"[::ffff:127.0.0.1]",
		"[64:ff9b::7f00:1]",
	} {
		name := "d" + strings.ReplaceAll(strings.NewReplacer(".", "-", ":", "-", "[", "", "]", "").Replace(host), "-", "-")
		h.defs[name] = gossiprpc.FetchDef{Name: name, URL: "https://" + host + "/x", IsActive: true}
		reply := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: name})
		assert.Equal(t, gossiprpc.FetchDenied, reply.Status, "host %s must be denied", host)
	}

	h.defs["byname"] = gossiprpc.FetchDef{Name: "byname", URL: "https://localhost/x", IsActive: true}
	reply := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: "byname"})
	assert.Equal(t, gossiprpc.FetchDenied, reply.Status)

	assert.Zero(t, h.socks.Conns(), "denied definitions must never open a tunnel")
}

func TestAdvDryRunCannotBypassTheGate(t *testing.T) {
	h := newGatedHarness(t)
	reply := call(t, h, gossiprpc.Request{
		ChannelID: "ch1", DryRun: true,
		DefID: "draft",
		Def:   &gossiprpc.FetchDef{Name: "draft", URL: "https://169.254.169.254/latest/meta-data/", IsActive: true},
	})
	assert.Equal(t, gossiprpc.FetchDenied, reply.Status)
	assert.Zero(t, h.socks.Conns())
}

func TestAdvKeyMaterialNeverLoggedOrCached(t *testing.T) {
	observed, logs := observer.New(zapcore.DebugLevel)
	h := newHarness(t)
	h.p.log = zap.New(observed)

	echo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`{"auth_seen":%q,"safe":"hello"}`, r.Header.Get(authHeaderName))))
	}))
	t.Cleanup(echo.Close)

	keys := &recordingKeys{}
	deps := h.socks.Deps(h.store)
	deps.Log, deps.FetchDefs, deps.FetchKeys = zap.New(observed), fakeDefs{defs: h.defs}, keys
	b := provider.NewProvider(providerName, deps)
	cfg := Config{ChannelRateLimit: 6, DefRateLimit: 30, HostRateLimit: 120, PositiveTTL: time.Minute}
	h.p = newAPI(cfg, deps, b, func(context.Context, *flight, bool) error { return nil })

	h.defs["keyed"] = gossiprpc.FetchDef{
		Name: "keyed", URL: echo.URL + "/echo", IsActive: true, KeyLabel: "prod", JSONPath: []string{"safe"},
	}

	reply := call(t, h, gossiprpc.Request{ChannelID: "ch1", DefID: "keyed"})
	require.Equal(t, gossiprpc.FetchOK, reply.Status)
	require.Equal(t, []string{"hello"}, reply.Values)
	assert.Equal(t, "ch1", keys.seenChannel, "the key must resolve under the REQUESTER'S tenant scope")

	for _, e := range logs.All() {
		for _, f := range e.Context {
			assert.NotContains(t, fmt.Sprint(f.Interface), secretFixture, "key leaked into log entry %s", e.Message)
		}
	}
	for k, v := range h.store.Snapshot() {
		assert.NotContains(t, string(v), secretFixture, "key leaked into cache entry %s", k)
		assert.NotContains(t, k, secretFixture, "key material in cache KEY")
	}
}
