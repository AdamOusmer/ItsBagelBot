// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	minimumIdentity     = 82
	titleWeight         = 60
	creditWeight        = 40
	minimumLead         = 4
	recommendationBonus = 2
	filterBonus         = 4
)

type identityEvidence struct {
	title, credit, provider int
	edits                   int
}

func (s *matchScore) measure(track catalogTrack) {
	if s.evidence.title == 0 && s.title.matched {
		s.evidence.title = similarity(s.fields.song, s.title.edits)
	}
	if s.artist.level != artistNone {
		s.evidence.credit = creditStrength(s.artist, s.fields.artist)
	}
	if s.quality != fuzzyMatch {
		return
	}
	if track.recommended {
		s.evidence.provider = recommendationBonus
	}
	if track.supports(s.fields) && s.artist.exact() {
		s.evidence.provider = filterBonus
	}
}

func creditStrength(artist artistMatch, query matchPhrase) int {
	if artist.level == artistPartial {
		return 65
	}
	return similarity(query, artist.edits)
}

func similarity(words matchPhrase, edits int) int {
	if edits == 0 {
		return 100
	}
	return max(0, 100-100*edits/max(1, words.runeCount()))
}

func (s matchScore) identity() int {
	if s.quality <= blockedRecording {
		return 0
	}
	return s.points()
}

func (s matchScore) textPoints() int {
	e := s.evidence
	points := e.title
	if len(s.fields.artist) > 0 {
		points = (titleWeight*e.title + creditWeight*e.credit) / (titleWeight + creditWeight)
	}
	return points
}

func (s matchScore) points() int {
	points := s.textPoints()
	if points == 100 {
		return points
	}
	return min(99, points+s.evidence.provider)
}

func (w rankedWindow) lead() int {
	return w.top().score.identity() - w.runnerUp
}

func (w rankedWindow) confident() bool {
	return w.top().score.textPoints() >= minimumIdentity
}

func (c catalogTrack) approximateTitle(fields searchFields, credits *creditMemo) matchScore {
	song := fields.song.withoutArticle()
	if len(song) == 0 {
		return matchScore{}
	}
	artist := credits.match(fields.artist, c.credits)
	if result := c.romanizedTitle(fields, artist); result.quality != noMatch {
		return result
	}
	if len(fields.artist) > 0 && artist.level != artistFull {
		return matchScore{}
	}
	if !artist.exact() && !c.supportsTitle(song) {
		return matchScore{}
	}
	e := alignedTitle(song, c.alignmentTitle(song, artist))
	if e.title == 0 {
		return matchScore{}
	}
	return matchScore{quality: fuzzyMatch, fields: fields, artist: artist, evidence: e, title: titleResult{matched: true, edits: e.edits}}
}

func alignedTitle(song, base matchPhrase) identityEvidence {
	if len(song) < 2 || len(base) < len(song) {
		return identityEvidence{}
	}
	extra := base[len(song):]
	if len(extra) > 0 && !canComplete(song, extra) {
		return identityEvidence{}
	}
	edits, penalty, anchored := alignmentEdits(song, base)
	if !anchored {
		return identityEvidence{}
	}
	coverage := 100 * song.runeCount() / max(1, base.runeCount())
	strength := min(similarity(song, edits), 100-penalty)
	return identityEvidence{title: strength - (100-coverage)/4, edits: edits + len(extra)}
}

func alignmentEdits(song, base matchPhrase) (int, int, bool) {
	penalty := 0
	edits, matched := 0, 0
	for i, word := range song {
		cost := wordDistance(word, base[i])
		if cost < 0 {
			return 0, 0, false
		}
		penalty = max(penalty, wordPenalty(word, base[i], cost))
		edits += cost
		if cost == 0 {
			matched++
		}
	}
	return edits, penalty, matched > 0
}

