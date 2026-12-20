// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package ranking

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"go.uber.org/zap"
)

type Track struct {
	ID         string
	Name       string
	Artists    []string
	Album      string
	DurationMS int64
	ImageURL   string
	URL        string
}

type Item struct {
	Track
	ISRC        string
	Compilation bool
	Playable    *bool
}

type Page struct {
	Tracks []Item
	Best   []Item
}

type Request struct {
	Query       string
	Limit       int
	Broadcaster string
	Logger      *zap.Logger
	Lookup      func(context.Context, url.Values) (Page, error)
}

type Result struct {
	Tracks     []Track
	ResolvedAs string
}

func Clean(raw string) string { return strings.TrimSpace(raw) }

func CacheKey(clean string) string {
	artist, title, _ := strings.Cut(clean, " - ")
	if artist == "" || title == "" {
		return ""
	}
	return "text:exact:v1:" + clean
}

func Search(ctx context.Context, req Request) (Result, error) {
	result := Result{ResolvedAs: "text"}
	if CacheKey(req.Query) == "" {
		return result, nil
	}
	if req.Lookup == nil {
		return result, errors.New("ranking: nil lookup")
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	page, err := req.Lookup(ctx, url.Values{"q": {req.Query}, "type": {"track"}, "limit": {"10"}})
	if err != nil {
		return result, err
	}
	for _, item := range page.Tracks {
		if !item.exact(req.Query) {
			continue
		}
		if len(result.Tracks) > 0 {
			return Result{ResolvedAs: "text"}, nil
		}
		result.Tracks = []Track{item.Track}
	}
	return result, nil
}

func (item Item) exact(query string) bool {
	if item.ID == "" || item.Name == "" {
		return false
	}
	if item.Playable != nil && !*item.Playable {
		return false
	}
	if len(item.Artists) != 1 || item.Artists[0] == "" {
		return false
	}
	return strings.EqualFold(query, item.Artists[0]+" - "+item.Name)
}
