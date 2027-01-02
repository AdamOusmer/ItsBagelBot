// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"net/url"
	"strings"
	"unicode/utf8"
)

type resolveKind uint8

const (
	resolveText resolveKind = iota
	resolveTrackID
	resolveAlbumID
	// resolveShareLink needs oEmbed to reveal the catalog ID in a short URL.
	resolveShareLink
	resolveInvalidLink
	resolveUnsupportedLink
)

type resolvedInput struct {
	kind resolveKind
	id   string
	// text carries normalized free text, or a case-sensitive share URL.
	text string
	raw  string
}

func (r resolvedInput) unsearchable() bool {
	if r.kind != resolveText {
		return false
	}
	return r.text == "" || utf8.RuneCountInString(r.raw) > 500
}

func (r resolvedInput) cacheKey() string {
	switch r.kind {
	case resolveTrackID:
		return "track:" + r.id
	case resolveAlbumID:
		return "album:" + r.id
	case resolveShareLink:
		return "share:" + r.text
	default:
		// A new matcher must not reuse an old cached first-result selection.
		return r.text
	}
}

// linkHosts are the hosts whose URL paths carry catalog ids.
var linkHosts = map[string]bool{
	"open.spotify.com": true,
	"play.spotify.com": true,
}

var linkKinds = map[string]resolveKind{
	"track":     resolveTrackID,
	"artist":    resolveUnsupportedLink,
	"album":     resolveAlbumID,
	"playlist":  resolveUnsupportedLink,
	"episode":   resolveUnsupportedLink,
	"show":      resolveUnsupportedLink,
	"user":      resolveUnsupportedLink,
	"audiobook": resolveUnsupportedLink,
}

type inputReference struct {
	raw, lower string
}

func classifyReference(ref inputReference) resolvedInput {
	s, lower := ref.raw, ref.lower
	switch {
	case strings.HasPrefix(lower, "spotify:"):
		return classifyURI(s)
	case strings.HasPrefix(lower, "//"):
		return classifyURL("https:" + s)
	case ref.hasWebScheme():
		return classifyURL(s)
	case ref.hasBareSpotifyHost():
		return classifyURL("https://" + s)
	case ref.containsSpotifyHost():
		return resolvedInput{kind: resolveInvalidLink}
	default:
		return resolvedInput{kind: resolveText}
	}
}

func (ref inputReference) hasWebScheme() bool {
	return strings.HasPrefix(ref.lower, "https://") || strings.HasPrefix(ref.lower, "http://")
}

func (ref inputReference) hasBareSpotifyHost() bool {
	for _, host := range []string{"open.spotify.com/", "play.spotify.com/", "spotify.link/", "spoti.fi/"} {
		if strings.HasPrefix(ref.lower, host) {
			return true
		}
	}
	return false
}

func (ref inputReference) containsSpotifyHost() bool {
	for _, host := range []string{"spotify.com/", "spotify.link/", "spoti.fi/"} {
		if strings.Contains(ref.lower, host) {
			return true
		}
	}
	return false
}

func classifyURI(s string) resolvedInput {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return resolvedInput{kind: resolveInvalidLink}
	}
	return resolveCatalogLink(linkRef{typeSeg: parts[1], id: parts[2]})
}

func classifyURL(raw string) resolvedInput {
	u, err := url.Parse(raw)
	if err != nil {
		return resolvedInput{kind: resolveInvalidLink}
	}
	if !validSpotifyURL(u) {
		return resolvedInput{kind: resolveInvalidLink}
	}
	host := spotifyHost(strings.ToLower(u.Hostname()))
	if host.isShare() {
		return resolvedInput{kind: resolveShareLink, text: u.String()}
	}
	if !linkHosts[string(host)] {
		return resolvedInput{kind: resolveText}
	}
	return classifySpotifyPath(u)
}

type spotifyHost string

func (host spotifyHost) isShare() bool {
	return host == "spotify.link" || host == "spoti.fi"
}

func validSpotifyURL(u *url.URL) bool {
	if u.Scheme != "https" && u.Scheme != "http" {
		return false
	}
	host := spotifyHost(strings.ToLower(u.Hostname()))
	if !linkHosts[string(host)] && !host.isShare() {
		return true
	}
	return u.User == nil && u.Port() == ""
}

func classifySpotifyPath(u *url.URL) resolvedInput {
	segs := catalogPath(strings.Split(strings.Trim(u.Path, "/"), "/"))
	if len(segs) == 2 && segs[0] == "s" {
		return resolvedInput{kind: resolveShareLink, text: u.String()}
	}
	segs = stripRegionalPath(segs)
	if len(segs) > 0 && strings.EqualFold(segs[0], "embed") {
		return classifyEmbedPath(u, segs[1:])
	}
	return classifyCatalogPath(segs)
}

type catalogPath []string

func stripRegionalPath(segs catalogPath) catalogPath {
	for len(segs) > 0 && strings.HasPrefix(strings.ToLower(segs[0]), "intl-") {
		segs = segs[1:]
	}
	return segs
}

func classifyEmbedPath(u *url.URL, segs catalogPath) resolvedInput {
	if len(segs) == 0 {
		return classifyURI(u.Query().Get("uri"))
	}
	return classifyCatalogPath(segs)
}

func classifyCatalogPath(segs catalogPath) resolvedInput {
	if len(segs) != 2 {
		return resolvedInput{kind: resolveInvalidLink}
	}
	return resolveCatalogLink(linkRef{typeSeg: segs[0], id: segs[1]})
}

type linkRef struct {
	typeSeg string
	id      string
}

// resolveCatalogLink maps one recognized reference onto a resolvedInput.
// Unsupported types are reported precisely; invalid IDs never become text
// searches that might queue another song. Catalog IDs are 22 base62 characters.
func resolveCatalogLink(ref linkRef) resolvedInput {
	kind, ok := linkKinds[strings.ToLower(ref.typeSeg)]
	switch {
	case !ok:
		return resolvedInput{kind: resolveInvalidLink}
	case kind == resolveUnsupportedLink:
		return resolvedInput{kind: kind}
	case len(ref.id) != 22 || !validCatalogID(ref.id):
		return resolvedInput{kind: resolveInvalidLink}
	default:
		return resolvedInput{kind: kind, id: ref.id}
	}
}

const (
	viaTrackLink = "track_link"
	viaAlbum     = "album"
	viaText      = "text"
)
