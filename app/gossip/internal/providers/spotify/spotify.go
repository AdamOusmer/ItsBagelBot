// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/provider"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/ratelimit"
	"ItsBagelBot/pkg/songqueue"

	"go.uber.org/zap"
)

const (
	searchTTL     = 10 * time.Minute
	trackTTL      = time.Hour
	nowplayingTTL = 15 * time.Second
	negativeTTL   = 15 * time.Second

	httpTimeout       = 6 * time.Second
	lookupTimeout     = 8 * time.Second
	nowplayingTimeout = 8 * time.Second

	rateWindowSeconds = 60.0
	defaultRateLimit  = 30.0

	tokenPath      = "/api/token"
	searchPath     = "/v1/search"
	trackPath      = "/v1/tracks/"
	artistPath     = "/v1/artists/"
	albumPath      = "/v1/albums/"
	mePath         = "/v1/me"
	nowPlayingPath = "/v1/me/player/currently-playing"
	queuePath      = "/v1/me/player/queue"
	nextPath       = "/v1/me/player/next"

	bearerTokenType = "Bearer"

	defaultSearchLimit = 5
	maxSearchLimit     = 10

	tokenExpirySkew = 60 * time.Second
	minTokenTTL     = 30 * time.Second
)

// Config carries the provider's environment: the Spotify hosts and the
// per-broadcaster request ceiling. There are no app credentials here: the
// fleet no longer owns a Spotify application. Every broadcaster registers
// their own and every credential, app included, is resolved per caller
// just-in-time.
type Config struct {
	Bridge       bool
	BaseURL      string
	AccountsURL  string
	EmbedBaseURL string
	RateLimit    float64
}

const providerName = "spotify"

type api struct {
	songs *songqueue.SpotifyQueueObserver
	http  *core.HTTPClient
	// embeds resolves short shares without sending a broadcaster credential.
	embeds  *core.HTTPClient
	auth    *core.HTTPClient
	cache   *core.Cache
	keys    provider.SpotifyCredResolver
	log     *zap.Logger
	limiter *ratelimit.Limiter

	buckets core.Buckets
}

func New(cfg Config, d provider.Deps) provider.Provider {
	b := provider.NewProvider(providerName, d).Trusted()
	p := newAPI(cfg, d, b)
	p.songs = d.Songs
	if p.songs != nil {
		p.songs.Gossip = p
		p.songs.Share = p.sharedPlayback
	}
	b.Endpoint("search").Timeout(lookupTimeout).Handle(p.search)
	b.Endpoint("track").Timeout(lookupTimeout).Handle(p.track)
	b.Endpoint("artist").Timeout(lookupTimeout).Handle(p.artist)
	b.Endpoint("nowplaying").Timeout(nowplayingTimeout).Handle(p.nowPlaying)
	b.Endpoint("playerqueue").Timeout(nowplayingTimeout).Handle(p.observedQueue)
	b.Endpoint("exchange").Timeout(lookupTimeout).Handle(p.exchange)

	if cfg.Bridge && p.songs != nil {
		b.Endpoint("queue").Timeout(nowplayingTimeout).Handle(p.legacyQueue)
	}
	b.Endpoint("next").Timeout(16 * time.Second).Handle(p.skip)
	return b.Build()
}

func newAPI(cfg Config, d provider.Deps, b *provider.Builder) *api {
	base := strings.TrimSuffix(cfg.BaseURL, "/")
	if base == "" {
		base = "https://api.spotify.com"
	}
	accounts := strings.TrimSuffix(cfg.AccountsURL, "/")
	if accounts == "" {
		accounts = "https://accounts.spotify.com"
	}
	embeds := strings.TrimSuffix(cfg.EmbedBaseURL, "/")
	if embeds == "" {
		embeds = "https://open.spotify.com"
	}
	if cfg.RateLimit <= 0 {
		cfg.RateLimit = defaultRateLimit
	}
	return &api{
		http:    b.Client(base, nil, httpTimeout),
		auth:    b.Client(accounts, nil, httpTimeout),
		embeds:  b.Client(embeds, nil, httpTimeout),
		cache:   d.Cache,
		keys:    d.SpotifyKeys,
		log:     d.Logger(),
		limiter: d.Limiter,
		buckets: core.NewBuckets("ratelimit:gossip:spotify", cfg.RateLimit, rateWindowSeconds),
	}
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	RefreshToken string `json:"refresh_token"`
}

