// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"slices"
	"strings"
)

const (
	studioPreference = 5
	remixPreference  = 1
)

func (c catalogTrack) acceptablePerformance(artist artistMatch) bool {
	if c.derivative || c.arranged {
		return false
	}
	if artist.level == artistNone {
		specific := len(c.title.base.withoutArticle()) >= 2 || c.recommended
		return specific && c.performancePreference() > 0
	}
	if !artist.exact() {
		return false
	}
	return c.performancePreference() > 0
}

func (c catalogTrack) performancePreference() int {
	if len(c.title.recording) == 0 {
		return 0
	}
	rank := studioPreference
	for _, tag := range c.title.recording {
		rank = min(rank, tag.performanceRank())
	}
	if rank == remixPreference && len(c.title.recording) > 1 {
		return 0
	}
	return rank
}

func (tag recordingTag) performanceRank() int {
	switch tag.form.term.id {
	case "edit":
		return 4
	case "acoustic", "stripped":
		return 3
	case "live":
		return 2
	case "remix":
		return remixPreference
	}
	return 0
}

func (c catalogTrack) requestedAlternative(fields searchFields, credits *creditMemo) matchScore {
	if c.derivative || c.title.fallbackEdition() {
		return matchScore{}
	}
	suffix := c.title.versionSuffix(fields.song)
	if len(suffix) == 0 {
		return c.omittedArticle(fields, credits)
	}
	if !optionalEdition(suffix) {
		return matchScore{}
	}
	artist := credits.match(fields.artist, c.credits)
	if !artist.exact() {
		return matchScore{}
	}
	preference := c.alternativePreference(suffix)
	if preference == 0 {
		return matchScore{}
	}
	return matchScore{quality: alternateMatch, artist: artist, fields: fields, title: titleResult{matched: true}, preference: preference}
}

func (c catalogTrack) alternativePreference(suffix matchPhrase) int {
	if !c.title.blocked {
		return studioPreference
	}
	rank := c.performancePreference()
	if rank == 0 {
		return 0
	}
	wanted := readVersionRequest(suffix).tags
	if slices.ContainsFunc(c.title.recording, func(tag recordingTag) bool {
		return hasVersion(wanted, tag)
	}) {
		return studioPreference + 1
	}
	return rank
}

func optionalEdition(suffix matchPhrase) bool {
	request := readVersionRequest(suffix)
	if !slices.ContainsFunc(request.tags, optionalTag) {
		return false
	}
	for _, tag := range request.tags {
		if !optionalTag(tag) && tag.form.term.roles&bareVersion == 0 {
			return false
		}
	}
	return request.onlyReleaseYears()
}

func (request versionRequest) onlyReleaseYears() bool {
	for _, i := range request.extras {
		if request.roles&remastered == 0 || !releaseYear(request.words[i]) {
			return false
		}
	}
	return true
}

func optionalTag(tag recordingTag) bool {
	switch tag.form.term.id {
	case "remaster", "edit", "acoustic", "live", "remix", "stripped":
		return true
	case "sped up", "slowed", "reverb", "nightcore", "extended", "mix", "radio", "album edit", "video edit":
		return true
	}
	return false
}

func releaseYear(word string) bool {
	return len(word) == 4 && word >= "1900" && word <= "2099" && strings.Trim(word, "0123456789") == ""
}

func (c catalogTrack) matchSubtitle(fields searchFields, credits *creditMemo) matchScore {
	if !c.matchesIntro(fields.song) {
		return c.requestedAlternative(fields, credits)
	}
	artist := credits.match(fields.artist, c.credits)
	if !artist.exact() || c.derivative {
		return matchScore{}
	}
	return matchScore{quality: alternateMatch, artist: artist, fields: fields, title: titleResult{matched: true}}
}

func (c catalogTrack) matchesIntro(song matchPhrase) bool {
	full := c.title.full
	if len(song) < 5 {
		return false
	}
	if len(full) != len(song)+1 || full[len(song)] != "intro" {
		return false
	}
	return slices.Equal(song, full[:len(song)])
}

func (c catalogTrack) omittedArticle(fields searchFields, credits *creditMemo) matchScore {
	if !c.title.missingArticle(fields.song) {
		return matchScore{}
	}
	artist := credits.match(fields.artist, c.credits)
	if !artist.exact() || c.arranged {
		return matchScore{}
	}
	preference := studioPreference
	if c.title.blocked {
		preference = c.performancePreference()
	}
	if preference == 0 {
		return matchScore{}
	}
	return matchScore{quality: alternateMatch, artist: artist, fields: fields, title: titleResult{matched: true}, preference: preference}
}

func (t titleForms) missingArticle(song matchPhrase) bool {
	if len(song) < 5 || song.runeCount() < 12 {
		return false
	}
	for i, word := range song {
		if !optionalArticle(word) {
			continue
		}
		if sameCompact(slices.Concat(song[:i], song[i+1:]), t.base) {
			return true
		}
	}
	return false
}

func optionalArticle(word string) bool {
	switch word {
	case "a", "an", "the", "un", "une":
		return true
	}
	return false
}
