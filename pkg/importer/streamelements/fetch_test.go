// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/pkg/codec"
)

const (
	channelID = "5b2e2007760aeb7729487dab"
	testJWT   = "eyJhbGciOiJIUzI1NiJ9.eyJpYXQiOjF9.c2lnbmF0dXJl"
	mePath    = "/kappa/v2/channels/me"
)

type recorded struct {
	path          string
	authorization string
	accept        string
}

type recorder struct {
	mu   sync.Mutex
	reqs []recorded
}

func (r *recorder) add(req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reqs = append(r.reqs, recorded{req.URL.Path, req.Header.Get("Authorization"), req.Header.Get("Accept")})
}

func (r *recorder) snapshot() []recorded {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]recorded(nil), r.reqs...)
}

func serveKappa(t *testing.T, handler http.HandlerFunc) *recorder {
	t.Helper()
	rec := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rec.add(req)
		handler(w, req)
	}))
	oldBase, oldTimeout := apiBase, fetchTimeout
	apiBase = srv.URL
	t.Cleanup(func() {
		apiBase, fetchTimeout = oldBase, oldTimeout
		srv.Close()
	})
	return rec
}

func fixtureEnvelope(t *testing.T) map[string]codec.RawMessage {
	t.Helper()
	var doc map[string]codec.RawMessage
	if err := codec.Unmarshal(readTestdata(t, "se-envelope-full.json"), &doc); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	return doc
}

func toRaw(t *testing.T, doc map[string]codec.RawMessage) []byte {
	t.Helper()
	b, err := codec.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	return b
}

func fixtureHandler(doc map[string]codec.RawMessage) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case mePath:
			_, _ = w.Write([]byte(`{"_id":"` + channelID + `"}`))
		case "/kappa/v2/bot/commands/" + channelID:
			_, _ = w.Write(doc["commands"])
		case "/kappa/v2/bot/timers/" + channelID:
			_, _ = w.Write(doc["timers"])
		default:
			http.Error(w, "not found", http.StatusNotFound)
		}
	}
}

func TestFetchCombinesCommandsAndTimers(t *testing.T) {
	doc := fixtureEnvelope(t)
	rec := serveKappa(t, fixtureHandler(doc))

	body, err := Fetch(context.Background(), testJWT)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	var fetched map[string][]codec.RawMessage
	if err := codec.Unmarshal(body, &fetched); err != nil {
		t.Fatalf("fetched body: %v", err)
	}
	var want map[string][]codec.RawMessage
	if err := codec.Unmarshal(toRaw(t, doc), &want); err != nil {
		t.Fatalf("fixture lists: %v", err)
	}

	reqs := rec.snapshot()
	var paths []string
	authOK, acceptOK := true, true
	for _, r := range reqs {
		paths = append(paths, r.path)
		authOK = authOK && r.authorization == "Bearer "+testJWT
		acceptOK = acceptOK && strings.Contains(r.accept, "application/json")
	}
	runChecks(t, []check{
		{"command count", len(fetched["commands"]), len(want["commands"])},
		{"timer count", len(fetched["timers"]), len(want["timers"])},
		{"request order", paths, []string{mePath, "/kappa/v2/bot/commands/" + channelID, "/kappa/v2/bot/timers/" + channelID}},
		{"bearer on every call", authOK, true},
		{"json accept on every call", acceptOK, true},
	})
}

func TestFetchOutputParsesLikeTheOriginalEnvelope(t *testing.T) {
	doc := fixtureEnvelope(t)
	serveKappa(t, fixtureHandler(doc))

	body, err := Fetch(context.Background(), testJWT)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	got, err := Parse(body)
	if err != nil {
		t.Fatalf("Parse(fetched): %v", err)
	}
	want := parseDoc(t, string(readTestdata(t, "se-envelope-full.json")))
	if toJSON(t, got) != toJSON(t, want) {
		t.Fatalf("fetched envelope parses differently from the fixture")
	}
}

func notJSONMe(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == mePath {
		_, _ = w.Write([]byte("not json"))
		return
	}
	_, _ = w.Write([]byte("{}"))
}

func upstreamFailsAfterMe(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == mePath {
		_, _ = w.Write([]byte(`{"_id":"` + channelID + `"}`))
		return
	}
	http.Error(w, "<html>boom</html>", http.StatusInternalServerError)
}

func requireErrorContains(t *testing.T, err error, fragments []string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, fragment := range fragments {
		if !strings.Contains(err.Error(), fragment) {
			t.Errorf("error %q lacks %q", err, fragment)
		}
	}
}

func TestFetchFailures(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    []string
	}{
		{
			name: "errors carry endpoint, status and remediation prose",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"statusCode":401,"error":"err","message":"boom"}`))
			},
			want: []string{mePath + " returned 401", "Show secrets"},
		},
		{
			name: "missing _id fails descriptively",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"display_name":"someone"}`))
			},
			want: []string{"_id"},
		},
		{
			name:    "upstream 500 surfaces endpoint and status",
			handler: upstreamFailsAfterMe,
			want:    []string{"bot/commands/" + channelID, "500"},
		},
		{
			name:    "malformed upstream JSON fails descriptively",
			handler: notJSONMe,
			want:    []string{"channels/me"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			serveKappa(t, tc.handler)
			_, err := Fetch(context.Background(), testJWT)
			requireErrorContains(t, err, tc.want)
		})
	}
}

func TestFetchTimeoutAbortsSlowUpstream(t *testing.T) {
	serveKappa(t, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte(`{"_id":"x"}`))
	})
	fetchTimeout = 20 * time.Millisecond

	_, err := Fetch(context.Background(), testJWT)
	if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("err = %v", err)
	}
}

func TestFetchCredentialGate(t *testing.T) {
	rec := serveKappa(t, http.NotFound)
	const notJWT = "does not look like a StreamElements JWT"
	cases := []struct {
		name string
		cred string
		want string
	}{
		{"space inside a segment", "eyJhbGciOi.eyJpYXQ yZQ.c2ln", notJWT},
		{"newline inside a segment", "eyJhbGciOi.eyJpYXQ\nc2ln.c2ln", notJWT},
		{"no dots", "justatoken", notJWT},
		{"two segments", "eyJhbGciOi.c2ln", notJWT},
		{"empty segments", "..", notJWT},
		{"one byte over the length cap", "a.b." + strings.Repeat("c", maxCredentialLen-3), notJWT},
		{"blank credential", "   ", "credential"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Fetch(context.Background(), tc.cred)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v", err)
			}
		})
	}
	if calls := rec.snapshot(); len(calls) != 0 {
		t.Errorf("invalid credentials reached the transport %d times", len(calls))
	}
}

func TestFetchNullListsBecomeEmpty(t *testing.T) {
	serveKappa(t, func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == mePath {
			_, _ = w.Write([]byte(`{"_id":"` + channelID + `"}`))
			return
		}
		_, _ = w.Write([]byte("null"))
	})
	body, err := Fetch(context.Background(), testJWT)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if string(body) != `{"commands":[],"timers":[]}` {
		t.Fatalf("body = %s", body)
	}
	if _, err := Parse(body); err != nil {
		t.Fatalf("Parse: %v", err)
	}
}