func wordPenalty(a, b string, cost int) int {
	if cost == 0 || strings.HasPrefix(a, b) {
		return 0
	}
	pair := runePair{[]rune(a), []rune(b)}
	if len(pair.a) == len(pair.b) && pair.hasTransposition() {
		return 0
	}
	length := max(len(pair.a), len(pair.b))
	if length <= 3 {
		return 100 * cost / length
	}
	return 100 * cost / (length * 4)
}

func canComplete(song, extra matchPhrase) bool {
	if len(song) < 4 || len(extra)*2 > len(song) {
		return false
	}
	return !slices.ContainsFunc(extra, numberOrMarker)
}

func wordDistance(a, b string) int {
	if a == b {
		return 0
	}
	if numberOrMarker(a) || numberOrMarker(b) {
		return -1
	}
	pair := runePair{[]rune(a), []rune(b)}
	if !pair.allowedStart() || len(pair.b) < 2 {
		return -1
	}
	return pair.editCost(a, b)
}

func (pair runePair) editCost(a, b string) int {
	limit := min(2, max(1, utf8.RuneCountInString(a)/3))
	if len(pair.b) < 6 && !strings.HasPrefix(a, b) {
		limit = 1
	}
	distance := osaDistance(pair.a, pair.b, limit)
	if distance > limit {
		return -1
	}
	return distance
}

func (c catalogTrack) approximateArtist(fields searchFields, title titleResult) matchScore {
	if title.edits != 0 || c.derivative {
		return matchScore{}
	}
	if c.title.blocked || c.arranged {
		return matchScore{}
	}
	artist := c.closestCredit(fields.artist)
	if artist.level == artistNone {
		return matchScore{}
	}
	return matchScore{quality: fuzzyMatch, fields: fields, title: title, artist: artist}
}

func (c catalogTrack) closestCredit(query matchPhrase) artistMatch {
	var best artistMatch
	if len(query) == 0 {
		return best
	}
	for i, credit := range c.credits {
		if romanEquivalent(query, credit) || stretchedCredit(query, credit) {
			return artistMatch{level: artistFull, index: i, edits: 1, corrections: []artistEdit{{query, credit}}}
		}
		if len(query) < 2 || len(query) != len(credit) {
			continue
		}
		edits := creditDistance(query, credit)
		if edits <= 0 {
			continue
		}
		artist := artistMatch{level: artistFull, index: i}
		artist.addEdit(artistEdit{query, credit}, edits)
		best = best.prefer(artist)
	}
	return best
}

func stretchedCredit(query, credit matchPhrase) bool {
	if len(query) != 1 || len(credit) != 1 {
		return false
	}
	a, b := []rune(query[0]), []rune(credit[0])
	if len(a) < 5 || len(b) != len(a)+1 {
		return false
	}
	last := a[len(a)-1]
	if !unicode.IsLetter(last) || last != a[len(a)-2] {
		return false
	}
	return slices.Equal(a, b[:len(a)]) && b[len(a)] == last
}

func creditDistance(query, credit matchPhrase) int {
	for i, word := range query {
		if word == credit[i] {
			continue
		}
		if !sameAnchors(query, credit, i) {
			return -1
		}
		return (runePair{[]rune(word), []rune(credit[i])}).creditDistance()
	}
	return 0
}

func (p runePair) creditDistance() int {
	length := min(len(p.a), len(p.b))
	if length < 6 || !slices.Equal(p.a[:2], p.b[:2]) {
		return -1
	}
	if protectedWord(p.a) || protectedWord(p.b) {
		return -1
	}
	limit := (length + 1) / 3
	d := osaDistance(p.a, p.b, limit)
	if d > limit {
		return -1
	}
	return d
}

func (c catalogTrack) alignmentTitle(song matchPhrase, artist artistMatch) matchPhrase {
	base := c.title.alignmentBase()
	if artist.level == artistNone || len(song) >= len(base) {
		return base
	}
	if !artist.exact() || artist.index < 0 {
		return nil
	}
	if !sameCompact(base[len(song):], c.credits[artist.index]) {
		return nil
	}
	return base[:len(song)]
}
