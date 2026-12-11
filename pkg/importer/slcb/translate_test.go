// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"slices"
	"strings"
	"testing"

	"ItsBagelBot/pkg/importer"
)

type translateCase struct {
	name    string
	input   string
	cmd     string
	want    string
	ext     bool
	warnSub []string
	noWarn  bool
}

func checkTranslation(t *testing.T, c translateCase) {
	t.Helper()
	res, got := translatedText(t, c)
	external := hasDiagCode(res.Diagnostics, codeScriptDependent)
	if got != c.want || external != c.ext {
		t.Errorf("text = %q external = %v", got, external)
	}
	if c.noWarn && len(res.Diagnostics) != 0 {
		t.Errorf("diags = %v", res.Diagnostics)
	}
	for _, sub := range c.warnSub {
		if !hasMessageContaining(res.Diagnostics, sub) {
			t.Errorf("no diagnostic containing %q in %v", sub, res.Diagnostics)
		}
	}
}

func translatedText(t *testing.T, c translateCase) (importer.ParseResult, string) {
	t.Helper()
	if c.cmd == "" {
		res := mustParse(t, buildFixtureDB(t, spec{timers: []string{c.input}}))
		return res, res.Manifest.Timers[0].Message
	}
	res := mustParse(t, buildFixtureDB(t, spec{commands: []cmdRow{{name: c.cmd, response: c.input}}}))
	return res, strings.Join(res.Manifest.Commands[0].Responses, "\n")
}

