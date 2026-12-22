// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/monitor"
	"bagel.local/policy/ranking"
)

func classify(raw string) resolvedInput {
	clean := ranking.Clean(raw)
	target := classifyReference(inputReference{raw: clean, lower: strings.ToLower(clean)})
	if target.kind == resolveText {
		target.raw = clean
		target.text = ranking.CacheKey(clean)
	}
	return target
}

type searchItems struct {
	Items []trackItem `json:"items"`
}

func (s searchItems) items() []ranking.Item {
	items := make([]ranking.Item, len(s.Items))
	for i, item := range s.Items {
		items[i] = ranking.Item{
			Track: ranking.Track(*shapeTrack(item)), ISRC: item.ExternalIDs.ISRC,
			Compilation: item.Album.Type == "compilation", Playable: item.Playable,
		}
	}
	return items
}

func (p *api) searchText(ctx context.Context, tok accessToken, target resolvedInput, limit int) (gossiprpc.SpotifySearchReply, error) {
	closest := newClosestTrack(target.raw)
	result, err := ranking.Search(ctx, ranking.Request{
		Query: target.raw, Limit: limit, Broadcaster: tok.broadcaster, Logger: monitor.TxnLogger(ctx, p.log),
		Lookup: func(ctx context.Context, query url.Values) (ranking.Page, error) {
			var resp struct {
				Best   searchItems `json:"best_match"`
				Tracks searchItems `json:"tracks"`
			}
			req := core.Request{Method: http.MethodGet, Path: searchPath, Query: query}
			if err := p.do(ctx, tok, req, &resp); err != nil {
				return ranking.Page{}, err
			}
			page := ranking.Page{Tracks: resp.Tracks.items(), Best: resp.Best.items()}
			closest.see(page.Best)
			closest.see(page.Tracks)
			return page, nil
		},
	})
	reply := gossiprpc.SpotifySearchReply{ResolvedAs: result.ResolvedAs}
	for _, track := range result.Tracks {
		reply.Tracks = append(reply.Tracks, gossiprpc.SpotifyTrack(track))
	}
	if len(reply.Tracks) == 0 {
		reply.Closest = closest.track
	}
	return reply, err
}
