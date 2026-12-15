// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package emotes

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/scope"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/monitor"
)

type Endpoints struct {
	BTTV string
	FFZ  string
	SVTV string
}

var DefaultEndpoints = Endpoints{
	BTTV: "https://api.betterttv.net/3/cached/emotes/global",
	FFZ:  "https://api.frankerfacez.com/v1/set/global",
	SVTV: "https://7tv.io/v3/emote-sets/global",
}

type Fetcher struct {
	client    *http.Client
	endpoints Endpoints
	catalog   atomic.Pointer[scope.EmoteSets]
}

func NewFetcher(client *http.Client, endpoints Endpoints) *Fetcher {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second, Transport: monitor.ExternalTransport(nil)}
	}
	return &Fetcher{client: client, endpoints: endpoints}
}

type RefreshResult struct {
	Codes     int
	Failed    int
	Providers int
}

func (r RefreshResult) AllFailed() bool { return r.Failed == r.Providers }

type emoteSource struct {
	fetch func(context.Context) ([]string, error)
	slot  func(*scope.EmoteSets) *[]string
}

func (f *Fetcher) sources() []emoteSource {
	return []emoteSource{
		{f.fetchBTTV, func(c *scope.EmoteSets) *[]string { return &c.BTTV }},
		{f.fetchFFZ, func(c *scope.EmoteSets) *[]string { return &c.FFZ }},
		{f.fetch7TV, func(c *scope.EmoteSets) *[]string { return &c.SevenTV }},
	}
}

func (f *Fetcher) fetchOver(ctx context.Context, previous scope.EmoteSets) (scope.EmoteSets, int, error) {
	next := previous
	failed := 0
	var firstErr error
	for _, src := range f.sources() {
		codes, err := src.fetch(ctx)
		if err != nil {
			failed++
			firstErr = cmp.Or(firstErr, err)
			continue
		}
		*src.slot(&next) = sortedCodes(codes)
	}
	return next, failed, firstErr
}

func sortedCodes(codes []string) []string {
	out := codes[:0]
	if out == nil {
		return []string{}
	}
	for _, c := range codes {
		if isWordCode(c) {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Codes are echoed into chat unescaped: a leading slash would run a moderation verb.
func isWordCode(c string) bool {
	if c == "" || c[0] == '/' {
		return false
	}
	return strings.IndexFunc(c, func(r rune) bool { return r <= ' ' || r == '\x7f' }) < 0
}

func (f *Fetcher) Emotes() scope.EmoteSets {
	if cat := f.catalog.Load(); cat != nil {
		return *cat
	}
	return scope.EmoteSets{}
}

func (f *Fetcher) Refresh(ctx context.Context) (RefreshResult, error) {
	cat, failed, err := f.fetchOver(ctx, f.Emotes())
	codes := len(cat.SevenTV) + len(cat.FFZ) + len(cat.BTTV)
	res := RefreshResult{Codes: codes, Failed: failed, Providers: len(f.sources())}
	if !res.AllFailed() {
		f.catalog.Store(&cat)
	}
	return res, err
}

func (f *Fetcher) fetchBTTV(ctx context.Context) ([]string, error) {
	var arr []struct {
		Code string `json:"code"`
	}
	if err := f.getJSON(ctx, f.endpoints.BTTV, &arr); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		out = append(out, e.Code)
	}
	return out, nil
}

func (f *Fetcher) fetchFFZ(ctx context.Context) ([]string, error) {
	var doc struct {
		Sets map[string]struct {
			Emoticons []struct {
				Name string `json:"name"`
			} `json:"emoticons"`
		} `json:"sets"`
	}
	if err := f.getJSON(ctx, f.endpoints.FFZ, &doc); err != nil {
		return nil, err
	}
	var out []string
	for _, set := range doc.Sets {
		for _, e := range set.Emoticons {
			out = append(out, e.Name)
		}
	}
	return out, nil
}

func (f *Fetcher) fetch7TV(ctx context.Context) ([]string, error) {
	var doc struct {
		Emotes []struct {
			Name string `json:"name"`
		} `json:"emotes"`
	}
	if err := f.getJSON(ctx, f.endpoints.SVTV, &doc); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(doc.Emotes))
	for _, e := range doc.Emotes {
		out = append(out, e.Name)
	}
	return out, nil
}

func (f *Fetcher) getJSON(ctx context.Context, url string, dst any) error {
	if url == "" {
		return fmt.Errorf("empty endpoint")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
		_ = res.Body.Close()
	}()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: status %d", url, res.StatusCode)
	}
	return codec.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(dst)
}
