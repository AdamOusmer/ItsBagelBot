// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package moderation

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMatchFloorRegressions(t *testing.T) {
	cases := []struct {
		name string
		skel string
		kind FloorKind
		term string
	}{
		{"bare domain", "visit grabify.link now", FloorIPLogger, "grabify.link"},
		{"domain at start", "grabify.link works fast", FloorIPLogger, "grabify.link"},
		{"domain at end", "click www.grabify.link", FloorIPLogger, "grabify.link"},
		{"www host", "go to www.grabify.link ok", FloorIPLogger, "grabify.link"},
		{"subdomain path", "see sub.grabify.link/x now friends", FloorIPLogger, "grabify.link"},
		{"https url", "open https://grabify.link/abcd ok thanks", FloorIPLogger, "grabify.link"},
		{"port", "try grabify.link:8080 now", FloorIPLogger, "grabify.link"},
		{"subdomain chain", "evil grabify.link.evil.com here", FloorIPLogger, "grabify.link"},
		{"quoted", `he said "grabify.link" out loud`, FloorIPLogger, "grabify.link"},
		{"listed comma", "hosts grabify.link, iplogger.org", FloorIPLogger, "grabify.link"},
		{"other logger", "iplogger.org is known bad", FloorIPLogger, "iplogger.org"},
		{"word entry", "that site is an ipgrabber honestly", FloorIPLogger, "ipgrabber"},
		{"prefix fusion", "notgrabify.link is harmless", FloorNone, ""},
		{"suffix plural", "grabify.links went dead", FloorNone, ""},
		{"suffix word", "the grabify.linkedin post", FloorNone, ""},
		{"short host trap", "2no.com is innocent", FloorNone, ""},
		{"tld trap", "yip.supposedly fine", FloorNone, ""},
		{"plain phrase", "get free nitro now friends", FloorScam, "free nitro"},
		{"caps and bangs", "free nitro now!!!", FloorScam, "free nitro"},
		{"hyphen fused", "this free-nitro thing", FloorScam, "free nitro"},
		{"comma separated", "free,nitro!! come", FloorScam, "free nitro"},
		{"three words", "a free gift sub today wow", FloorScam, "free gift sub"},
		{"buy followers", "you should buy followers today ok", FloorScam, "buy followers"},
		{"giveaway bait", "winner can claim your prize today", FloorScam, "claim your prize"},
		{"digit separator", "free nitro2 giveaway now", FloorScam, "free nitro"},
		{"chemistry joke", "free nitrogen for everyone", FloorNone, ""},
		{"prefix word", "carefreexit nonsense here", FloorNone, ""},
		{"plural suffix", "please buy followership", FloorNone, ""},
		{"fused token", "join freenitro giveaway ok", FloorNone, ""},
		{"unrelated", "totally normal chat about the game tonight", FloorNone, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			kind, term := MatchFloor([]byte(tt.skel))
			if kind != tt.kind || term != tt.term {
				t.Fatalf("MatchFloor(%q) = (%v, %q), want (%v, %q)", tt.skel, kind, term, tt.kind, tt.term)
			}
		})
	}
}

func TestMatchFloorPrescanParity(t *testing.T) {
	cases := []struct {
		name string
		text string
		kind FloorKind
		term string
	}{
		{"bare host", "grabify.link", FloorIPLogger, "grabify.link"},
		{"host in sentence", "check grabify.link now", FloorIPLogger, "grabify.link"},
		{"mixed case host", "Grabify.Link works", FloorIPLogger, "grabify.link"},
		{"caps host", "GRABIFY.LINK NOW", FloorIPLogger, "grabify.link"},
		{"leet host", "grabify.l1nk is up", FloorIPLogger, "grabify.link"},
		{"digit host literal", "ps3cfw.com go look", FloorIPLogger, "ps3cfw.com"},
		{"www path", "www.grabify.link/x ok", FloorIPLogger, "grabify.link"},
		{"short host", "use yip.su instead", FloorIPLogger, "yip.su"},
		{"scam plain", "get free nitro at my site", FloorScam, "free nitro"},
		{"scam caps punct", "FREE-NITRO!! come now", FloorScam, "free nitro"},
		{"scam leet", "free n1tro here folks", FloorScam, "free nitro"},
		{"scam digits separate", "buy 1337 followers now", FloorScam, "buy followers"},
		{"prefix fusion", "notgrabify.link fan page", FloorNone, ""},
		{"suffix plural", "grabify.links went dead", FloorNone, ""},
		{"tld trap", "yip.supposedly fine", FloorNone, ""},
		{"short host trap", "2no.com innocent ok", FloorNone, ""},
		{"chemistry joke", "free nitrogen is a gas", FloorNone, ""},
		{"fused token", "join freenitro giveaway", FloorNone, ""},
		{"unrelated", "gg wp nice play today", FloorNone, ""},
		{"empty text", "", FloorNone, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			kind, term := MatchFloorPrescan(tt.text)
			if kind != tt.kind || term != tt.term {
				t.Fatalf("MatchFloorPrescan(%q) = (%v, %q), want (%v, %q)", tt.text, kind, term, tt.kind, tt.term)
			}
			if skelKind, _ := MatchFloor(Normalize(nil, tt.text)); skelKind != tt.kind {
				t.Fatalf("pre-scan routed %s but MatchFloor(skeleton) rules %s", tt.kind, skelKind)
			}
		})
	}
}

