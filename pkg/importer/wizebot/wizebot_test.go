// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package wizebot

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type row struct {
	aliases string
	text    string
	cost    string
	perm    string
	typ     string
	sound   int
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func (r row) columns() []any {
	return []any{
		r.aliases, "2138083", orDefault(r.text, "hello"), orDefault(r.cost, "-"),
		r.perm, orDefault(r.typ, "SAY"), r.sound, "d41d8cd98f00b204e9800998ecf8427e",
	}
}

func listBytes(t *testing.T, rows ...row) []byte {
	t.Helper()
	data := make([]any, len(rows))
	for i, r := range rows {
		data[i] = r.columns()
	}
	return mustMarshal(t, map[string]any{"data": data})
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	data, err := codec.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func mustParse(t *testing.T, data []byte) importer.ParseResult {
	t.Helper()
	res, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func chip(label string) string {
	return fmt.Sprintf(`<span class="label label-warning">%s</span>`, label)
}

func codesOf(diags []importer.Diagnostic) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Code)
	}
	return out
}

func namesOf(cmds []importer.ManifestCommand) []string {
	out := make([]string, 0, len(cmds))
	for _, c := range cmds {
		out = append(out, c.Name)
	}
	return out
}

func expectEqual(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func responseOf(t *testing.T, text string) importer.ManifestCommand {
	t.Helper()
	return mustParse(t, listBytes(t, row{aliases: "!probe", text: text})).Manifest.Commands[0]
}

func TestDecodeEntities(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"named Latin-1 references decode", "caf&eacute; &agrave; c&ocirc;t&eacute;", "café à côté"},
		{"typographic references decode", "Twitch &amp; Youtube &laquo; ici &raquo;&hellip;", "Twitch & Youtube « ici »…"},
		{"markup references decode", "&lt;3 &gt;_&lt; &quot;quoted&quot;", "<3 >_< \"quoted\""},
		{"numeric references decode in decimal and hex", "l&#39;autre &#x27;un&#x27;", "l'autre 'un'"},
		{"a numeric reference decodes beyond the BMP", "&#128512;", "\U0001f600"},
		{"unknown named references survive verbatim rather than vanishing", "&angmsdaw; &notreal;", "&angmsdaw; &notreal;"},
		{"a bare ampersand in running text is left alone", "rock & roll, 5 & 6", "rock & roll, 5 & 6"},
		{"out-of-range and surrogate code points stay literal", "&#x110000; &#xd800; &#0;", "&#x110000; &#xd800; &#0;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectEqual(t, responseOf(t, tc.input).Responses, []string{tc.want})
		})
	}
}

func TestTranslateTags(t *testing.T) {
	for _, tc := range []struct {
		name      string
		input     string
		want      string
		wantTags  []string
		wantCount bool
	}{
		{
			name: "the mapped tags become substitution tokens",
			input: "Hi $(nick) / $(display_name) in $(channel_name): $(message_clear), up $(uptime) playing " +
				"$(current_game): $(current_status) x$(cmd_count), $arg(1) $args(2-)",
			want:      "Hi {user} / {user} in {channel}: {args}, up {uptime} playing {game}: {title} x{count}, {1} {2:}",
			wantCount: true,
		},
		{
			name:  "bold markup is unwrapped without a warning",
			input: "[b]loud[/b] and clear",
			want:  "loud and clear",
		},
		{
			name:     "unmapped tags stay literal and are reported once each",
			input:    "$currency(1) $currency(1) $arg(x) $args(x-)",
			want:     "$currency(1) $currency(1) $arg(x) $args(x-)",
			wantTags: []string{"$currency(1)", "$arg(x)", "$args(x-)"},
		},
		{
			name:     "dotted capital I keeps the tag literal",
			input:    "$(nİck)",
			want:     "$(nİck)",
			wantTags: []string{"$(nİck)"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, listBytes(t, row{aliases: "!probe", text: tc.input}))
			expectEqual(t, res.Manifest.Commands[0].Responses, []string{tc.want})
			var tags []string
			remapped := false
			for _, d := range res.Diagnostics {
				remapped = remapped || d.Code == codeCountRemapped
				if d.Code == importer.CodeVariableUnmapped {
					tags = append(tags, strings.TrimSuffix(strings.Fields(d.Message)[2], ","))
				}
			}
			expectEqual(t, tags, tc.wantTags)
			expectEqual(t, remapped, tc.wantCount)
		})
	}
}

