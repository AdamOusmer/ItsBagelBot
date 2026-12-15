// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"net/http"
	"testing"

	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
)

func TestSearchBestAvailableEdition(t *testing.T) {
	runMatcherCases(t, []matcherCase{
		namedTrack("live fallback", "all i wanted paramore", "All I Wanted - Live", "Paramore"),
		namedTrack("missing requested acoustic", "all i wanted acoustic paramore", "All I Wanted", "Paramore"),
		namedTrack("explicit artist with only live available", "all i wanted by paramore", "All I Wanted (Live)", "Paramore"),
		pickIn("requested performance among multiple tags", "echo acoustic by mira", "concert", searchTrack("studio", "Echo", "Mira"), searchTrack("concert", "Echo (Live) [Acoustic]", "Mira")),
		rejectTrack("unsupported tag among multiple tags", "echo by mira", "Echo (Live) [Karaoke]", "Mira"),
		namedTrack("stripped", "hello adele", "Hello (Stripped)", "Adele"),
		namedTrack("remixed", "hello adele", "Hello (Remixed)", "Adele"),
		namedTrack("live at the bbc", "hello adele", "Hello - Live at the BBC", "Adele"),
		namedTrack("en vivo tail", "hello adele", "Hello - En Vivo", "Adele"),
		namedTrack("ao vivo tail", "hello adele", "Hello - Ao Vivo", "Adele"),
		namedTrack("rmx tail", "hello adele", "Hello - Rmx", "Adele"),
		namedTrack("misspelled acoustic with only studio available", "hello acustic adele", "Hello", "Adele"),
		namedTrack("edit and year", "west coast - winter bells edited remastered 2011", "Winter Bells [Edited Version] - Remastered 2011 / Edited Version", "West Coast"),
		pickIn("connector inside guest name", "after dark by eva van dijk", "duet", searchTrack("duet", "After Dark", "Nova", "Eva Van Dijk")),
		namedTrack("request verb before title", "joue la nuit de lune", "La Nuit", "Lune"),
		namedTrack("literal verb in title", "toca la luz", "Toca La Luz", "Rosita"),
		rejectTrack("verb requires artist", "toca la luz", "La Luz", "Rosita"),
		namedTrack("italian credit", "la notte di luca vale", "La Notte", "Luca Vale"),
		namedTrack("literal title with dash", "MIDNIGHT - L'ombre", "MIDNIGHT - L'ombre", "Saturday"),
		namedTrack("french credit", "la rue de neige", "La Rue", "Neige"),
		pickIn("collaborators", "nord et cara - drive", "duet", searchTrack("duet", "Drive", "Nord", "Cara")),
		pickIn("mixed separators", "drive nord, cara luna & river", "group", searchTrack("group", "Drive", "Nord", "Cara Luna", "River")),
		pickIn("short typo with anchor", "drive kig river", "song", searchTrack("song", "Drive (feat. John)", "Kid River", "Night", "John")),
		rejectTrack("time remains part of identity", "6 am di luca vale", "7 AM", "Luca Vale"),
		namedTrack("closest available version", "hello live adele", "Hello - Acoustic", "Adele"),
		pickIn("edited release with a different year still beats plain", "winter bells edited remastered 2011 west coast", "edit", searchTrack("plain", "Winter Bells", "West Coast"), searchTrack("edit", "Winter Bells - Edited Version / Remastered 2010", "West Coast")),
		pickIn("right year wins over other edits", "winter bells edited remastered 2011 west coast", "right", searchTrack("other", "Winter Bells - Edited Version / Remastered 2010", "West Coast"), searchTrack("right", "Winter Bells - Edited Version / Remastered 2011", "West Coast")),
		pickIn("prefer live over tribute", "hello adele", "live", helloLive, searchTrack("tribute", "Hello (Karaoke)", "Tribute to Adele")),
	})
}

func TestSearchRecommendationEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, query, title, artist string
		want                       bool
	}{
		{"title only live fallback", "sunrise", "Sunrise - Live", "Luna", true},
		{"missing surname remains unexplained", "sunrise luna green", "Sunrise", "Luna", false},
		{"long title typo", "constellatons", "Constellations", "Luna", true},
		{"operator demands exact title", `track:"constellatons" artist:"luna"`, "Constellations", "Luna", false},
		{"operator edition constraint", `track:"hello live" artist:"luna"`, "Hello", "Luna", false},
		{"short unrelated title", "stars", "Star", "Luna", false},
		{"different number", "winter story 2", "Winter Story 3", "Luna", false},
		{"phonetic kana with exact credit", "paprika luna", "パプリカ", "Luna", true},
		{"same script with no agreement", "paprika luna", "Cold Rain", "Luna", false},
		{"wrong credited artist", "paprika luna", "パプリカ", "Lyra", false},
		{"unrequested tribute", "paprika luna", "Paprika (Karaoke)", "Luna", false},
		{"incomplete long title", "i would wait for yuo", "I Would Wait For You Again", "Luna", true},
		{"informal spelling", "aww yeah blue eyes", "Aww Yea", "Blue Eyes", true},
		{"title decoration", "my ghost is pretty", "My Ghost Is Pretty X_x", "Luna", true},
		{"named edition", "river in the sky luna", "River In The Sky - Season End Version", "Luna", true},
		{"plain then filtered", "luna blue sky", "Blue Sky Forever", "Luna", false},
		{"filtered then plain", "luna - blue sky", "Blue Sky Forever", "Luna", false},
		{"no extra part", "luna - blue sky", "Blue Sky II", "Luna", false},
		{"different artist", "luna - blue sky", "Blue Sky Forever", "Oasis", false},
		{"repeated initial", "sky - zzz", "Sky", "ZZZplanet", false},
		{"suffix typo", "luna flowers garden", "Flows Garden", "Luna", false},
		{"extra letters", "luna dreamer garden", "Dream Garden", "Luna", true},
		{"exact subtitle", "rain on me the final act luna", "Rain On Me (The Final Act) [Intro]", "Luna", true},
		{"long credit typo", "blue skies nova rockerfella", "Blue Skies", "Nova Rockafeller", true},
		{"wrong given name", "blue skies lucy rockerfella", "Blue Skies", "Nova Rockafeller", false},
		{"spoken form", "luna move that", "Move Dat Body", "Luna", false},
		{"omitted article", "luna walking down the old road", "Walking Down Old Road (Remix)", "Luna", true},
		{"repeated unrelated script", "luna winter train", "赤い花", "Luna", false},
		{"repeated unrelated artist", "blue sky luna", "Blue Sky", "月光", false},
		{"different surname", "sunrise jordan smith", "Sunrise", "Jordan", false},
		{"no unrelated instructions", "post your link and listen here", "Listen", "Someone", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := rankingItem("one", tc.title, tc.artist)
			var resp searchResponse
			resp.Best.Items = []trackItem{item}
			if tc.want {
				assert.Equal(t, []string{"one"}, recommendedIDs(t, tc.query, resp))
				return
			}
			assert.Empty(t, recommendedIDs(t, tc.query, resp))
		})
	}
}

func TestSearchPlayableResults(t *testing.T) {
	unplayable := false
	var resp searchResponse
	resp.Best.Items = []trackItem{{ID: "blocked", Name: "Sunrise", Playable: &unplayable}}
	resp.Tracks.Items = []trackItem{{ID: "other", Name: "Sunrise"}, {ID: "other", Name: "Sunrise"}}
	assert.Equal(t, []string{"other"}, recommendedIDs(t, "sunrise", resp))
}

func recommendedIDs(t *testing.T, query string, resp searchResponse) []string {
	t.Helper()
	p := newPlayerProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("best_match"))
		assert.NoError(t, codec.NewEncoder(w).Encode(resp))
	}))
	reply := providertest.Call[gossiprpc.SpotifySearchReply](t, p, "search", gossiprpc.Request{ChannelID: "2", Query: query, Limit: 5})
	assert.Empty(t, reply.Error)
	return searchIDs(reply)
}

func TestSearchShortPrefixCannotProveIdentity(t *testing.T) {
	p := newPlayerProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		item := rankingItem(r.URL.Query().Get("q"), "Blue Sky Forever", "Luna")
		var resp searchResponse
		resp.Best.Items = []trackItem{item}
		assert.NoError(t, codec.NewEncoder(w).Encode(resp))
	}))
	reply := providertest.Call[gossiprpc.SpotifySearchReply](t, p, "search", gossiprpc.Request{ChannelID: "2", Query: "luna - blue sky", Limit: 1})
	assert.Empty(t, reply.Error)
	assert.Empty(t, reply.Tracks)
}

func rankingItem(id, title, credit string) trackItem {
	item := trackItem{ID: id, Name: title}
	item.Artists = append(item.Artists, struct {
		Name string `json:"name"`
	}{credit})
	return item
}

func TestSearchIdentityBeforeEdition(t *testing.T) {
	studio := rankingItem("album", "Harvest Moon", "Cedar Lane")
	live := rankingItem("show", "Harvest Moon - Live", "Cedar Lane")
	other := rankingItem("other", "Harvest Moon", "Paper Wings")
	studio.ExternalIDs.ISRC, live.ExternalIDs.ISRC = "recording", "recording"
	cases := []struct {
		name, query, want string
		first, second     trackItem
	}{
		{"artist outweighs available edition", "harvest moon cedar lane", "show", other, live},
		{"requested recording survives shared identifier", "harvest moon live cedar lane", "show", studio, live},
		{"prefer standard", "harvest moon cedar lane", "album", live, studio},
		{"weak credit tie", "signal ade", "", rankingItem("a", "Signal", "Aden"), rankingItem("b", "Signal", "Adel")},
		{"exact credit wins", "signal adel", "b", rankingItem("a", "Signal", "Adele"), rankingItem("b", "Signal", "Adel")},
		{"one coherent split", "harvest moon cedar lane", "", other, rankingItem("wrong", "Sunset", "Cedar Lane")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, pair := range [][2]trackItem{{tc.first, tc.second}, {tc.second, tc.first}} {
				var resp searchResponse
				resp.Tracks.Items = []trackItem{pair[0], pair[0], pair[1]}
				resp.Best.Items = []trackItem{pair[0]}
				assert.Equal(t, tc.want, firstSearchID(recommendedIDs(t, tc.query, resp)))
			}
		})
	}
}