func TestMatchFloorDoesNotAllocate(t *testing.T) {
	skeletons := [][]byte{
		[]byte(" a totally normal long chat message about the game we are watching tonight"),
		[]byte(" winner can claim your prize at https://grabify.link/abcd right now"),
	}
	texts := []string{
		"a totally normal short chat line about the game tonight",
		"get free nitro at grabify.link now ok",
	}

	assert.Zero(t, testing.AllocsPerRun(200, func() { MatchFloor(skeletons[0]); MatchFloor(skeletons[1]) }))
	assert.Zero(t, testing.AllocsPerRun(200, func() { MatchFloorPrescan(texts[0]); MatchFloorPrescan(texts[1]) }))
}

func TestCheckFloorMatchesWholeWordsWhateverTouchesThem(t *testing.T) {
	listed := EmbeddedLexicon().Terms(CatHate)[0]
	host := ipLoggerDomains[0]
	cases := []struct {
		name string
		text string
		want string
	}{
		{"exclamation mark", "alice hugs " + listed + "!", listed},
		{"full stop", listed + ".", listed},
		{"comma", "hello " + listed + ", welcome", listed},
		{"question mark", "is it " + listed + "?", listed},
		{"closing bracket", "(so " + listed + ")", listed},
		{"straight quotes", `No quote matching "` + listed + `".`, listed},
		{"angle quotes", "Цитат с «" + listed + "» нет.", listed},
		{"curly quotes", "“" + listed + "”", listed},
		{"dashes", "well\u2013" + listed + "-okay", listed},
		{"emoji", listed + "😀", listed},
		{"look-alike digits", "hugs " + strings.ReplaceAll(listed, "i", "1") + "!", listed},
		{"at sign", "alice hugs @" + listed, listed},
		{"fullwidth at sign", "alice hugs \uff20" + listed, listed},
		{"dollar signs", "$" + listed + "$", listed},
		{"line break", "first line\n" + listed + " second line", listed},
		{"start of a longer word", listed + "ish!", ""},
		{"middle of a longer word", `"un` + listed + `ly"`, ""},
		{"end of a longer mention", "@un" + listed, ""},
		{"host behind an at sign", "alice hugs @" + host, host},
		{"host before a dollar sign", "alice hugs " + host + "$", host},
		{"host after a line break", "first line\n" + host, host},
		{"host behind a user name in an address", "https://x@" + host + "/abc", host},
		{"longer host behind an at sign", "alice hugs @not" + host, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			term, hit := CheckFloor(tc.text)
			assert.Equal(t, tc.want, term)
			assert.Equal(t, tc.want != "", hit)
		})
	}
}

func TestCheckFloorAllocatesTwiceForAnOrdinaryLine(t *testing.T) {
	line := "a totally normal reply, with punctuation, about the game tonight!"

	assert.LessOrEqual(t, testing.AllocsPerRun(200, func() { CheckFloor(line) }), 2.0)
}

func TestCheckFloorSaveTime(t *testing.T) {
	slur := EmbeddedLexicon().Terms(CatHate)[0]
	if _, ok := CheckFloor("you absolute " + slur + " person"); !ok {
		t.Fatal("hate floor must hold at save time")
	}
	if _, ok := CheckFloor("claim your prize in the giveaway stream tonight friends"); ok {
		t.Fatal("scam phrasing must stay save-time-exempt")
	}
	if term, ok := CheckFloor("steal tokens via grabify.link now"); !ok || term != "grabify.link" {
		t.Fatalf("grabify.link: got (%q, %v)", term, ok)
	}
	if term, ok := CheckFloor("docs at sub.grabify.link/x explain"); !ok {
		t.Fatalf("subdomain: got (%q, %v)", term, ok)
	}
	if _, ok := CheckFloor("our fan page notgrabify.link is safe"); ok {
		t.Fatal("notgrabify.link must not trip the floor")
	}
	if _, ok := CheckFloor(""); ok {
		t.Fatal("empty text must be clean")
	}
}