func TestUnknownRowTypeIsNotACommand(t *testing.T) {
	res := mustParse(t, []byte(`{"data":[["!hello","1","hi","-","","MAGIC",0,"x"],["!ok","1","hi","-","","SAY",0,"x"]]}`))
	expectEqual(t, namesOf(res.Manifest.Commands), []string{"ok"})
}

func TestEnvelopeShapes(t *testing.T) {
	t.Run("a bare array of rows is read like the keyed list", func(t *testing.T) {
		rows := mustMarshal(t, []any{row{aliases: "!hi"}.columns()})
		expectEqual(t, len(mustParse(t, rows).Manifest.Commands), 1)
	})

	for _, tc := range []struct{ name, data string }{
		{"truncated JSON", "{"},
		{"an object without a data array", `{"hello":"world"}`},
		{"an empty data array", `{"data":[]}`},
	} {
		t.Run("a list that is not one at all throws: "+tc.name, func(t *testing.T) {
			if _, err := Parse([]byte(tc.data)); err == nil {
				t.Error("want an error")
			}
		})
	}

	t.Run("rows too short to carry columns are counted, not swallowed", func(t *testing.T) {
		data := `{"data":[["!hi","1","hello","-","","SAY",0,"x"],["!broken"],"nope"]}`
		res := mustParse(t, []byte(data))
		expectEqual(t, len(res.Manifest.Commands), 1)
		expectEqual(t, codesOf(res.Diagnostics), []string{codeRowUnparseable})
		if !strings.Contains(res.Diagnostics[0].Message, "2 Wizebot row(s)") {
			t.Errorf("message = %q", res.Diagnostics[0].Message)
		}
	})
}

func TestCommandNameAliasesAndText(t *testing.T) {
	res := mustParse(t, listBytes(t, row{aliases: "!Plava  !Plavastation", text: "Guides &amp; cha&icirc;ne: ici"}))
	want := importer.ManifestCommand{
		Name:            "plava",
		Responses:       []string{"Guides & chaîne: ici"},
		SourceResponses: []string{"Guides & chaîne: ici"},
		Permission:      catalog.PermEveryone,
		Aliases:         []string{"plavastation"},
	}
	expectEqual(t, res.Manifest.Commands, []importer.ManifestCommand{want})
	expectEqual(t, len(res.Diagnostics), 0)
}

func TestRowsAreSortedByNormalizedName(t *testing.T) {
	res := mustParse(t, listBytes(t, row{aliases: "!zulu"}, row{aliases: "!Alpha"}, row{aliases: "!mike"}))
	expectEqual(t, namesOf(res.Manifest.Commands), []string{"alpha", "mike", "zulu"})
}

func TestNonChatRowTypesAreSkippedByName(t *testing.T) {
	res := mustParse(t, listBytes(t,
		row{aliases: "!keep"},
		row{aliases: "!anim", typ: "SCREEN"},
		row{aliases: "!honk", typ: "ONLY_SOUND"},
		row{aliases: "!me", typ: "ACTION"},
		row{aliases: "!link", typ: "URL"},
		row{aliases: "!weird", typ: "SOMETHING_NEW"},
	))
	expectEqual(t, namesOf(res.Manifest.Commands), []string{"keep"})
	expectEqual(t, codesOf(res.Diagnostics), slices.Repeat([]string{codeTypeUnsupported}, 5))
	for _, d := range res.Diagnostics {
		expectEqual(t, d.ItemIndex, -1)
	}
	if !strings.Contains(res.Diagnostics[0].Message, `"!anim"`) {
		t.Errorf("message = %q", res.Diagnostics[0].Message)
	}
}

