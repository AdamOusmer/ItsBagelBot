// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"net/http"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/web"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/loginresolver"
	"ItsBagelBot/web/dashboard/services"
)

const maxLookupRunes = 200

var artistLink = regexp.MustCompile(`(?i:^(?:https?://)?(?:open|play)\.spotify\.com/(?:intl-[a-z-]+/)?artist/|^spotify:artist:)([A-Za-z0-9]{22})(?:[/?#]|$)`)

type LookupMatch struct {
	SongBlock
	Detail string `json:"detail"`
}

func lookupSession(r *web.Request) (*session.Session, *web.Response) {
	current := session.Current(r)
	if refused := gate.GateModulePage(current, catalog.ModSongqueue); refused != nil {
		return nil, refused
	}
	if current == nil {
		return nil, lookupFailed(http.StatusUnauthorized)
	}
	return current, nil
}

func lookupFailed(status int) *web.Response {
	return web.JSON(map[string]any{"ok": false}).WithStatus(status).WithHeader("Cache-Control", "no-store")
}

func lookupFound(key string, value any) *web.Response {
	return web.JSON(map[string]any{"ok": true, key: value}).WithHeader("Cache-Control", "no-store")
}

func lookupSongs(r *web.Request) *web.Response {
	current, refused := lookupSession(r)
	if refused != nil {
		return refused
	}
	kind, query := r.URL.Query().Get("kind"), strings.TrimSpace(r.URL.Query().Get("q"))
	if !slices.Contains(blockKinds, kind) || !searchable(query) {
		return lookupFailed(http.StatusBadRequest)
	}
	if link := artistLink.FindStringSubmatch(query); link != nil {
		return lookupArtist(r, SongBlock{Kind: blockArtist, ID: link[1]})
	}
	reply, err := services.From(r.Context()).SpotifySearch(r.Context(), current.EffectiveID(), query)
	if err != nil || reply.Error != "" {
		return lookupFailed(http.StatusBadGateway)
	}
	return lookupFound("matches", LookupMatches(kind, reply))
}

func searchable(query string) bool {
	return query != "" && len([]rune(query)) <= maxLookupRunes
}

func lookupArtist(r *web.Request, artist SongBlock) *web.Response {
	reply, err := services.From(r.Context()).SpotifyArtist(r.Context(), session.Current(r).EffectiveID(), artist.ID)
	if err != nil || reply.Artist == nil {
		return lookupFailed(http.StatusBadGateway)
	}
	artist.Name = reply.Artist.Name
	return lookupFound("matches", []LookupMatch{{SongBlock: artist}})
}

func LookupMatches(kind string, reply gossiprpc.SpotifySearchReply) []LookupMatch {
	tracks := reply.Tracks
	if len(tracks) == 0 && reply.Closest != nil {
		tracks = []gossiprpc.SpotifyTrack{*reply.Closest}
	}
	matches := []LookupMatch{}
	for _, track := range tracks {
		for _, match := range trackMatches(kind, track) {
			if match.valid() && !slices.ContainsFunc(matches, func(m LookupMatch) bool { return m.same(match.SongBlock) }) {
				matches = append(matches, match)
			}
		}
	}
	return matches
}

func trackMatches(kind string, track gossiprpc.SpotifyTrack) []LookupMatch {
	artists := strings.Join(track.Artists, ", ")
	switch kind {
	case blockTrack:
		return []LookupMatch{{SongBlock: SongBlock{Kind: kind, ID: track.ID, Name: track.Name}, Detail: artists}}
	case blockAlbum:
		return []LookupMatch{{SongBlock: SongBlock{Kind: kind, ID: track.AlbumID, Name: track.Album}, Detail: artists}}
	}
	if len(track.ArtistIDs) != len(track.Artists) {
		return nil
	}
	matches := make([]LookupMatch, 0, len(track.Artists))
	for i, id := range track.ArtistIDs {
		matches = append(matches, LookupMatch{SongBlock: SongBlock{Kind: kind, ID: id, Name: track.Artists[i]}, Detail: track.Name})
	}
	return matches
}

func lookupViewer(r *web.Request) *web.Response {
	if _, refused := lookupSession(r); refused != nil {
		return refused
	}
	login := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(r.URL.Query().Get("login")), "@"))
	if !validate.LoginPattern.MatchString(login) {
		return lookupFailed(http.StatusNotFound)
	}
	found := services.From(r.Context()).Identity().LookupTwitchUser(r.Context(), login)
	switch found.Kind {
	case loginresolver.Found:
		return lookupFound("viewer", BannedViewer{ID: found.Value.ID, Name: found.Value.DisplayName})
	case loginresolver.Missing:
		return lookupFailed(http.StatusNotFound)
	}
	return lookupFailed(http.StatusBadGateway)
}