type accessToken struct {
	bearer      string
	broadcaster string
}

func (p *api) accessToken(ctx context.Context, broadcaster string, creds core.SpotifyCredentials) (accessToken, error) {
	fingerprint := sha256.Sum256([]byte(creds.ClientID + "\x00" + creds.RefreshToken))
	cacheKey := core.Key(providerName, "token", fmt.Sprintf("%s:%x", broadcaster, fingerprint[:16]))
	b, err := core.CachedBytes(ctx, p.cache, cacheKey, nil, func(ctx context.Context) ([]byte, time.Duration, error) {
		tok, err := p.mintToken(ctx, broadcaster, creds)
		if err != nil {
			return nil, 0, err
		}
		return []byte(tok.AccessToken), tokenCacheTTL(tok.ExpiresIn), nil
	})
	if err != nil {
		return accessToken{}, err
	}
	return accessToken{bearer: string(b), broadcaster: broadcaster}, nil
}

func tokenCacheTTL(expiresIn int) time.Duration {
	ttl := (time.Duration(expiresIn)*time.Second - tokenExpirySkew) / 2
	if ttl < minTokenTTL {
		ttl = minTokenTTL
	}
	return ttl
}

func (p *api) mintToken(ctx context.Context, broadcaster string, creds core.SpotifyCredentials) (tokenResponse, error) {
	tok, err := p.postToken(ctx, tokenRequest(url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {creds.RefreshToken},
		"client_id":     {creds.ClientID},
		"client_secret": {creds.ClientSecret},
	}))
	if err != nil {
		p.reportRefreshFailure(ctx, broadcaster, creds.RefreshToken, err)
		return tok, err
	}
	p.persistRotation(ctx, broadcaster, creds.RefreshToken, tok.RefreshToken)
	return tok, nil
}

func tokenRequest(form url.Values) core.Request {
	return core.Request{
		NoRedirects: true,
		Method:      http.MethodPost,
		Path:        tokenPath,
		Headers: map[string]string{
			"Content-Type": "application/x-www-form-urlencoded",
		},
		Body: []byte(form.Encode()),
	}
}

func (p *api) postToken(ctx context.Context, req core.Request) (tokenResponse, error) {
	var tok tokenResponse
	if err := p.auth.Do(ctx, req, &tok); err != nil {
		return tok, err
	}
	if tok.AccessToken == "" {
		return tok, fmt.Errorf("spotify token mint: empty access_token")
	}
	return tok, nil
}

func (p *api) connection(ctx context.Context, broadcaster string) (core.SpotifyCredentials, string) {
	creds, msg := p.credentials(ctx, broadcaster)
	if msg == "" && creds.RefreshToken == "" {
		msg = "no Spotify connection on file"
	}
	return creds, msg
}

func (p *api) accessTokenFor(ctx context.Context, broadcaster string) (accessToken, string) {
	creds, msg := p.connection(ctx, broadcaster)
	if msg != "" {
		return accessToken{}, msg
	}
	return p.connectedToken(ctx, broadcaster, creds)
}

func (p *api) connectedToken(ctx context.Context, broadcaster string, creds core.SpotifyCredentials) (accessToken, string) {
	tok, err := p.accessToken(ctx, broadcaster, creds)
	if err != nil {
		p.log.Warn("spotify token mint failed", zap.String("broadcaster", broadcaster), zap.Error(err))
		return accessToken{}, friendlyAuthError(err)
	}
	return tok, ""
}

func (p *api) credentials(ctx context.Context, broadcaster string) (core.SpotifyCredentials, string) {
	creds, err := p.keys.Credentials(ctx, broadcaster)
	if err != nil {
		p.log.Warn("spotify credential resolve failed", zap.String("broadcaster", broadcaster), zap.Error(err))
		return core.SpotifyCredentials{}, "could not read your Spotify connection"
	}
	if creds.ClientID == "" || creds.ClientSecret == "" {
		return core.SpotifyCredentials{}, "no Spotify app set up for this channel"
	}
	return creds, ""
}

func deadCredential(status int) bool {
	switch status {
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
		return true
	}
	return false
}