func TestCommandListEdgeCases(t *testing.T) {
	for _, tc := range []struct {
		name      string
		rows      []row
		wantNames []string
		wantCodes []string
	}{
		{
			name:      "a case-only duplicate keeps the first row and reports the rest",
			rows:      []row{{aliases: "!Ouf", text: "first"}, {aliases: "!ouf", text: "second"}},
			wantNames: []string{"ouf"},
			wantCodes: []string{codeDuplicateSkipped},
		},
		{
			name:      "a row with no published text is skipped instead of imported mute",
			rows:      []row{{aliases: "!silent", text: "   "}, {aliases: "!loud", text: "hi"}},
			wantNames: []string{"loud"},
			wantCodes: []string{codeResponseEmpty},
		},
		{
			name:      "a row whose name normalizes to nothing is skipped as an error",
			rows:      []row{{aliases: "   "}, {aliases: "!ok"}},
			wantNames: []string{"ok"},
			wantCodes: []string{importer.CodeNameInvalid},
		},
		{
			name:      "an alias that normalizes to nothing is dropped with a warning",
			rows:      []row{{aliases: "!good  !  !good"}},
			wantNames: []string{"good"},
			wantCodes: []string{importer.CodeAliasInvalid},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, listBytes(t, tc.rows...))
			expectEqual(t, namesOf(res.Manifest.Commands), tc.wantNames)
			expectEqual(t, codesOf(res.Diagnostics), tc.wantCodes)
		})
	}
}

func TestNameInvalidIsAnItemlessError(t *testing.T) {
	res := mustParse(t, listBytes(t, row{aliases: "   "}, row{aliases: "!ok"}))
	want := importer.Diagnostic{Severity: importer.SeverityError, ItemIndex: -1, Code: importer.CodeNameInvalid}
	got := res.Diagnostics[0]
	got.Message = ""
	expectEqual(t, got, want)
}

func TestAliasDroppedLeavesNoAliases(t *testing.T) {
	res := mustParse(t, listBytes(t, row{aliases: "!good  !  !good"}))
	expectEqual(t, res.Manifest.Commands[0].Aliases, []string(nil))
}

func TestResponseTextShapes(t *testing.T) {
	for _, tc := range []struct {
		name      string
		row       row
		want      []string
		wantCodes []string
	}{
		{"CRLF text becomes several response lines", row{aliases: "!multi", text: "one\r\ntwo\r\n\r\nthree"}, []string{"one", "two", "three"}, []string{}},
		{"a multi-line SAY_RANDOM is flattened with a warning", row{aliases: "!roll", text: "one\r\ntwo", typ: "SAY_RANDOM"}, []string{"one", "two"}, []string{codeRandomFlattened}},
		{"a single-line SAY_RANDOM says nothing", row{aliases: "!roll", typ: "SAY_RANDOM"}, []string{"hello"}, []string{}},
		{
			"uptime/current_game/current_status/cmd_count map onto their tokens",
			row{aliases: "!live", text: "up $(uptime) playing $(current_game): $(current_status) x$(cmd_count)"},
			[]string{"up {uptime} playing {game}: {title} x{count}"},
			[]string{codeCountRemapped},
		},
		{"$arg(n) and $args(n-) map onto positional words", row{aliases: "!pick", text: "you picked $arg(1), rest: $args(2-)"}, []string{"you picked {1}, rest: {2:}"}, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, listBytes(t, tc.row))
			expectEqual(t, res.Manifest.Commands[0].Responses, tc.want)
			expectEqual(t, codesOf(res.Diagnostics), tc.wantCodes)
		})
	}
}

func TestFlattenedRandomIsAlsoAWarning(t *testing.T) {
	res := mustParse(t, listBytes(t, row{aliases: "!roll", text: "one\r\ntwo", typ: "SAY_RANDOM"}))
	expectEqual(t, len(res.Manifest.Commands[0].Warnings), 1)
}

func TestUnmappedTagWarnsOnItsItem(t *testing.T) {
	res := mustParse(t, listBytes(t, row{aliases: "!a", text: "hi"}, row{aliases: "!b", text: "cost $currency(gold)"}))
	expectEqual(t, codesOf(res.Diagnostics), []string{importer.CodeVariableUnmapped})
	expectEqual(t, res.Diagnostics[0].ItemIndex, 1)
	expectEqual(t, len(res.Manifest.Commands[1].Warnings), 1)
}

