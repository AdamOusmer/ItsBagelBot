// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"slices"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

type catalogTrack struct {
	track       gossiprpc.SpotifyTrack
	title       titleForms
	credits     []matchPhrase
	creditKey   string
	artistNames []string
	derivative  bool
	arranged    bool
	isrc        string
	compilation int
	recommended bool
	filters     []searchFields
}

func readCatalogTrack(track gossiprpc.SpotifyTrack) catalogTrack {
	title := trackTitle(track.Name)
	names := slices.Clone(track.Artists)
	credits := creditWords(names)
	for _, feature := range title.features {
		words := matchWords(feature)
		if !hasExactCredit(words, credits) {
			credits = append(credits, words)
			names = append(names, feature)
		}
	}
	c := catalogTrack{track: track, title: title, artistNames: names, credits: credits, creditKey: creditSetKey(credits)}
	c.readAlbum(matchWords(track.Album))
	for _, credit := range c.credits {
		c.readCredit(credit)
	}
	return c
}

func (c *catalogTrack) readAlbum(words matchPhrase) {
	for _, tag := range recordingTags(words) {
		roles := tag.form.term.roles
		c.derivative = c.derivative || roles&albumDerivative != 0
		if roles&albumLive != 0 && c.title.roles&sourceRelease != 0 {
			c.title.addTag(tag, words, 1)
			c.title.tail = slices.Concat(c.title.tail, tag.form.words)
		}
	}
}

func (c *catalogTrack) readCredit(words matchPhrase) {
	for _, tag := range recordingTags(words) {
		roles := tag.form.term.roles
		c.derivative = c.derivative || roles&derivativeCredit != 0
		c.arranged = c.arranged || roles&arrangerCredit != 0
		if roles&creditVersion != 0 && len(tag.form.words) == len(words) {
			c.title.addTag(tag, words, 1)
			c.title.tail = slices.Concat(c.title.tail, words)
		}
	}
}

func (c catalogTrack) score(fields searchFields, credits *creditMemo) matchScore {
	title := c.title.match(fields.song)
	if !title.matched {
		score := c.scoreUnasked(fields, credits)
		if score.quality == noMatch && hasExactCredit(fields.artist, c.credits) {
			score.fields = fields
			score.artist = artistMatch{level: artistFull}
		}
		return score
	}
	artist := credits.match(fields.artist, c.credits)
	if len(fields.artist) > 0 && artist.level == artistNone {
		score := c.approximateArtist(fields, title)
		score.title, score.fields = title, fields
		return score
	}
	score := matchScore{title: title, artist: artist, fields: fields}
	score.quality = c.quality(score)
	if score.title.version && c.title.roles&remastered != 0 {
		score.preference = 1
	}
	return score
}

func (c catalogTrack) quality(score matchScore) matchQuality {
	switch {
	case c.derivative && !c.hasRecordingEvidence(score):
		return blockedRecording
	case !c.hasRecordingEvidence(score):
		return noMatch
	case c.title.unrequestedEdition(score):
		return c.editionQuality(score)
	case score.artist.level == artistPartial:
		return partialMatch
	case score.title.edits+score.artist.edits > 0:
		return fuzzyMatch
	default:
		return exactMatch
	}
}

func (t titleForms) unrequestedEdition(score matchScore) bool {
	if !t.fallbackEdition() || score.title.edition {
		return false
	}
	return !sameCompact(score.fields.song, t.full)
}

func (c catalogTrack) editionQuality(score matchScore) matchQuality {
	if c.title.edition && score.artist.level == artistNone {
		return c.title.unnamedEditionQuality()
	}
	return c.fallbackQuality(score.artist)
}

func (c catalogTrack) hasRecordingEvidence(score matchScore) bool {
	if c.derivative {
		return score.title.derivative && (score.artist.exact() || score.artist.level == artistNone)
	}
	if score.title.alias {
		return score.artist.exact()
	}
	if score.title.edits == 0 || score.title.version {
		return true
	}
	return score.artist.level != artistNone || c.supportsTitle(score.fields.song)
}

func (c catalogTrack) scoreUnasked(fields searchFields, credits *creditMemo) matchScore {
	if !c.title.blocked {
		return c.relaxedMatch(fields, credits)
	}
	title := c.title.unaskedBase(fields.song)
	if !title.matched {
		return c.matchSubtitle(fields, credits)
	}
	artist := credits.match(fields.artist, c.credits)
	if len(fields.artist) > 0 && artist.level == artistNone {
		return matchScore{}
	}
	quality := c.unaskedQuality(artist)
	return matchScore{quality: quality, title: title, artist: artist, fields: fields, preference: c.performancePreference()}
}

func (c catalogTrack) unaskedQuality(artist artistMatch) matchQuality {
	if c.derivative {
		return blockedRecording
	}
	if c.title.hasPart() && c.distinctivePart() {
		return c.fallbackQuality(artist)
	}
	if c.acceptablePerformance(artist) || c.namedEdition(artist) {
		return alternateMatch
	}
	return blockedRecording
}

func (t titleForms) unaskedBase(song matchPhrase) titleResult {
	if sameCompact(song.withoutArticle(), t.base) || sameCompact(song, t.short) {
		return titleResult{matched: true}
	}
	return titleResult{}
}

func (c catalogTrack) fallbackQuality(artist artistMatch) matchQuality {
	if artist.exact() || artist.level == artistNone {
		return fallbackMatch
	}
	return blockedRecording
}

func (c catalogTrack) primaryCredit() matchPhrase {
	if len(c.credits) == 0 {
		return nil
	}
	return c.credits[0]
}

func (c catalogTrack) supports(fields searchFields) bool {
	return slices.ContainsFunc(c.filters, func(filter searchFields) bool {
		return sameCompact(filter.song, fields.song) && sameCompact(filter.artist, fields.artist)
	})
}

func (c catalogTrack) distinctivePart() bool {
	return len(c.title.recording) == 1 && c.supportsTitle(c.title.base)
}
