// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog_test

import (
	"slices"
	"strings"
	"testing"

	"ItsBagelBot/pkg/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var modIDs = []string{
	catalog.ModChannelpoints, catalog.ModTimers, catalog.ModAutomations, catalog.ModLoyalty, catalog.ModCounters,
	catalog.ModGamble, catalog.ModDuel, catalog.ModTriggers, catalog.ModTime, catalog.ModEmoteplay,
	catalog.ModPersonality, catalog.ModAutomod, catalog.ModShoutout, catalog.ModAlerts, catalog.ModUrchin,
	catalog.ModMcsr, catalog.ModFortnite, catalog.ModCodm, catalog.ModClashroyale, catalog.ModValorant,
	catalog.ModQueue, catalog.ModRaffle, catalog.ModQuotes, catalog.ModGovee, catalog.ModGiveaway,
	catalog.ModSongqueue, catalog.ModStream, catalog.ModCmd,
}

func mustModule(t *testing.T, id string) catalog.ModuleDef {
	t.Helper()
	def, ok := catalog.Module(id)
	require.True(t, ok, id)
	return def
}

func triggersOf(def catalog.ModuleDef) []string {
	out := make([]string, len(def.Commands))
	for i, c := range def.Commands {
		out[i] = c.Trigger
	}
	return out
}

func TestModuleIDsAreUniqueAndMatchTheConstants(t *testing.T) {
	var ids []string
	for _, def := range catalog.Modules() {
		ids = append(ids, def.ID)
	}
	sortedIDs := slices.Sorted(slices.Values(ids))
	assert.Equal(t, slices.Compact(slices.Clone(sortedIDs)), sortedIDs)
	assert.Equal(t, slices.Sorted(slices.Values(modIDs)), sortedIDs)
}

func TestBetaLocked(t *testing.T) {
	tests := []struct {
		name    string
		def     catalog.ModuleDef
		premium bool
		want    bool
	}{
		{"beta module on a non-premium board", catalog.ModuleDef{Beta: true}, false, true},
		{"beta module on a premium board", catalog.ModuleDef{Beta: true}, true, false},
		{"module outside beta", catalog.ModuleDef{}, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.def.BetaLocked(tt.premium))
		})
	}
}

type policyRow struct {
	name string
	id   string
	got  func(catalog.ModuleDef) any
	want any
}

func field[T any](get func(catalog.ModuleDef) T) func(catalog.ModuleDef) any {
	return func(d catalog.ModuleDef) any { return get(d) }
}