func TestSearchOneNamedCollaborator(t *testing.T) {
	var cases []matcherCase
	for _, artists := range [][]string{
		{"Cedar Lane", "Paper Wings", "Mira Vale"},
		{"Paper Wings", "Cedar Lane", "Mira Vale"},
		{"Mira Vale", "Paper Wings", "Cedar Lane"},
	} {
		wrong := searchTrack("wrong", "Harvest Moon", "Paper Wings", "Mira Vale")
		for _, tc := range []struct {
			query matcherQuery
			title string
		}{
			{"harvest moon cedar lane", "Harvest Moon"},
			{"cedar lane - harvest moon", "Harvest Moon - Live"},
			{"harvest moon by cedar lane", "Harvest Moon - Acoustic"},
			{"harvest moon acoustic cedar lane", "Harvest Moon"},
			{"harvest moon cedar lane", "Harvest Moon - Remix"},
			{"harvest moon live cedar lane", "Harvest Moon - Live"},
		} {
			right := searchTrack("right", tc.title, artists...)
			cases = append(cases, pickIn("credit position", tc.query, "right", wrong, right))
		}
	}
	runMatcherCases(t, cases)
}

func TestSearchCollaboratorEvidence(t *testing.T) {
	feature := searchTrack("feature", "Harvest Moon (feat. Cedar Lane)", "Paper Wings")
	credit := searchTrack("credit", "Harvest Moon (feat. Cedar Lane)", "Paper Wings", "Cedar Lane")
	runMatcherCases(t, []matcherCase{
		pickIn("structured credit wins", "harvest moon cedar lane", "credit", feature, credit),
		pickIn("feature alone", "harvest moon cedar lane", "feature", feature),
		pickIn("spelling in final credit", "harvest moon nova rockerfella", "right", searchTrack("right", "Harvest Moon", "Paper Wings", "Mira Vale", "Nova Rockafeller")),
		pickIn("same credits reordered", "harvest moon cedar lane", "studio", searchTrack("live", "Harvest Moon - Live", "Cedar Lane", "Mira Vale"), searchTrack("studio", "Harvest Moon", "Mira Vale", "Cedar Lane")),
		rejectTrack("guest absent", "harvest moon cedar lane", "Harvest Moon", "Paper Wings", "Mira Vale"),
		rejectTrack("guest tribute", "harvest moon cedar lane", "Harvest Moon (Karaoke)", "Paper Wings", "Cedar Lane"),
		rejectTrack("wrong song part", "harvest moon 2 cedar lane", "Harvest Moon 3", "Paper Wings", "Cedar Lane"),
	})
}

func TestSearchEvidenceAcrossWindows(t *testing.T) {
	remix := searchTrack("mix", "Far Away - Remix", "Rosa", "Nico", "Max")
	studio := searchTrack("studio", "Far Away", "Rosa", "Nico")
	partial := searchTrack("partial", "Stay", "Jon West")
	similar := searchTrack("similar", "Clouds", "Jon Martin")
	known := searchTrack("exact", "Winter", "West")
	runMatcherCases(t, []matcherCase{
		pickIn("extra guest on remix", "far away live nico", "studio", remix, studio),
		pickIn("extra guest in reverse order", "far away live nico", "studio", studio, remix),
		pickIn("asked for remix", "far away remix nico", "mix", studio, remix),
		pickIn("artist only on remix", "far away live max", "mix", studio, remix),
		rejectTrack("incomplete title with named artist", "all i ever wanted by mira", "All I Ever Wanted Was You", "Mira"),
		rejectTrack("different short word", "love me now mira", "Love Me Not", "Mira"),
		namedTrack("literal request word", "please by luna", "Please", "Luna"),
		namedTrack("literal request word with edition", "please remix by luna", "Please (Remix)", "Luna"),
		namedTrack("short transposition", "love me nwo mira", "Love Me Now", "Mira"),
		namedTrack("unavailable speed change", "silver light sped up by mira", "Silver Light", "Mira"),
		retryTrack("known artist beats partial filter", "stay west", filteredTrack("stay", "west"), partial).
			finds(partial).withFirstWindow(partial, known).withoutPick().withQueries(),
		retryTrack("known artist beats one edit filter", "clouds jon martyn", filteredTrack("clouds", "jon martyn"), similar).
			finds(similar).withFirstWindow(similar, searchTrack("named", "Storm", "Jon Martyn")).withoutPick().withQueries(),
		retryTrack("literal by in title", "stand by me ben king", filteredTrack("stand by me", "ben king"),
			searchTrack("other", "Storm", "Ben King")).finds(searchTrack("song", "Stand By Me", "Ben King")).withQueries(),
		retryTrack("particle in title", "what do you see river west", filteredTrack("what do you see", "river west"),
			searchTrack("other", "Storm", "River West")).finds(searchTrack("song", "What Do You See", "River West")),
	})
}
