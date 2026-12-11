// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package wizebot

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type recorded struct {
	path   string
	method string
	cookie string
	body   string
}

type siteOptions struct {
	notEnabled bool
	noCookie   bool
	tokenless  bool
	oversized  bool
	delay      time.Duration
}

const siteList = `{"data":[["!hi","1","hello","-","","SAY",0,"x"]]}`

var siteToken = strings.Repeat("a", 64)

type fakeSite struct {
	opts siteOptions
	mu   sync.Mutex
	seen []recorded
}

func (f *fakeSite) record(r *http.Request) recorded {
	body := ""
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		body = r.PostForm.Encode()
	}
	call := recorded{path: r.URL.Path, method: r.Method, cookie: r.Header.Get("Cookie"), body: body}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, call)
	return call
}

func (f *fakeSite) calls() []recorded {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.seen)
}

func (f *fakeSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	call := f.record(r)
	time.Sleep(f.opts.delay)
	switch call.path {
	case "/":
		f.serveIndex(w)
	case "/ajax.php":
		f.serveTable(w, call)
	default:
		f.serveList(w, call)
	}
}

func (f *fakeSite) serveIndex(w http.ResponseWriter) {
	if f.opts.notEnabled {
		w.Header().Set("Location", "/errors/channel_not_found.html")
		w.WriteHeader(http.StatusFound)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	if !f.opts.noCookie {
		w.Header().Add("Set-Cookie", "wizebot_network=sid-42; Path=/; HttpOnly")
	}
	_, _ = w.Write([]byte("<html>ok</html>"))
}

func (f *fakeSite) serveTable(w http.ResponseWriter, call recorded) {
	if !strings.Contains(call.cookie, "wizebot_network=") || call.body != "p=commands" {
		return
	}
	href := "ajax/list/commands_list.php?t=" + siteToken
	if f.opts.tokenless {
		href = "ajax/list/other_list.php?t=nope"
	}
	_, _ = fmt.Fprintf(w, `<div class="table"><a href="%s">list</a></div>`, href)
}

func (f *fakeSite) serveList(w http.ResponseWriter, call recorded) {
	if !strings.Contains(call.cookie, "wizebot_network=") {
		return
	}
	if f.opts.oversized {
		_, _ = w.Write([]byte(strings.Repeat("x", 17<<20)))
		return
	}
	_, _ = w.Write([]byte(siteList))
}

func startSite(t *testing.T, opts siteOptions, timeout time.Duration) *fakeSite {
	t.Helper()
	site := &fakeSite{opts: opts}
	srv := httptest.NewServer(site)
	origURL, origTimeout := siteURL, fetchTimeout
	siteURL = func(string) string { return srv.URL }
	fetchTimeout = timeout
	t.Cleanup(func() {
		srv.Close()
		siteURL, fetchTimeout = origURL, origTimeout
	})
	return site
}

func TestFetchFlow(t *testing.T) {
	site := startSite(t, siteOptions{}, 10*time.Second)
	data, err := Fetch(context.Background(), "Kenth-S")
	if err != nil {
		t.Fatal(err)
	}
	cookie := "wizebot_network=sid-42"
	expectEqual(t, site.calls(), []recorded{
		{path: "/", method: http.MethodGet},
		{path: "/ajax.php", method: http.MethodPost, cookie: cookie, body: "p=commands"},
		{path: "/ajax/list/commands_list.php", method: http.MethodGet, cookie: cookie},
	})
	expectEqual(t, len(mustParse(t, data).Manifest.Commands), 1)
}

func TestFetchRefusals(t *testing.T) {
	for _, tc := range []struct {
		name      string
		opts      siteOptions
		timeout   time.Duration
		handle    string
		wantErr   string
		wantCalls int
	}{
		{"a channel with no streaming website is named in the refusal", siteOptions{notEnabled: true}, time.Second, "myth",
			`wizebot: no Wizebot streaming website is enabled for "myth"`, 1},
		{"a site that starts no session refuses before the table call", siteOptions{noCookie: true}, time.Second, "kenth-s",
			"did not start a session", 1},
		{"a table fragment without the list token refuses", siteOptions{tokenless: true}, time.Second, "kenth-s",
			"did not expose a command list", 2},
		{"a blank channel name never reaches the transport", siteOptions{}, time.Second, "   ",
			"a channel name is required", 0},
		{"a channel name with spaces never reaches the transport", siteOptions{}, time.Second, "not a name",
			"not a Wizebot channel name", 0},
		{"a leading dash never reaches the transport", siteOptions{}, time.Second, "-leading",
			"not a Wizebot channel name", 0},
		{"an over-long channel name never reaches the transport", siteOptions{}, time.Second, strings.Repeat("a", 26),
			"not a Wizebot channel name", 0},
		{"a slow site times out with readable prose", siteOptions{delay: 200 * time.Millisecond}, 20 * time.Millisecond, "kenth-s",
			"request timed out", -1},
		{"an oversized list is refused instead of buffered", siteOptions{oversized: true}, 10 * time.Second, "kenth-s",
			"exceeds 16777216 bytes", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			site := startSite(t, tc.opts, tc.timeout)
			_, err := Fetch(context.Background(), tc.handle)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
			}
			if tc.wantCalls >= 0 {
				expectEqual(t, len(site.calls()), tc.wantCalls)
			}
		})
	}
}