var policyRows = []policyRow{
	{"stream management is a Channel tile on /commands", "stream", field(func(d catalog.ModuleDef) []string {
		return []string{d.Href, d.Category}
	}), []string{"/commands", "Channel"}},
	{"stream management has no master switch and is default on", "stream", field(func(d catalog.ModuleDef) [2]bool {
		return [2]bool{d.Toggleable(), d.DefaultEnabled}
	}), [2]bool{false, true}},
	{"stream management delegates to commands", "stream", field(catalog.ModuleDef.Delegates), []string{"commands"}},
	{"stream management ships the Nightbot command set", "stream", field(triggersOf), []string{"!title", "!game", "!tags", "!commercial", "!marker"}},
	{"title ships at lead_mod with its alias", "stream", field(func(d catalog.ModuleDef) []any {
		return []any{d.Commands[0].Perm, d.Commands[0].Aliases}
	}), []any{catalog.PermLeadMod, []string{"!settitle"}}},
	{"the command editor is a default-on Moderation module", "cmd", field(func(d catalog.ModuleDef) []any {
		return []any{d.Href, d.Toggleable(), d.DefaultEnabled, d.Category, d.Delegates(), len(d.Settings)}
	}), []any{"", true, true, "Moderation", []string{"modules", "commands"}, 0}},
	{"counters fold into Modules delegation without an enable switch", "counters", field(func(d catalog.ModuleDef) []any {
		return []any{d.Href, d.Toggleable(), d.Delegates()}
	}), []any{"/counters", false, []string{"modules"}}},
	{"emoteplay is a toggle-only opt-in module", "emoteplay", field(func(d catalog.ModuleDef) []any {
		return []any{d.Href, d.Hidden, d.Toggleable(), d.DefaultEnabled, len(d.Replies)}
	}), []any{"", false, true, false, 0}},
	{"personality is a default-on Chat toggle with nothing to configure", "personality", field(func(d catalog.ModuleDef) []any {
		return []any{d.Category, d.DefaultEnabled, d.Toggleable(), d.Href, d.Hidden, len(d.Replies), len(d.Settings)}
	}), []any{"Chat", true, true, "", false, 0, 0}},
	{"personality owns !bagels and !bagelboard with aliases", "personality", field(func(d catalog.ModuleDef) [][]string {
		return [][]string{append([]string{d.Commands[0].Trigger}, d.Commands[0].Aliases...), append([]string{d.Commands[1].Trigger}, d.Commands[1].Aliases...)}
	}), [][]string{{"!bagels", "!fed", "!bagelcount"}, {"!bagelboard", "!feedboard", "!bagellb"}}},
	{"CODM is a Stats profile module", "codm", field(func(d catalog.ModuleDef) []any {
		return []any{d.Label, d.Category, d.DefaultEnabled}
	}), []any{"CODM Profile", "Stats", false}},
	{"CODM profile reply is namespaced", "codm", field(func(d catalog.ModuleDef) []any {
		r := d.Replies[0]
		return []any{r.Key, r.Label, r.Command, r.Event, r.EnableKey, r.MessageKey, r.PreviewArgs, r.DefaultMessage}
	}), []any{"profile", "!codm", "codm", "!codm [UID/exact nickname]", "profileEnabled", "profileMessage", "iFerg",
		"{codm:player} · level {codm:level} · MP {codm:rank} · {codm:rating} rating · {codm:country}"}},
	{"CODM tokens", "codm", field(func(d catalog.ModuleDef) []catalog.ReplyToken {
		out := slices.Clone(d.Replies[0].Tokens)
		for i := range out {
			out[i].HintKey = ""
		}
		return out
	}), []catalog.ReplyToken{
		{Name: "codm:player", Sample: "iFerg"}, {Name: "codm:level", Sample: "414"}, {Name: "codm:rank", Sample: "Master I"},
		{Name: "codm:rankclass", Sample: "21"}, {Name: "codm:rating", Sample: "4590"}, {Name: "codm:country", Sample: "US"},
		{Name: "codm:shortid", Sample: "IFERG"},
	}},
	{"CODM settings are the account and linkedOnly fields", "codm", field(func(d catalog.ModuleDef) []string {
		return []string{d.Settings[0].Key, d.Settings[0].Help, d.Settings[1].Key}
	}), []string{"account", "Default profile for the command. If blank, enter a CODM UID or exact nickname after !codm.", "linkedOnly"}},
	{"govee shares Gear with Song Requests", "govee", field(func(d catalog.ModuleDef) string { return d.Category }), "Gear"},
	{"songqueue is a bespoke href Gear module", "songqueue", field(func(d catalog.ModuleDef) []string {
		return []string{d.Category, d.Href}
	}), []string{"Gear", "/songqueue"}},
	{"songqueue lists its commands", "songqueue", field(triggersOf), []string{"!sr", "!remove", "!skip", "!clear", "!srlist", "!current"}},
	{"songqueue opens for modules and channel-points delegates", "songqueue", field(catalog.ModuleDef.Delegates), []string{"modules", "channelpoints"}},
	{"AutoMod stays a visible Moderation row", "automod", field(func(d catalog.ModuleDef) []any {
		return []any{d.Hidden, d.Category}
	}), []any{false, "Moderation"}},
	{"loyalty owns the /loyalty page", "loyalty", field(func(d catalog.ModuleDef) string { return d.Href }), "/loyalty"},
}

func TestModulePolicy(t *testing.T) {
	for _, row := range policyRows {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, row.want, row.got(mustModule(t, row.id)))
		})
	}
}

