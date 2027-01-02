// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gossiprpc

// Sesame matches these sentences to pick the chat reply; rewording one needs both services released together.
const (
	RefusalNoGoveeKey = "no Govee API key on file"
	RefusalGoveeBusy  = "too many light changes, slow down"

	RefusalSpotifyNotConnected   = "no Spotify connection on file"
	RefusalSpotifyNoApp          = "no Spotify app set up for this channel"
	RefusalSpotifyReconnect      = "your Spotify connection needs to be set up again"
	RefusalSpotifyMissingScope   = "the Spotify connection is missing playback control, reconnect it on the dashboard"
	RefusalSpotifyPremium        = "Spotify Premium is required for queue control"
	RefusalSpotifyNoDevice       = "no active Spotify device, start playing something first"
	RefusalSpotifyUnavailable    = "Spotify is unavailable right now, try again in a moment"
	RefusalSpotifyBusy           = "Spotify is busy right now, try again in a few seconds"
	RefusalSpotifyBusyShortly    = "Spotify is busy right now, try again in a moment"
	RefusalSpotifyRateLimited    = "Spotify is rate limiting requests right now, try again in a moment"
	RefusalSpotifyLinkType       = "that Spotify link type isn't supported; share a track or album"
	RefusalSpotifyNotFound       = "not found on Spotify"
	RefusalSpotifyUnreadable     = "could not read your Spotify connection"
	RefusalSpotifyUnreachable    = "could not reach Spotify"
	RefusalSpotifyInvalidRequest = "invalid request"
	RefusalSpotifyNotPermitted   = "Spotify playback not permitted right now"
)
