// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"slices"
	"strings"
	"unicode"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"bagel.local/policy/ranking"

	"golang.org/x/text/unicode/norm"
)

type closestTrack struct {
	words  []string
	shared int
	track  *gossiprpc.SpotifyTrack
}

func newClosestTrack(query string) *closestTrack {
	return &closestTrack{words: foldedWords(query)}
}

func (c *closestTrack) see(items []ranking.Item) {
	for _, item := range items {
		if item.ID == "" || unplayable(item) {
			continue
		}
		shared := c.sharedWith(item.Track)
		if shared > c.shared && 2*shared >= len(c.words) {
			track := gossiprpc.SpotifyTrack(item.Track)
			c.shared, c.track = shared, &track
		}
	}
}

func unplayable(item ranking.Item) bool { return item.Playable != nil && !*item.Playable }

func (c *closestTrack) sharedWith(track ranking.Track) int {
	have := foldedWords(track.Name + " " + strings.Join(track.Artists, " "))
	shared := 0
	for _, word := range c.words {
		if slices.Contains(have, word) {
			shared++
		}
	}
	return shared
}

func foldedWords(text string) []string {
	folded := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) || r == '\'' || r == '’' {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFKD.String(text))
	words := strings.FieldsFunc(folded, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	slices.Sort(words)
	return slices.Compact(words)
}
