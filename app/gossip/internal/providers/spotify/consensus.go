// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import "slices"

func (c catalogTrack) supportsTitle(song matchPhrase) bool {
	if c.arranged {
		return false
	}
	if len(song) == 1 {
		return song.runeCount() >= 9
	}
	return len(song) >= 3 && song.runeCount() >= 10
}

func (c catalogTrack) namedEdition(artist artistMatch) bool {
	if c.derivative {
		return false
	}
	if !artist.exact() || len(c.title.base) < 2 {
		return false
	}
	return c.title.roles&bareVersion != 0 && len(c.title.recording) == 1
}

func (c catalogTrack) relaxedMatch(fields searchFields, credits *creditMemo) matchScore {
	if score := c.requestedAlternative(fields, credits); score.quality != noMatch {
		return score
	}
	if c.derivative || c.arranged {
		return matchScore{}
	}
	if c.title.fallbackEdition() {
		return matchScore{}
	}
	return c.approximateTitle(fields, credits)
}

func numberOrMarker(word string) bool {
	return protectedWord([]rune(word)) || isVersionMarker(matchPhrase{word})
}

func (m matchScore) weakTitleOnly() bool {
	return m.quality == fuzzyMatch && m.artist.level == artistNone
}

func (scorer windowScorer) embeddedCredit(song matchPhrase, track catalogTrack) bool {
	for _, other := range scorer.parts {
		if other.track.ID == track.track.ID {
			continue
		}
		if slices.ContainsFunc(other.credits, song.namesCredit) {
			return true
		}
	}
	return false
}

func (song matchPhrase) namesCredit(credit matchPhrase) bool {
	n := len(credit)
	if n < 2 || n >= len(song) {
		return false
	}
	_, start := artistIdentity(song[:n], credit)
	_, end := artistIdentity(song[len(song)-n:], credit)
	return start || end
}

func (c catalogTrack) sameID(other catalogTrack) bool { return c.track.ID == other.track.ID }

type rejectedMatch struct {
	id     string
	reason string
	points int
}

func (s matchScore) rejected(track catalogTrack) rejectedMatch {
	return rejectedMatch{id: track.track.ID, reason: s.rejection(), points: s.points()}
}

func (s matchScore) rejection() string {
	switch {
	case s.quality == blockedRecording:
		return "unasked_version"
	case s.quality != noMatch:
		return "credit_conflict"
	case s.title.matched && len(s.fields.artist) == 0:
		return "weak_title"
	case s.title.matched:
		return "title_only"
	case s.artist.level != artistNone:
		return "artist_only"
	default:
		return ""
	}
}