func TestPermissions(t *testing.T) {
	for _, tc := range []struct {
		name string
		perm string
		want catalog.Perm
	}{
		{"the subscriber chip maps onto sub", chip("Subscribers"), catalog.PermSub},
		{"the VIP chip maps onto vip", chip("VIPs"), catalog.PermVIP},
		{"the moderator chip maps onto mod", chip("Moderators"), catalog.PermMod},
		{"no chip is everyone", "", catalog.PermEveryone},
		{"several chips are any-of, so the widest audience wins", chip("Subscribers") + " " + chip("VIPs") + " " + chip("Moderators"), catalog.PermSub},
		{"the follower tier drops its qualifier and reads as everyone", chip("Followers (0 J.)"), catalog.PermEveryone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, listBytes(t, row{aliases: "!a", perm: tc.perm}))
			expectEqual(t, res.Manifest.Commands[0].Permission, tc.want)
			expectEqual(t, len(res.Diagnostics), 0)
		})
	}
}

func TestNamedUserAllowlistIsWidenedAndReported(t *testing.T) {
	res := mustParse(t, listBytes(t, row{aliases: "!a", perm: chip("User(s)")}))
	expectEqual(t, res.Manifest.Commands[0].Permission, catalog.PermEveryone)
	expectEqual(t, codesOf(res.Diagnostics), []string{importer.CodePermissionUnmapped})
	if !strings.Contains(res.Diagnostics[0].Message, `"User(s)"`) {
		t.Errorf("message = %q", res.Diagnostics[0].Message)
	}
}

func TestCostAndSound(t *testing.T) {
	for _, tc := range []struct {
		name      string
		rows      []row
		wantCodes []string
		wantText  []string
	}{
		{
			"a currency or bits price is dropped with a warning",
			[]row{{aliases: "!a", cost: "C100"}, {aliases: "!b", cost: "B50"}},
			[]string{codeCostDropped, codeCostDropped},
			[]string{"100 channel currency", "50 bits"},
		},
		{"a free command says nothing about cost", []row{{aliases: "!a", cost: "-"}}, []string{}, nil},
		{"a sound that also fires is reported on the kept command", []row{{aliases: "!a", sound: 1}}, []string{codeSoundDropped}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, listBytes(t, tc.rows...))
			expectEqual(t, codesOf(res.Diagnostics), tc.wantCodes)
			for i, want := range tc.wantText {
				if !strings.Contains(res.Diagnostics[i].Message, want) {
					t.Errorf("message %q misses %q", res.Diagnostics[i].Message, want)
				}
			}
		})
	}
}

func TestSoundWarningIsKeptOnTheCommand(t *testing.T) {
	res := mustParse(t, listBytes(t, row{aliases: "!a", sound: 1}))
	expectEqual(t, len(res.Manifest.Commands[0].Warnings), 1)
}

func TestGolden(t *testing.T) {
	var golden struct {
		Manifest    any `json:"manifest"`
		Diagnostics []struct {
			Severity  string `json:"severity"`
			ItemIndex int    `json:"item_index"`
			Code      string `json:"code"`
		} `json:"diagnostics"`
	}
	if err := codec.Unmarshal(readTestdata(t, "wizebot-golden.json"), &golden); err != nil {
		t.Fatal(err)
	}
	res := mustParse(t, readTestdata(t, "wizebot-fixture.json"))

	var gotManifest any
	if err := codec.Unmarshal(mustMarshal(t, res.Manifest), &gotManifest); err != nil {
		t.Fatal(err)
	}
	expectEqual(t, gotManifest, golden.Manifest)

	var gotDiags []string
	for _, d := range res.Diagnostics {
		gotDiags = append(gotDiags, fmt.Sprintf("%s/%d/%s", d.Severity, d.ItemIndex, d.Code))
	}
	var wantDiags []string
	for _, d := range golden.Diagnostics {
		wantDiags = append(wantDiags, fmt.Sprintf("%s/%d/%s", d.Severity, d.ItemIndex, d.Code))
	}
	expectEqual(t, gotDiags, wantDiags)
}
