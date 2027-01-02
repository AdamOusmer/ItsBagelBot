// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"slices"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
)

type fsStepCase struct {
	name, typ    string
	params, want string
	code         SetupCode
}

var fsTargetSteps = []fsStepCase{
	{"a picked viewer", "mod", `{"who":"user","user_id":"4815162342","on":true}`,
		`{"who":"login","login":"_setup_required","on":true}`, SetupCodeLoginTarget},
	{"a picked viewer with a name", "vip", `{"who":"user","user_id":"4815162342","login":"realfriend","on":true}`,
		`{"who":"login","login":"_setup_required","on":true}`, SetupCodeLoginTarget},
	{"a typed name with an id", "unban", `{"who":"login","login":"realfriend","user_id":"4815162342"}`,
		`{"who":"login","login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a typed name", "raid", `{"login":"realfriend"}`, `{"login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a name as a fallback", "timeout", `{"login":"{touser|realfriend}","seconds":60}`,
		`{"login":"_setup_required","seconds":60}`, SetupCodeLoginTarget},
	{"a name as an option", "shoutout", `{"login":"{choice:realfriend}"}`, `{"login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a name beside a nested token", "shoutout", `{"login":"{choice:{user},realfriend}"}`,
		`{"login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a name in a branch", "warn", `{"login":"{if:args:realfriend}","reason":"spam"}`,
		`{"login":"_setup_required","reason":"spam"}`, SetupCodeLoginTarget},
	{"a repeated name", "whisper", `{"login":"{repeat:1:realfriend}","text":"hi"}`,
		`{"login":"_setup_required","text":"hi"}`, SetupCodeLoginTarget},
	{"a name in a title lookup", "mod", `{"login":"{title:realfriend}","on":true}`,
		`{"login":"_setup_required","on":true}`, SetupCodeLoginTarget},
	{"a name inside a game lookup", "vip", `{"login":"{game:{choice:realfriend}}","on":true}`,
		`{"login":"_setup_required","on":true}`, SetupCodeLoginTarget},
	{"a name in a nested lookup", "shoutout", `{"login":"{choice:{followage:realfriend},{user}}"}`,
		`{"login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a name in a check", "points_add", `{"login":"{if:user.login=realfriend::@@}","amount":5}`,
		`{"login":"_setup_required","amount":5}`, SetupCodeLoginTarget},
	{"a name looked up in a check", "points_add", `{"login":"{if:title:realfriend::@@}","amount":5}`,
		`{"login":"_setup_required","amount":5}`, SetupCodeLoginTarget},
	{"a counter", "mod", `{"login":"{counter:x}","on":true}`, `{"login":"_setup_required","on":true}`, SetupCodeLoginTarget},
	{"a use count", "unban", `{"login":"{count:x}"}`, `{"login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a balance", "vip", `{"login":"{points}","on":true}`, `{"login":"_setup_required","on":true}`, SetupCodeLoginTarget},
	{"a watch time beside the viewer", "shoutout", `{"login":"{choice:{user},{watchtime}}"}`,
		`{"login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a countdown name", "mod", `{"login":"{event.name}","on":true}`, `{"login":"_setup_required","on":true}`, SetupCodeLoginTarget},
	{"a reward title", "raid", `{"login":"{event.reward}"}`, `{"login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a reward cost", "unban", `{"login":"{event.cost}"}`, `{"login":"_setup_required"}`, SetupCodeLoginTarget},
	{"a check on a balance", "shoutout", `{"login":"{if:points:@:}{user}"}`, `{"login":"{if:points:@:}{user}"}`, ""},
	{"the viewer with a leftover id", "ban", `{"who":"viewer","user_id":"4815162342"}`, `{"who":"viewer"}`, ""},
	{"the mentioned viewer with a leftover id", "ban", `{"who":"mention","user_id":"4815162342"}`, `{"who":"mention"}`, ""},
	{"a token with a leftover id", "points_add", `{"who":"login","login":"{user}","user_id":"4815162342","amount":5}`,
		`{"who":"login","login":"{user}","amount":5}`, ""},
	{"a choice of tokens", "shoutout", `{"login":"@{choice:{user},{touser}}"}`, `{"login":"@{choice:{user},{touser}}"}`, ""},
	{"a typed argument", "shoutout", `{"login":"{arg:target}"}`, `{"login":"{arg:target}"}`, ""},
	{"a lookup of the viewer", "shoutout", `{"login":"{title:{user}}"}`, `{"login":"{title:{user}}"}`, ""},
}

var fsChatTextSteps = []fsStepCase{
	{"a verb beside a nested token", "chat", `{"text":"{choice:{user},/pin x}"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb as a fallback", "reply", `{"text":"{args|/shoutout realfriend}"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb behind a nested token in a fallback", "chat", `{"text":"{arg:one|{arg:two}/pin x}"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb behind a nested branch in a fallback", "chat", `{"text":"{arg:one|{if:args::hi}/pin x}"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb behind a nested choice in a fallback", "chat", `{"text":"{arg:one|{choice:/,z}pin x}"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb as a nested option", "chat", `{"text":"{choice:{arg:one|a,/pin x},b}"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb in a branch", "chat", `{"text":"{if:args:hi:/pin x}"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb behind a branch", "chat", `{"text":"{if:args::hi}/pin x"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb behind a token", "chat", `{"text":"{arg:one}/pin x"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb on a later line", "chat", `{"text":"hi\n/announce x"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb cut from its slash", "chat", `{"text":"{if:args:/:z}pin x"}`, `{"text":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb in a clip reply", "clip", `{"title":"","seconds":30,"reply":"/shoutout realfriend"}`,
		`{"title":"","seconds":30,"reply":"setup-required"}`, SetupCodeSlashCommand},
	{"a verb in a countdown reply", "countdown_start", `{"name":"raid","seconds":60,"left_reply":"soon","ready_reply":"/pin x"}`,
		`{"name":"raid","seconds":60,"left_reply":"soon","ready_reply":"setup-required"}`, SetupCodeSlashCommand},
	{"a score", "chat", `{"text":"{var:wins}/{var:losses}"}`, `{"text":"{var:wins}/{var:losses}"}`, ""},
	{"a score out of ten", "chat", `{"text":"{var:wins}/10 wins"}`, `{"text":"{var:wins}/10 wins"}`, ""},
	{"a price", "chat", `{"text":"Only {choice:5,10}/day"}`, `{"text":"Only {choice:5,10}/day"}`, ""},
	{"an address", "chat", `{"text":"{arg:site|https://example.org/a}"}`, `{"text":"{arg:site|https://example.org/a}"}`, ""},
	{"a verb inside a sentence", "chat", `{"text":"{user} /lurk"}`, `{"text":"{user} /lurk"}`, ""},
}

type fsShared struct {
	def   Definition
	notes []SetupNote
}

func fsSharedBothWays(t *testing.T, defs ...Definition) map[string][]fsShared {
	t.Helper()
	rows := make([]FlowExportRow, len(defs))
	flows := make([]map[string]any, len(defs))
	for i, def := range defs {
		rows[i] = FlowExportRow{Name: "x", Definition: def}
		flows[i] = fsEntryMap(fsText(fsExportRef(i)), "x", def)
	}
	out := ExportFlows(rows)
	entries := fsPlanOrFail(t, fsAsFile(flows, nil), fsEmptyImportContext, nil)
	refused := func(entry FlowImportEntry) bool { return entry.Definition == nil }
	if len(out.File.Flows) != len(defs) || slices.ContainsFunc(entries, refused) {
		t.Fatalf("recipes did not pass: export %+v, import %+v", out.Report, entries)
	}
	shared := map[string][]fsShared{}
	for i, entry := range entries {
		shared["export"] = append(shared["export"], fsShared{def: out.File.Flows[i].Definition, notes: out.Report[i].Setup})
		shared["import"] = append(shared["import"], fsShared{def: *entry.Definition, notes: entry.Setup})
	}
	return shared
}

func fsRequireStep(t *testing.T, tc fsStepCase, shared fsShared) {
	t.Helper()
	step := shared.def.Actions[0]
	waits := tc.code != ""
	off, noted, refused := !step.IsEnabled(), fsHasNote(shared.notes, tc.code), len(SetupGaps(shared.def)) > 0
	assert.JSONEq(t, tc.want, string(step.Params))
	assert.Equal(t, [3]bool{waits, waits, waits}, [3]bool{off, noted, refused}, "off, noted, refused when turned on")
}

func TestFlowShareStepsWaitForTheOwnersOwnTargetsAndCommands(t *testing.T) {
	for _, tc := range slices.Concat(fsTargetSteps, fsChatTextSteps) {
		def := fsManualDefinition(domain.Action{Type: tc.typ, Params: codec.RawMessage(tc.params)})
		for way, recipes := range fsSharedBothWays(t, def) {
			t.Run(tc.typ+" "+tc.name+" "+way, func(t *testing.T) { fsRequireStep(t, tc, recipes[0]) })
		}
	}
}

func TestFlowShareTimeLeftRepliesNeverRunAChatCommand(t *testing.T) {
	def := fsCommandDefinition("!hug")
	def.Conditions = []domain.Condition{{Type: "cooldown", Params: codec.RawMessage(
		`{"global_s":60,"left_command":"!timeleft","left_reply":"/shoutout realfriend","ready_reply":"go {user}"}`)}}
	for way, recipes := range fsSharedBothWays(t, def) {
		t.Run(way, func(t *testing.T) {
			shared := recipes[0]
			assert.JSONEq(t, `{"global_s":60,"left_command":"!timeleft","ready_reply":"go {user}"}`, string(shared.def.Conditions[0].Params))
			assert.True(t, fsHasNote(shared.notes, SetupCodeSlashCommand))
		})
	}
}