func friendlyAuthError(err error) string {
	var ue *core.UpstreamError
	if errors.As(err, &ue) && deadCredential(ue.Status) {
		return "your Spotify connection needs to be set up again"
	}
	return "could not reach Spotify"
}

func bearerHeader(token accessToken) map[string]string {
	return map[string]string{"Authorization": bearerTokenType + " " + token.bearer}
}

func spotifyFriendlyError(err error) (string, core.Pin) {
	var ue *core.UpstreamError
	if !errors.As(err, &ue) {
		return "", core.PinNone
	}
	switch ue.Status {
	case http.StatusBadRequest:
		return "invalid request", core.PinNegative
	case http.StatusNotFound:
		return "not found on Spotify", core.PinNegative
	case http.StatusForbidden:
		return "Spotify playback not permitted right now", core.PinNone
	case http.StatusTooManyRequests:
		return spotifyThrottled(ue)
	case http.StatusServiceUnavailable:
		return "Spotify is unavailable right now, try again in a moment", core.PinThrottle
	}
	return "", core.PinNone
}

func spotifyThrottled(ue *core.UpstreamError) (string, core.Pin) {
	if ue.LocalDeny {
		return "Spotify is busy right now, try again in a few seconds", core.PinNone
	}
	return "Spotify is rate limiting requests right now, try again in a moment", core.PinThrottle
}

func (p *api) fetchFailed(what, fallback string, err error) string {
	if msg, _ := spotifyFriendlyError(err); msg != "" {
		return msg
	}
	p.log.Warn(what, zap.Error(err))
	return fallback
}