func TestTranslateVariables(t *testing.T) {
	cases := []translateCase{
		{name: "plain", input: "hello world", cmd: "x", want: "hello world", noWarn: true},
		{name: "username", input: "$username hi", cmd: "x", want: "{user} hi", noWarn: true},
		{name: "userid maps to user.id", input: "gg $userid", cmd: "x", want: "gg {user.id}", noWarn: true},
		{name: "target variants", input: "$targetname/$tousername/$touser/$target", cmd: "x", want: "{touser}/{touser}/{touser}/{touser}", noWarn: true},
		{name: "channel", input: "follow $mychannel", cmd: "x", want: "follow {channel}", noWarn: true},
		{name: "msg", input: "you said $msg", cmd: "x", want: "you said {args}", noWarn: true},
		{name: "dummyormsg", input: "poke $dummyormsg", cmd: "x", want: "poke {args}", noWarn: true},
		{name: "randnum two args", input: "$randnum(1,7)", cmd: "x", want: "{random:1-7}", noWarn: true},
		{name: "randnum reversed", input: "$randnum(9,2)", cmd: "x", want: "{random:2-9}", noWarn: true},
		{name: "randnum single", input: "$randnum(60)", cmd: "x", want: "{random:1-60}", noWarn: true},
		{name: "randnum garbage stays", input: "roll $randnum(abc)", cmd: "x", want: "roll $randnum(abc)", warnSub: []string{"$randnum"}},
		{name: "count in a command", input: "$count times", cmd: "Death", want: "{count} times", warnSub: []string{"{count}"}},
		{name: "count ignores the command name entirely", input: "!c $count", cmd: "!Cookie", want: "!c {count}", warnSub: []string{"{count}"}},
		{name: "count in timer stays", input: "timer $count", cmd: "", want: "timer $count", warnSub: []string{"$count"}},
		{name: "checkcount normalizes", input: "$checkcount(!Hug Me) hugs", cmd: "x", want: "{counter:hug me} hugs", noWarn: true},
		{name: "readapi with no sink stays literal and warns", input: "temp: $readapi(http://x/y?a=b)", cmd: "", want: "temp: $readapi(http://x/y?a=b)", warnSub: []string{"$readapi"}},
		{name: "nested parens, no sink stays literal and warns", input: "$readapi(https://x/a(b)) end", cmd: "", want: "$readapi(https://x/a(b)) end", warnSub: []string{"$readapi"}},
		{name: "savetofile external", input: `$savetofile("f.txt","v","ok","no")`, cmd: "x", want: `$savetofile("f.txt","v","ok","no")`, ext: true},
		{name: "countdown date-only maps", input: "$countdown(2026-12-25)", cmd: "x", want: "{countdown:2026-12-25}", noWarn: true},
		{name: "countup free-form date normalizes to RFC3339", input: "$countup(Jan 1 2026 00:00:00 UTC)", cmd: "x", want: "{countup:2026-01-01T00:00:00.000Z}", noWarn: true},
		{name: "countdown unparsable date warns", input: "$countdown(whenever)", cmd: "x", want: "$countdown(whenever)", warnSub: []string{"date this bot could not read"}},
		{name: "points maps", input: "$points points!", cmd: "x", want: "{points} points!", noWarn: true},
		{name: "currencyname maps", input: "earn $currencyname now", cmd: "x", want: "earn {points.name} now", noWarn: true},
		{name: "randusername maps", input: "hi $randusername", cmd: "x", want: "hi {random.viewer}", noWarn: true},
		{name: "unknown token warned", input: "$givepoints points!", cmd: "x", want: "$givepoints points!", warnSub: []string{"$givepoints"}},
		{name: "currency dollar untouched", input: "costs $5 and 50$", cmd: "x", want: "costs $5 and 50$", noWarn: true},
		{name: "desc first line stripped", input: "$desc(My description)\nreal line", cmd: "x", want: "real line", noWarn: true},
		{name: "desc mid-text kept literal", input: "start $desc(x) end", cmd: "x", want: "start $desc(x) end", noWarn: true},
		{name: "arg1 becomes positional word 1", input: "slaps $arg1", cmd: "x", want: "slaps {1}", noWarn: true},
		{name: "num1 becomes positional word 1, warns about the lost numeric check", input: "bet $num1", cmd: "x", want: "bet {1}", warnSub: []string{"only filled this in when the word was a number"}},
		{name: "arg10 is positional word 10, not arg1", input: "$arg10 wins", cmd: "x", want: "{10} wins", noWarn: true},
		{name: "two slots map independently", input: "$arg1 vs $arg2", cmd: "x", want: "{1} vs {2}", noWarn: true},
		{name: "argl bare means the whole rest, lower-cased", input: "say $argl", cmd: "x", want: "say {args}", noWarn: true},
		{name: "arglN maps to the rest-from-N slice, warned for lost lower-casing", input: "say $argl2", cmd: "x", want: "say {2:}", warnSub: []string{"lower-cased"}},
		{name: "arg slot past the positional cap stays literal", input: "$arg31", cmd: "x", want: "$arg31", warnSub: []string{"30-word limit"}},
		{name: "mixed known unknown", input: "$username gave $givepoints(...) stuff", cmd: "x", want: "{user} gave $givepoints(...) stuff", warnSub: []string{"$givepoints"}},
		{name: "unterminated parens tolerated", input: "$randnum(1,7 oops", cmd: "x", want: "$randnum(1,7 oops", warnSub: []string{"$randnum"}},
		{name: "dummy alone unmapped", input: "$dummy", cmd: "x", want: "$dummy", warnSub: []string{"$dummy"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { checkTranslation(t, c) })
	}
}

func TestMapPermissionSLCB(t *testing.T) {
	cases := []struct {
		raw  string
		perm string
		code string
	}{
		{"", "", ""},
		{"Everyone", "everyone", ""},
		{"+a", "everyone", ""},
		{"Subscriber", "sub", ""},
		{"+s", "sub", ""},
		{"VIP", "vip", ""},
		{"Moderator", "mod", ""},
		{"+m", "mod", ""},
		{"Streamer", "broadcaster", ""},
		{"Broadcaster", "broadcaster", ""},
		{"Caster", "broadcaster", ""},
		{"Editor", "lead_mod", "command_permission_adjusted"},
		{"+e", "lead_mod", "command_permission_adjusted"},
		{"Regular", "everyone", "command_permission_unmapped"},
		{"+r", "everyone", "command_permission_unmapped"},
		{"+gw", "sub", "command_permission_adjusted"},
		{"Invisible", "everyone", "command_permission_unmapped"},
		{"+p100", "everyone", "command_permission_unmapped"},
		{"wizard", "everyone", "command_permission_unmapped"},
	}
	for _, c := range cases {
		t.Run(c.raw+"->"+c.perm+c.code, func(t *testing.T) {
			raw := c.raw
			if raw == "" {
				raw = "-"
			}
			res := mustParse(t, buildFixtureDB(t, spec{commands: []cmdRow{{name: "!probe", response: "hi", perm: raw}}}))
			if perm := res.Manifest.Commands[0].Permission; string(perm) != c.perm {
				t.Errorf("perm = %q", perm)
			}
			wantCodes := []string{}
			if c.code != "" {
				wantCodes = []string{c.code}
			}
			if got := diagCodes(res.Diagnostics); !slices.Equal(got, wantCodes) {
				t.Errorf("codes = %v", got)
			}
		})
	}
}

func TestQuoteDateLayouts(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"2015-01-02T15:04:05Z", "2015-01-02T15:04:05Z"},
		{"2015-01-02 15:04:05", "2015-01-02T15:04:05Z"},
		{"01/02/2015 3:04 PM", "2015-01-02T15:04:00Z"},
		{"01/02/2015", "2015-01-02T00:00:00Z"},
		{"31/12/2015", ""},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			parsed := mustParse(t, buildFixtureDB(t, spec{quotes: []quoteSpec{{"a quote", c.input}}}))
			if got := parsed.Manifest.Quotes[0].CreatedAt; got != c.want {
				t.Errorf("created_at = %q", got)
			}
		})
	}
}