func TestPointGamesLinkToLoyalty(t *testing.T) {
	for _, id := range []string{catalog.ModGamble, catalog.ModDuel, catalog.ModRaffle} {
		def := mustModule(t, id)
		assert.Equal(t, []string{"loyalty", "/loyalty#games"}, []string{def.Parent, def.Href}, id)
		assert.False(t, slices.ContainsFunc(def.Settings, func(f catalog.Field) bool { return f.Key == "pointsName" }), id)
	}
}

func TestUrchinTagRepliesExposeRenamedCommands(t *testing.T) {
	def := mustModule(t, catalog.ModUrchin)
	i := slices.IndexFunc(def.Replies, func(r catalog.Reply) bool { return r.Key == "tags" })
	require.GreaterOrEqual(t, i, 0)
	reply := def.Replies[i]
	assert.Equal(t, []string{"bwtag", "tagsEnabled", "tagsMessage"}, []string{reply.Command, reply.EnableKey, reply.MessageKey})
	for _, want := range []string{reply.Label + "|!bwtag", reply.Label + "|!bwtags", reply.Event + "|!bw tag", reply.Event + "|!bedwars tag"} {
		text, part, _ := strings.Cut(want, "|")
		assert.Contains(t, text, part)
	}
}

func TestIndexableModules(t *testing.T) {
	listed := 0
	for _, def := range catalog.Modules() {
		want := !def.Hidden && def.Parent == "" && !def.Section
		assert.Equal(t, want, def.Indexable(), def.ID)
		if want {
			listed++
		}
	}
	assert.Positive(t, listed)
}

func TestChildrenAndBetaModuleAt(t *testing.T) {
	var children []string
	for _, def := range catalog.Children(catalog.ModLoyalty) {
		children = append(children, def.ID)
	}
	assert.ElementsMatch(t, []string{"gamble", "duel", "raffle"}, children)
	def, ok := catalog.BetaModuleAt("/automations/anything")
	if ok {
		assert.True(t, def.Beta)
	}
	_, ok = catalog.BetaModuleAt("/no-such-page")
	assert.False(t, ok)
}

func TestTemplateNamespacesPrefixEveryReplyToken(t *testing.T) {
	for _, def := range catalog.Modules() {
		for _, reply := range def.Replies {
			for _, token := range reply.Tokens {
				assert.True(t, strings.HasPrefix(token.Name, def.ID+":"), def.ID+"/"+reply.Key+"/"+token.Name)
			}
		}
	}
}

func TestNamespaceReplyTemplate(t *testing.T) {
	tokens := []catalog.ReplyToken{{Name: "valorant:tier", Sample: "Gold 2"}}
	tests := []struct{ name, in, want string }{
		{"legacy fields migrate and dynamic tokens stay",
			"Rank {TIER|unranked}; {if:tier=Gold 2:great:climb}; {random:1-6}; {unknown}; {valorant:tier}",
			"Rank {valorant:tier|unranked}; {if:valorant:tier=Gold 2:great:climb}; {random:1-6}; {unknown}; {valorant:tier}"},
		{"unsupported payload is kept", "{tier:unsupported}", "{tier:unsupported}"},
		{"one branch condition gains an empty else", "{if:tier:ranked}", "{if:valorant:tier:ranked:}"},
		{"one branch condition keeps its fallback", "{if:tier:ranked|unranked}", "{if:valorant:tier:ranked:|unranked}"},
		{"ambiguous inner brace is kept", "{if:tier:ranked {player}:unranked}", "{if:tier:ranked {player}:unranked}"},
		{"migrated templates are stable", "{valorant:tier|unranked}", "{valorant:tier|unranked}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := catalog.NamespaceReplyTemplate("valorant", tokens, tt.in)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, got, catalog.NamespaceReplyTemplate("valorant", tokens, got))
		})
	}
}

func TestModuleLinkAndCategoryOrder(t *testing.T) {
	assert.Equal(t, "/loyalty", mustModule(t, catalog.ModLoyalty).Link())
	assert.Equal(t, "/modules/personality", mustModule(t, catalog.ModPersonality).Link())
	assert.Equal(t, []string{"Moderation", "Chat", "Channel", "Points", "Play", "Gear", "Stats"}, catalog.CategoryOrder())
}