type trackItem struct {
	Playable *bool  `json:"is_playable"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Artists  []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Album struct {
		Name   string `json:"name"`
		Type   string `json:"album_type"`
		Images []struct {
			URL string `json:"url"`
		} `json:"images"`
	} `json:"album"`
	ExternalIDs struct {
		ISRC string `json:"isrc"`
	} `json:"external_ids"`
	DurationMS   int64 `json:"duration_ms"`
	ExternalURLs struct {
		Spotify string `json:"spotify"`
	} `json:"external_urls"`
}

func shapeTrack(it trackItem) *gossiprpc.SpotifyTrack {
	out := &gossiprpc.SpotifyTrack{
		ID:         it.ID,
		Name:       it.Name,
		Artists:    make([]string, 0, len(it.Artists)),
		Album:      it.Album.Name,
		DurationMS: it.DurationMS,
		URL:        it.ExternalURLs.Spotify,
	}
	for _, a := range it.Artists {
		out.Artists = append(out.Artists, a.Name)
	}
	if len(it.Album.Images) > 0 {
		out.ImageURL = it.Album.Images[0].URL
	}
	return out
}

type artistItem struct {
	Name      string   `json:"name"`
	Genres    []string `json:"genres"`
	Followers struct {
		Total int64 `json:"total"`
	} `json:"followers"`
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
	ExternalURLs struct {
		Spotify string `json:"spotify"`
	} `json:"external_urls"`
}

func shapeArtist(id string, it artistItem) *gossiprpc.SpotifyArtist {
	out := &gossiprpc.SpotifyArtist{
		ID:        id,
		Name:      it.Name,
		Genres:    it.Genres,
		Followers: it.Followers.Total,
		URL:       it.ExternalURLs.Spotify,
	}
	if len(it.Images) > 0 {
		out.ImageURL = it.Images[0].URL
	}
	return out
}

func validCatalogID(id string) bool {
	if id == "" || len(id) > 22 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= '0' && r <= '9', r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z':
		default:
			return false
		}
	}
	return true
}

type searchResponse struct {
	Best struct {
		Items []trackItem `json:"items"`
	} `json:"best_match"`
	Tracks struct {
		Items []trackItem `json:"items"`
	} `json:"tracks"`
}

type albumResponse struct {
	Name   string `json:"name"`
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
	Tracks struct {
		Items []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Artists []struct {
				Name string `json:"name"`
			} `json:"artists"`
			DurationMS   int64 `json:"duration_ms"`
			ExternalURLs struct {
				Spotify string `json:"spotify"`
			} `json:"external_urls"`
		} `json:"items"`
	} `json:"tracks"`
}

func (p *api) search(ctx context.Context, req gossiprpc.Request) any {
	if msg := missingSearchInput(req); msg != "" {
		return gossiprpc.SpotifySearchReply{Error: msg}
	}
	broadcaster := strings.TrimSpace(req.ChannelID)

	target := classify(req.Query)
	if target.oversized() {
		return gossiprpc.SpotifySearchReply{ResolvedAs: viaText}
	}

	if target.kind == resolveUnsupportedLink {
		return gossiprpc.SpotifySearchReply{Error: "that Spotify link type isn't supported; share a track or album"}
	}
	if target.kind == resolveInvalidLink {
		return gossiprpc.SpotifySearchReply{Error: "invalid request"}
	}

	limit := clampSearchLimit(req.Limit)
	ttl := trackTTL
	if target.kind == resolveText {
		ttl = searchTTL
	}
	return p.cachedRead(ctx, broadcaster, readPlan{
		key: core.Key(providerName, "search", fmt.Sprintf("%s|%d|%s", broadcaster, limit, target.cacheKey())),
		ttl: ttl, log: "spotify search fetch failed", fallback: "track search failed",
		failure: func(msg string) any { return gossiprpc.SpotifySearchReply{Error: msg} },
		fetch: func(ctx context.Context, tok accessToken) (any, error) {
			return p.searchTarget(ctx, tok, target, limit)
		},
	})
}

func (p *api) searchTarget(ctx context.Context, tok accessToken, target resolvedInput, limit int) (gossiprpc.SpotifySearchReply, error) {
	switch target.kind {
	case resolveTrackID:
		return p.trackSearch(ctx, tok, target.id)
	case resolveAlbumID:
		return p.albumTracks(ctx, tok, target.id, limit)
	case resolveShareLink:
		return p.shareLinkFetch(ctx, tok, target.text, limit)
	default:
		return p.searchText(ctx, tok, textSearchRequest{raw: target.raw, limit: limit})
	}
}

func missingSearchInput(req gossiprpc.Request) string {
	if strings.TrimSpace(req.Query) == "" {
		return "missing search query"
	}
	if strings.TrimSpace(req.ChannelID) == "" {
		return "missing channel"
	}
	return ""
}

func clampSearchLimit(limit int) int {
	if limit <= 0 {
		return defaultSearchLimit
	}
	if limit > maxSearchLimit {
		return maxSearchLimit
	}
	return limit
}

func (p *api) fetchTrack(ctx context.Context, tok accessToken, id string) (*gossiprpc.SpotifyTrack, error) {
	var it trackItem
	if err := p.do(ctx, tok, core.Request{Method: http.MethodGet, Path: trackPath + id}, &it); err != nil {
		return nil, err
	}
	return shapeTrack(it), nil
}

func (p *api) trackSearch(ctx context.Context, tok accessToken, id string) (gossiprpc.SpotifySearchReply, error) {
	track, err := p.fetchTrack(ctx, tok, id)
	if err != nil {
		return gossiprpc.SpotifySearchReply{}, err
	}
	return gossiprpc.SpotifySearchReply{ResolvedAs: viaTrackLink, Tracks: []gossiprpc.SpotifyTrack{*track}}, nil
}

func (p *api) runSearch(ctx context.Context, tok accessToken, c searchCandidate) ([]catalogTrack, error) {
	q := url.Values{"q": {c.q}, "best_match": {"true"}, "type": {"track"}, "limit": {strconv.Itoa(maxSearchLimit)}}
	if c.offset > 0 {
		q.Set("offset", strconv.Itoa(c.offset))
	}
	var resp searchResponse
	if err := p.do(ctx, tok, core.Request{Method: http.MethodGet, Path: searchPath, Query: q}, &resp); err != nil {
		return nil, err
	}
	return resp.candidates(), nil
}

func (resp searchResponse) results() ([]trackItem, string) {
	items := resp.Tracks.Items
	best := ""
	if len(resp.Best.Items) > 0 {
		winner := resp.Best.Items[0]
		best = winner.ID
		if !slices.ContainsFunc(items, func(it trackItem) bool { return it.ID == best }) {
			items = append(items, winner)
		}
	}
	return items, best
}

func (resp searchResponse) candidates() []catalogTrack {
	items, best := resp.results()
	window := make([]catalogTrack, 0, len(items))
	for _, it := range items {
		if it.ID == "" {
			continue
		}
		if it.Playable != nil && !*it.Playable {
			continue
		}
		track := readCatalogTrack(*shapeTrack(it))
		track.isrc = it.ExternalIDs.ISRC
		track.recommended = best != "" && best == it.ID
		if it.Album.Type == "compilation" {
			track.compilation = 1
		}
		window = append(window, track)
	}
	return window
}

func (p *api) albumTracks(ctx context.Context, tok accessToken, id string, limit int) (gossiprpc.SpotifySearchReply, error) {
	var resp albumResponse
	if err := p.do(ctx, tok, core.Request{Method: http.MethodGet, Path: albumPath + id}, &resp); err != nil {
		return gossiprpc.SpotifySearchReply{}, err
	}
	reply := gossiprpc.SpotifySearchReply{
		ResolvedAs: viaAlbum,
		Tracks:     make([]gossiprpc.SpotifyTrack, 0, len(resp.Tracks.Items)),
	}
	image := ""
	if len(resp.Images) > 0 {
		image = resp.Images[0].URL
	}
	for _, it := range resp.Tracks.Items {
		track := gossiprpc.SpotifyTrack{
			ID:         it.ID,
			Name:       it.Name,
			Artists:    make([]string, 0, len(it.Artists)),
			Album:      resp.Name,
			DurationMS: it.DurationMS,
			URL:        it.ExternalURLs.Spotify,
			ImageURL:   image,
		}
		for _, a := range it.Artists {
			track.Artists = append(track.Artists, a.Name)
		}
		reply.Tracks = append(reply.Tracks, track)
	}
	return truncateTracks(reply, limit), nil
}

func truncateTracks(reply gossiprpc.SpotifySearchReply, limit int) gossiprpc.SpotifySearchReply {
	if len(reply.Tracks) > limit {
		reply.Tracks = reply.Tracks[:limit]
	}
	return reply
}

func (p *api) track(ctx context.Context, req gossiprpc.Request) any {
	id := strings.TrimSpace(req.TrackID)
	if !validCatalogID(id) {
		return gossiprpc.SpotifyTrackReply{Error: "invalid track id"}
	}
	broadcaster := strings.TrimSpace(req.ChannelID)
	if broadcaster == "" {
		return gossiprpc.SpotifyTrackReply{Error: "missing channel"}
	}

	return p.cachedRead(ctx, broadcaster, readPlan{
		key: core.Key(providerName, "track", broadcaster+"|"+id),
		ttl: trackTTL, log: "spotify track fetch failed", fallback: "track lookup failed",
		failure: func(msg string) any { return gossiprpc.SpotifyTrackReply{Error: msg} },
		fetch: func(ctx context.Context, tok accessToken) (any, error) {
			track, err := p.fetchTrack(ctx, tok, id)
			return gossiprpc.SpotifyTrackReply{Track: track}, err
		},
	})
}

type artistResponse struct {
	artistItem
	ID string `json:"id"`
}

func (p *api) artist(ctx context.Context, req gossiprpc.Request) any {
	id := strings.TrimSpace(req.ArtistID)
	if !validCatalogID(id) {
		return gossiprpc.SpotifyArtistReply{Error: "invalid artist id"}
	}
	broadcaster := strings.TrimSpace(req.ChannelID)
	if broadcaster == "" {
		return gossiprpc.SpotifyArtistReply{Error: "missing channel"}
	}

	return p.cachedRead(ctx, broadcaster, readPlan{
		key: core.Key(providerName, "artist", broadcaster+"|"+id),
		ttl: trackTTL, log: "spotify artist fetch failed", fallback: "artist lookup failed",
		failure: func(msg string) any { return gossiprpc.SpotifyArtistReply{Error: msg} },
		fetch: func(ctx context.Context, tok accessToken) (any, error) {
			var resp artistResponse
			if err := p.do(ctx, tok, core.Request{Method: http.MethodGet, Path: artistPath + id}, &resp); err != nil {
				return nil, err
			}
			return gossiprpc.SpotifyArtistReply{Artist: shapeArtist(resp.ID, resp.artistItem)}, nil
		},
	})
}

type nowPlayingResponse struct {
	IsPlaying  bool      `json:"is_playing"`
	ProgressMS int64     `json:"progress_ms"`
	Item       trackItem `json:"item"`
}

func (p *api) nowPlaying(ctx context.Context, req gossiprpc.Request) any {
	broadcaster := strings.TrimSpace(req.ChannelID)
	if broadcaster == "" {
		return gossiprpc.SpotifyNowPlayingReply{Error: "missing channel"}
	}

	return p.cachedRead(ctx, broadcaster, readPlan{
		key: core.Key(providerName, "nowplaying", broadcaster),
		ttl: nowplayingTTL, log: "spotify now-playing fetch failed", fallback: "could not reach Spotify",
		failure: func(msg string) any { return gossiprpc.SpotifyNowPlayingReply{Error: msg} },
		fetch: func(ctx context.Context, tok accessToken) (any, error) {
			resp, err := p.readNowPlaying(ctx, tok)
			if err != nil {
				return nil, err
			}
			reply := gossiprpc.SpotifyNowPlayingReply{IsPlaying: resp.IsPlaying, ProgressMS: resp.ProgressMS}
			if resp.IsPlaying && resp.Item.ID != "" {
				reply.Track = shapeTrack(resp.Item)
				if p.songs != nil {
					p.syncPlaying(ctx, broadcaster, resp.Item.ID)
				}
			}
			return reply, nil
		},
	})
}

// playerQueue deliberately bypasses the now-playing cache. A 15-second-old
// snapshot can still contain a track that was just skipped, which would make
// the request list advance to the wrong song.
func (p *api) playerQueue(ctx context.Context, req gossiprpc.Request) gossiprpc.SpotifyQueueReply {
	broadcaster := strings.TrimSpace(req.ChannelID)
	if broadcaster == "" {
		return gossiprpc.SpotifyQueueReply{Error: "missing channel"}
	}
	tok, msg := p.accessTokenFor(ctx, broadcaster)
	if msg != "" {
		return gossiprpc.SpotifyQueueReply{Error: msg}
	}
	known := strings.TrimSpace(req.TrackID)
	if known == "" {
		return p.readQueue(ctx, tok, req.Progress)
	}
	now, err := p.readNowPlaying(ctx, tok)
	if err != nil {
		return p.queueFailed("spotify now-playing read failed", err)
	}
	if now.Item.ID == known {
		return now.unchanged()
	}
	reply := p.readQueue(followupRead(ctx), tok, false)
	now.applyTo(&reply)
	return reply
}

func (p *api) readQueue(ctx context.Context, tok accessToken, progress bool) gossiprpc.SpotifyQueueReply {
	var resp queueResponse
	if err := p.do(ctx, tok, core.Request{Method: http.MethodGet, Path: queuePath}, &resp); err != nil {
		return p.queueFailed("spotify queue read failed", err)
	}
	reply := resp.reply()
	if progress && reply.Current != nil {
		p.attachProgress(followupRead(ctx), tok, &reply)
	}
	return reply
}

func (p *api) queueFailed(what string, err error) gossiprpc.SpotifyQueueReply {
	reply := gossiprpc.SpotifyQueueReply{Error: p.fetchFailed(what, "could not reach Spotify", err)}
	var ue *core.UpstreamError
	if errors.As(err, &ue) {
		reply.RetryAfterMS = ue.RetryAfter.Milliseconds()
	}
	return reply
}

func (p *api) readNowPlaying(ctx context.Context, tok accessToken) (nowPlayingResponse, error) {
	var resp nowPlayingResponse
	err := p.do(ctx, tok, core.Request{Method: http.MethodGet, Path: nowPlayingPath}, &resp)
	return resp, err
}

func (n nowPlayingResponse) unchanged() gossiprpc.SpotifyQueueReply {
	reply := gossiprpc.SpotifyQueueReply{Current: shapeTrack(n.Item), Unchanged: true}
	n.applyTo(&reply)
	return reply
}

func (n nowPlayingResponse) applyTo(reply *gossiprpc.SpotifyQueueReply) {
	if reply.Current == nil || n.Item.ID != reply.Current.ID {
		return
	}
	reply.ProgressMS = n.ProgressMS
	reply.DurationMS = reply.Current.DurationMS
	if reply.DurationMS == 0 {
		reply.DurationMS = n.Item.DurationMS
	}
	reply.Playing = n.IsPlaying
}

type queueResponse struct {
	Current trackItem   `json:"currently_playing"`
	Queue   []trackItem `json:"queue"`
}

func (q queueResponse) reply() gossiprpc.SpotifyQueueReply {
	reply := gossiprpc.SpotifyQueueReply{UpNext: make([]gossiprpc.SpotifyTrack, 0, len(q.Queue))}
	if q.Current.ID != "" {
		reply.Current = shapeTrack(q.Current)
	}
	for _, item := range q.Queue {
		if item.ID != "" {
			reply.UpNext = append(reply.UpNext, *shapeTrack(item))
		}
	}
	return reply
}

// Progress is decoration: a failed read leaves the queue reply intact.
func (p *api) attachProgress(ctx context.Context, tok accessToken, reply *gossiprpc.SpotifyQueueReply) {
	now, err := p.readNowPlaying(ctx, tok)
	if err == nil {
		now.applyTo(reply)
		return
	}
	var ue *core.UpstreamError
	if errors.As(err, &ue) {
		reply.RetryAfterMS = ue.RetryAfter.Milliseconds()
	}
}

func exchangeError(err error) string {
	var upstream *core.UpstreamError
	if errors.As(err, &upstream) && invalidClient(upstream) {
		return gossiprpc.SpotifyCodeInvalidClient
	}
	return friendlyAuthError(err)
}

func (p *api) exchange(ctx context.Context, req gossiprpc.Request) any {
	broadcaster := strings.TrimSpace(req.ChannelID)
	if broadcaster == "" {
		return gossiprpc.SpotifyExchangeReply{Error: "missing channel"}
	}
	if req.SpotifyApp != nil {
		return p.checkApp(ctx, req)
	}
	code := strings.TrimSpace(req.Code)
	redirect := strings.TrimSpace(req.RedirectURI)
	if code == "" || redirect == "" {
		return gossiprpc.SpotifyExchangeReply{Error: "missing authorization code"}
	}

	creds, msg := p.credentials(ctx, broadcaster)
	if msg != "" {
		return gossiprpc.SpotifyExchangeReply{Error: msg}
	}

	tok, err := p.postToken(ctx, tokenRequest(url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirect},
		"client_id":     {creds.ClientID},
		"client_secret": {creds.ClientSecret},
	}))
	if err != nil {
		p.log.Warn("spotify code exchange failed", zap.String("broadcaster", broadcaster), zap.Error(err))
		return gossiprpc.SpotifyExchangeReply{Error: exchangeError(err)}
	}

	p.clearDenials(ctx, broadcaster)
	if refusal := p.accountRefusal(ctx, accessToken{bearer: tok.AccessToken, broadcaster: broadcaster}); refusal != "" {
		return gossiprpc.SpotifyExchangeReply{Error: refusal}
	}
	return gossiprpc.SpotifyExchangeReply{RefreshToken: tok.RefreshToken, Scopes: splitScopes(tok.Scope)}
}

type meResponse struct {
	Product string `json:"product"`
}

func (p *api) accountRefusal(ctx context.Context, tok accessToken) string {
	checkCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	var me meResponse
	refusal := connectRefusal(me.Product, p.do(checkCtx, tok, core.Request{Method: http.MethodGet, Path: mePath}, &me))
	if refusal != "" {
		p.log.Info("spotify connect refused", zap.String("broadcaster", tok.broadcaster), zap.String("refusal", refusal))
	}
	return refusal
}

func connectRefusal(product string, err error) string {
	var ue *core.UpstreamError
	switch {
	case errors.As(err, &ue) && ue.Status == http.StatusForbidden:
		return forbiddenRefusal(ue.Message)
	case err == nil && freePlan(product):
		return gossiprpc.SpotifyCodePremium
	}
	return ""
}

func freePlan(product string) bool { return product != "" && product != "premium" }

// Spotify answers an account missing from a development-mode app's users with a plain-text 403, which parses to an empty message.
func forbiddenRefusal(message string) string {
	if message == "" || strings.Contains(strings.ToLower(message), "registered") {
		return gossiprpc.SpotifyCodeNotRegistered
	}
	return gossiprpc.SpotifyCodeOwnerPremium
}

func splitScopes(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool { return r == ' ' || r == ',' })
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func (p *api) playerWrite(ctx context.Context, req gossiprpc.Request, write core.Request) gossiprpc.SpotifyPlayerReply {
	broadcaster := strings.TrimSpace(req.ChannelID)
	if broadcaster == "" {
		return gossiprpc.SpotifyPlayerReply{Error: "missing channel"}
	}
	tok, msg := p.accessTokenFor(ctx, broadcaster)
	if msg != "" {
		if msg == "could not reach Spotify" {
			return gossiprpc.SpotifyPlayerReply{Error: msg, Code: gossiprpc.SpotifyCodeNotSent}
		}
		return gossiprpc.SpotifyPlayerReply{Error: msg, Code: gossiprpc.SpotifyCodeWriteRefused}
	}
	if err := p.do(ctx, tok, write, nil); err != nil {
		return p.playerFailed(err)
	}
	return gossiprpc.SpotifyPlayerReply{}
}

func (p *api) playerFailed(err error) gossiprpc.SpotifyPlayerReply {
	var unsent unsentWrite
	if errors.As(err, &unsent) {
		return unsentReply(unsent.cause)
	}
	var ue *core.UpstreamError
	if errors.As(err, &ue) {
		if reply, ok := playerRefusal(ue); ok {
			return reply
		}
	}
	return gossiprpc.SpotifyPlayerReply{Error: p.fetchFailed("spotify player write failed", "could not reach Spotify", err)}
}

func unsentReply(err error) gossiprpc.SpotifyPlayerReply {
	var ue *core.UpstreamError
	if errors.As(err, &ue) && ue.RetryAfter > 0 {
		msg, _ := spotifyThrottled(ue)
		return gossiprpc.SpotifyPlayerReply{Error: msg, Code: gossiprpc.SpotifyCodeThrottled, RetryAfterMS: ue.RetryAfter.Milliseconds()}
	}
	return gossiprpc.SpotifyPlayerReply{Error: "could not reach Spotify", Code: gossiprpc.SpotifyCodeNotSent}
}

func playerRefusal(ue *core.UpstreamError) (gossiprpc.SpotifyPlayerReply, bool) {
	switch ue.Status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return gossiprpc.SpotifyPlayerReply{Error: "Spotify refused the playback request", Code: gossiprpc.SpotifyCodeWriteRefused}, true
	case http.StatusTooManyRequests:
		msg, _ := spotifyThrottled(ue)
		return gossiprpc.SpotifyPlayerReply{Error: msg, Code: gossiprpc.SpotifyCodeThrottled, RetryAfterMS: ue.RetryAfter.Milliseconds()}, true
	case http.StatusNotFound:
		return gossiprpc.SpotifyPlayerReply{Error: "no active Spotify device, start playing something first", Code: gossiprpc.SpotifyCodeNoDevice}, true
	case http.StatusForbidden:
		return playerForbidden(ue), true
	case http.StatusUnauthorized:
		return gossiprpc.SpotifyPlayerReply{Error: "your Spotify connection needs to be set up again", Code: gossiprpc.SpotifyCodeReauth}, true
	}
	return gossiprpc.SpotifyPlayerReply{}, false
}

func playerForbidden(ue *core.UpstreamError) gossiprpc.SpotifyPlayerReply {
	msg := strings.ToUpper(ue.Message)
	switch {
	case strings.Contains(msg, "PREMIUM"):
		return gossiprpc.SpotifyPlayerReply{Error: "Spotify Premium is required for queue control", Code: gossiprpc.SpotifyCodePremium}
	case strings.Contains(msg, "SCOPE"):
		return gossiprpc.SpotifyPlayerReply{Error: "the Spotify connection is missing playback control, reconnect it on the dashboard", Code: gossiprpc.SpotifyCodeScope}
	}
	reason, _ := spotifyFriendlyError(ue)
	return gossiprpc.SpotifyPlayerReply{Error: reason, Code: gossiprpc.SpotifyCodeWriteRefused}
}

func (p *api) queueTrack(ctx context.Context, req gossiprpc.Request) gossiprpc.SpotifyPlayerReply {
	id := strings.TrimSpace(req.TrackID)
	if id == "" {
		return gossiprpc.SpotifyPlayerReply{Error: "missing track"}
	}
	q := url.Values{"uri": {"spotify:track:" + id}}
	return p.playerWrite(ctx, req, core.Request{Method: http.MethodPost, Path: queuePath, Query: q})
}

func (p *api) next(ctx context.Context, req gossiprpc.Request) gossiprpc.SpotifyPlayerReply {
	return p.playerWrite(ctx, req, core.Request{Method: http.MethodPost, Path: nextPath})
}
