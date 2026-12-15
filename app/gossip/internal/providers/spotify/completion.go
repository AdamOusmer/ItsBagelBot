// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

func (s *textSearch) catalogRetry() (searchCandidate, bool) {
	if s.query.constrained() || s.best.top().score.quality == exactMatch {
		return searchCandidate{}, false
	}
	for _, track := range s.pool {
		if !track.recommended || track.derivative {
			continue
		}
		if candidate, ok := track.retryFields(s.query.fields); ok {
			return candidate, true
		}
	}
	return searchCandidate{}, false
}

func (c catalogTrack) retryFields(variants []searchFields) (searchCandidate, bool) {
	credit := c.primaryCredit()
	if len(credit) == 0 || c.arranged {
		return searchCandidate{}, false
	}
	for _, fields := range variants {
		if c.studioCompletion(fields) {
			return c.studioLookup(credit)
		}
	}
	return searchCandidate{}, false
}

func (c catalogTrack) studioCompletion(fields searchFields) bool {
	if len(fields.artist) != 0 || len(c.title.recording) != 1 {
		return false
	}
	if len(fields.song) >= len(c.title.base) || c.title.hasPart() {
		return false
	}
	return alignedTitle(fields.song, c.title.base).title >= minimumIdentity
}

func (c catalogTrack) studioLookup(credit matchPhrase) (searchCandidate, bool) {
	lookup, ok := textSplit{left: c.title.base.text(), right: credit.text()}.candidate()
	lookup.corrected = true
	return lookup, ok
}
