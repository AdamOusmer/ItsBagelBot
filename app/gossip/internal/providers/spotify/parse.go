// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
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
	raw  matchText
}

func (r resolvedInput) oversized() bool {
	return r.kind == resolveText && !r.raw.validLength()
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
		return "text:v11:" + r.text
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

// classify distinguishes text from catalog links and short shares. Malformed
// Spotify references are refused instead of becoming fuzzy text searches.
func classify(raw string) resolvedInput {
	s := strings.TrimSpace(raw)
	if s == "" {
		return resolvedInput{kind: resolveText}
	}
	clean := chatContent(matchText(s))
	ref := inputReference{raw: string(clean), lower: strings.ToLower(string(clean))}
	target := classifyReference(ref)
	if target.kind == resolveText {
		target.text = textCacheKey(clean)
		target.raw = clean
	}
	return target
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
	viaFiltered  = "filtered"
	viaText      = "text"
)

type searchCandidate struct {
	q             string
	name          string
	song, artist  string
	match         *searchFields
	confirmCredit matchPhrase
	operators     bool
	otherFilters  bool
	corrected     bool
	offset        int
	checkPlain    bool
	inferred      bool
}

func (c searchCandidate) hasFields() bool { return c.song != "" || c.artist != "" }

func (c searchCandidate) fields() searchFields {
	if c.match != nil {
		return *c.match
	}
	return searchFields{song: matchWords(c.song), artist: matchWords(c.artist)}
}

func (c searchCandidate) plainFallback() searchCandidate {
	q := strings.TrimSpace(c.song + " " + c.artist)
	return searchCandidate{q: q, name: viaText, song: c.song, artist: c.artist, match: c.match, corrected: c.corrected, confirmCredit: c.confirmCredit}
}

func (raw matchText) validLength() bool {
	return utf8.RuneCountInString(string(raw)) <= 500
}

func planTextSearch(raw matchText) []searchCandidate {
	s := normalizedQuery{text: normalizeText(string(raw))}
	if s.text == "" || !raw.validLength() {
		return nil
	}
	if candidate, ok := s.operatorCandidate(); ok {
		return []searchCandidate{candidate}
	}
	plain := searchCandidate{q: s.text, name: viaText}
	trimmed := normalizedQuery{text: trimLeadingFiller(matchText(s.text))}
	plan := trimmed.conventionPlan(plain)
	if trimmed == s {
		return plan
	}
	for _, candidate := range s.conventionPlan(plain) {
		if candidate.hasFields() && !alreadyPlanned(candidate, plan) {
			plan = append(plan, candidate)
		}
	}
	return plan
}

func (s normalizedQuery) conventionPlan(plain searchCandidate) []searchCandidate {
	if split := s.splitDash(); split.ok {
		return split.dashPlan(plain)
	}
	split := s.splitBy()
	first, ok := split.candidate()
	if !ok {
		return s.tightDashPlan(plain)
	}
	first.inferred = split.plainFirst
	if first.inferred || len(strings.Fields(split.left)) == 1 {
		return []searchCandidate{plain, first}
	}
	first.checkPlain = true
	return []searchCandidate{first, plain}
}

func (split textSplit) dashPlan(plain searchCandidate) []searchCandidate {
	reverse, _ := split.candidate()
	split.swap()
	first, _ := split.candidate()
	return []searchCandidate{first, reverse, plain}
}

func (s normalizedQuery) tightDashPlan(plain searchCandidate) []searchCandidate {
	left, right, ok := strings.Cut(s.text, "-")
	if !ok || strings.Contains(right, "-") {
		return []searchCandidate{plain}
	}
	if endsInDigit(left) {
		return []searchCandidate{plain}
	}
	if !strings.Contains(left, " ") || !strings.Contains(right, " ") {
		return []searchCandidate{plain}
	}
	pair := textSplit{left: left, right: right}
	first, ok := pair.candidate()
	if !ok {
		return []searchCandidate{plain}
	}
	pair.swap()
	reverse, _ := pair.candidate()
	return []searchCandidate{plain, first, reverse}
}

func endsInDigit(text string) bool {
	last, _ := utf8.DecodeLastRuneInString(text)
	return unicode.IsDigit(last)
}

func trimLeadingFiller(text matchText) string {
	words := matchPhrase(strings.Fields(string(text)))
	content := words.contentRange()
	if content.start == len(words) {
		return string(text)
	}
	return words[content.start:].text()
}

type normalizedQuery struct{ text string }

type textSplit struct {
	plainFirst  bool
	left, right string
	ok          bool
}

func (t *textSplit) swap() { t.left, t.right = t.right, t.left }

func (t textSplit) candidate() (searchCandidate, bool) {
	song := queryField(t.left).unquoted()
	artist := queryField(t.right).unquoted()
	if song == "" || artist == "" {
		return searchCandidate{}, false
	}
	return searchCandidate{
		q:      `track:"` + song + `" artist:"` + artist + `"`,
		name:   viaFiltered,
		song:   song,
		artist: artist,
	}, true
}

func (s normalizedQuery) splitBy() textSplit {
	fields := strings.Fields(s.text)
	index := 0
	for i := len(fields) - 2; i >= 1; i-- {
		if fields[i] == "by" {
			index = i
			break
		}
		switch fields[i] {
		case "di", "de", "von", "por", "par", "do", "da", "dos", "das", "av", "van", "door", "od", "af", "dello", "della":
			index = max(index, i)
		}
	}
	if index == 0 {
		return textSplit{}
	}
	return textSplit{left: strings.Join(fields[:index], " "), right: strings.Join(fields[index+1:], " "), ok: true, plainFirst: fields[index] != "by"}
}

func (q normalizedQuery) splitDash() textSplit {
	s := queryDashes.Replace(q.text)
	i := strings.Index(s, " - ")
	if i <= 0 || i+3 >= len(s) {
		return textSplit{}
	}
	return textSplit{left: strings.TrimSpace(s[:i]), right: strings.TrimSpace(s[i+3:]), ok: true}
}

var queryDashes = strings.NewReplacer(" – ", " - ", " — ", " - ", " ‒ ", " - ")

func normalizeText(s string) string {
	return norm.NFC.String(strings.ToLower(norm.NFKD.String(strings.Join(strings.Fields(s), " "))))
}

var spotifyFilter = regexp.MustCompile(`(?:^|\s)(track|artist|album|year|upc|isrc|genre|tag):(?:"([^"]+)"|(\S+))`)

func (q normalizedQuery) operatorCandidate() (searchCandidate, bool) {
	s := q.text
	matches := spotifyFilter.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		return searchCandidate{}, false
	}
	candidate := searchCandidate{q: s, name: viaText, operators: true}
	for _, match := range matches {
		switch match[1] {
		case "track":
		case "artist":
			candidate.artist = filterValue(match)
		default:
			candidate.otherFilters = true
		}
	}
	candidate.song = strings.TrimSpace(spotifyFilter.ReplaceAllStringFunc(s, filterTitle))
	return candidate, true
}

func filterValue(match []string) string {
	if match[2] != "" {
		return match[2]
	}
	return match[3]
}

func filterTitle(filter string) string {
	match := spotifyFilter.FindStringSubmatch(filter)
	if match[1] != "track" {
		return " "
	}
	return " " + filterValue(match) + " "
}
