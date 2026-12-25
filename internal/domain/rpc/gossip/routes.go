// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gossiprpc

import "time"

const (
	ProviderClashRoyale = "clashroyale"
	ProviderCODM        = "codm"
	ProviderCustom      = "custom"
	ProviderFortnite    = "fortnite"
	ProviderGovee       = "govee"
	ProviderHypixel     = "hypixel"
	ProviderMCSR        = "mcsr"
	ProviderPaceman     = "paceman"
	ProviderSpotify     = "spotify"
	ProviderTTS         = "tts"
	ProviderUrchin      = "urchin"
	ProviderValorant    = "valorant"
)

const (
	EndpointAccount      = "account"
	EndpointArtist       = "artist"
	EndpointControl      = "control"
	EndpointDevices      = "devices"
	EndpointExchange     = "exchange"
	EndpointFetch        = "fetch"
	EndpointLastFort     = "lastfort"
	EndpointLastMatch    = "last_match"
	EndpointLeaderboard  = "leaderboard"
	EndpointMatches      = "matches"
	EndpointNethers      = "nethers"
	EndpointNext         = "next"
	EndpointNowPlaying   = "nowplaying"
	EndpointPersonalBest = "personal_best"
	EndpointPlayerQueue  = "playerqueue"
	EndpointPost         = "post"
	EndpointProfile      = "profile"
	EndpointQueue        = "queue"
	EndpointRank         = "rank"
	EndpointRecord       = "record"
	EndpointRestore      = "restore"
	EndpointScenes       = "scenes"
	EndpointSearch       = "search"
	EndpointSession      = "session"
	EndpointSessionEnd   = "session_end"
	EndpointSessionStart = "session_start"
	EndpointShop         = "shop"
	EndpointSniper       = "sniper"
	EndpointStats        = "stats"
	EndpointSynthesize   = "synthesize"
	EndpointTags         = "tags"
	EndpointTrack        = "track"
	EndpointUser         = "user"
	EndpointUUID         = "uuid"
	EndpointVersus       = "versus"
	EndpointVoices       = "voices"
	EndpointWeeklyRace   = "weekly_race"
)

const (
	callTimeout = 12 * time.Second

	SkipHandlerTimeout = 16 * time.Second
	// A caller that gives up before the provider reports a skip as failed after Spotify already skipped.
	skipCallTimeout = SkipHandlerTimeout + time.Second
)

type Route struct {
	Provider string
	Endpoint string
}

func (r Route) Subject(prefix string) string { return Subject(prefix, r.Provider, r.Endpoint) }

func SessionSnapshotKey(provider, channelID string) string {
	return "gossip:" + provider + ":session:" + channelID
}

const RankedWatchDue = "mcsrwatch:due"

func RankedFrameKey(stream string) string {
	return "gossip:" + ProviderMCSR + ":frame:" + stream
}

func (r Route) CallTimeout() time.Duration {
	if r == (Route{ProviderSpotify, EndpointNext}) {
		return skipCallTimeout
	}
	return callTimeout
}

func (r Route) DecodesErrorReply() bool {
	switch r {
	case Route{ProviderSpotify, EndpointNext}, Route{ProviderSpotify, EndpointPlayerQueue}:
		return true
	}
	return false
}
