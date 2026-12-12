// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	saveAction = "/commands?/save"
	bulkAction = "/commands?/bulk"
)

func newRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	return g
}

func TestSaveRefusesInvalidFields(t *testing.T) {
	base := map[string]any{"name": "raid", "response": "hi"}
	cases := []struct {
		name   string
		change map[string]any
		field  string
	}{
		{"control characters", map[string]any{"response": "first\x00second"}, "response"},
		{"too many distinct fetches", map[string]any{"response": "{urlfetch:a} {urlfetch:b} {urlfetch:c} {urlfetch:d}"}, "response"},
		{"user cooldown over the cap", map[string]any{"user_cooldown": "86401"}, "user_cooldown"},
		{"username as restriction", map[string]any{"allowed_user_id": "modbot_77"}, "allowed_user_id"},
		{"bump counter spaces", map[string]any{"bump_counter": "two words"}, "bump_counter"},
		{"alias own name", map[string]any{"aliases": []string{"raid"}}, "aliases"},
		{"missing name", map[string]any{"name": " "}, "name"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			body := maps.Clone(base)
			maps.Copy(body, c.change)
			res := g.Client.PostJSON(saveAction, body)
			res.AssertStatus(400)
			if !strings.Contains(res.Body, `"`+c.field+`"`) {
				t.Fatalf("body %s does not flag %s", res.Body, c.field)
			}
		})
	}
}

func TestEditSaveCarriesTheActiveSwitch(t *testing.T) {
	cases := []struct {
		name   string
		active any
		want   string
	}{
		{"checked", "on", `"is_active":true`},
		{"unchecked", "", `"is_active":false`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			subject := g.Svc.Config.Subjects.Commands + ".upsert"
			g.Answer(t, subject, `{}`)
			g.Client.PostJSON(saveAction, map[string]any{
				"name": "raid", "response": "hi", "edit": "1", "original_name": "raid", "is_active": c.active,
			}).AssertOK()
			seen := g.Seen(subject)
			if len(seen) != 1 || !strings.Contains(seen[0], c.want) {
				t.Fatalf("upsert requests %v, want one with %s", seen, c.want)
			}
		})
	}
}

func TestBulkRefusesMalformedRequests(t *testing.T) {
	cases := []struct {
		name string
		op   string
		rows []string
	}{
		{"unknown op", "nuke", []string{"a"}},
		{"no names", "enable", nil},
		{"too many names", "enable", make([]string, 101)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			names := make([]string, len(c.rows))
			for i := range names {
				names[i] = "n" + strconv.Itoa(i)
			}
			newRig(t).Client.PostJSON(bulkAction, map[string]any{"op": c.op, "name": names}).AssertStatus(400)
		})
	}
}

func TestUnknownActionAnswersNotFound(t *testing.T) {
	newRig(t).Client.PostJSON("/commands?/nope", map[string]any{}).AssertStatus(404)
}

func hasListedLurkWithUses(rows []map[string]any) bool {
	at := slices.IndexFunc(rows, func(row map[string]any) bool { return row["name"] == "lurk" })
	if at < 0 || len(rows) == 0 {
		return false
	}
	return rows[at]["uses"] == "7" && rows[0]["builtin"] == true
}

func hasURLFirstError(err string, errors map[string]string) bool {
	if errors["url"] == "" || errors["name"] == "" {
		return false
	}
	return err == errors["url"]
}

func TestPageListsCustomCommandsBesideBuiltins(t *testing.T) {
	g := newRig(t)
	g.Answer(t, g.Svc.Config.Subjects.Projector+".commands.get", `{"commands":[{"name":"lurk","response":"brb","is_active":true,"perm":"everyone","cooldown":5,"uses":"7"}]}`)
	g.Answer(t, g.Svc.Config.Subjects.Projector+".modules.get", `{"modules":[]}`)
	res := g.Client.Get("/commands").AssertOK().AssertInertia("Commands")
	rows := res.Prop[[]map[string]any]("commands")
	if !hasListedLurkWithUses(rows) {
		t.Fatalf("commands %v, want builtins then lurk with 7 uses", rows)
	}
}

func TestCommandEditorLoadsFetchesOnDemand(t *testing.T) {
	g := newRig(t)
	subject := g.Svc.Config.Subjects.Commands + ".fetch_list"
	g.AnswerFunc(t, subject, func([]byte) string {
		if len(g.Seen(subject)) == 1 {
			return "{"
		}
		return `{"fetches":[{"name":"weather"}],"keys":[{"label":"forecast"}]}`
	})
	g.Answer(t, g.Svc.Config.Subjects.Projector+".commands.get", `{"commands":[]}`)
	g.Answer(t, g.Svc.Config.Subjects.Projector+".modules.get", `{"modules":[]}`)
	page := g.Client.Get("/commands").AssertOK().AssertPropMissing("fetches")
	if seen := g.Seen(subject); len(seen) != 0 {
		t.Fatalf("list requested editor metadata: %v", seen)
	}
	page.ReloadOnly("fetches").AssertOK().AssertProp("fetches", nil)
	editor := page.ReloadOnly("fetches").AssertOK()
	editor.AssertPropMissing("commands").AssertProp("fetches.defs.0.name", "weather").AssertProp("fetches.keys.0.label", "forecast")
	if seen := g.Seen(subject); len(seen) != 2 || !strings.Contains(seen[1], g.UID) {
		t.Fatalf("editor requests = %v, want a retry for %s", seen, g.UID)
	}
}

func TestSaveFetchInsertionOrderAndTranslation(t *testing.T) {
	g := newRig(t)
	g.Answer(t, g.Svc.Config.Subjects.Commands+".fetch_list", `{"fetches":[{"name":"weather"}],"keys":[]}`)
	res := g.Client.PostJSON("/commands?/savefetch", map[string]any{
		"name": "weather",
		"url":  "http://bad.example.com",
		"kind": "plain",
	})
	res.AssertStatus(400)
	var body struct {
		Error  string            `json:"error"`
		Errors map[string]string `json:"errors"`
	}
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !hasURLFirstError(body.Error, body.Errors) {
		t.Fatalf("body = %+v, want url error first", body)
	}
}

func TestTestFetchBurstLimitAndMessage(t *testing.T) {
	g := newRig(t)
	g.Answer(t, gossiprpc.Subject(g.Svc.Config.Subjects.Gossip, "custom", "fetch"), `{"status":"ok","values":["ok"],"ms":5,"sample":"ok"}`)
	payload := map[string]any{"name": "weather", "url": "https://api.example.com/data", "kind": "plain"}
	for range 6 {
		g.Client.PostJSON("/commands?/testfetch", payload).AssertOK()
	}
	limited := g.Client.PostJSON("/commands?/testfetch", payload)
	limited.AssertStatus(429)
	if !strings.Contains(limited.Body, "Wait about 10 seconds") {
		t.Fatalf("429 body %s missing wait message", limited.Body)
	}
}

func TestBulkToggleBuiltinUsesPatch(t *testing.T) {
	g := newRig(t)
	g.Answer(t, g.Svc.Config.Subjects.Projector+".commands.get", `{"commands":[]}`)
	g.Answer(t, g.Svc.Config.Subjects.Modules+".patch", `{"modules":[]}`)
	g.Client.PostJSON(bulkAction, map[string]any{"op": "disable", "name": []string{"uptime"}}).AssertOK()
	if seen := g.Seen(g.Svc.Config.Subjects.Modules + ".patch"); len(seen) != 1 {
		t.Fatalf("patch calls = %v, want 1", seen)
	}
	if upserts := g.Seen(g.Svc.Config.Subjects.Modules + ".upsert"); len(upserts) != 0 {
		t.Fatalf("unexpected upsert calls %v", upserts)
	}
}

func TestSaveValidationParityWithDomainValidate(t *testing.T) {
	cases := []struct {
		name      string
		cmdName   string
		response  string
		cooldown  string
		domainErr error
	}{
		{"space in name", "bad name", "hi", "0", validate.CommandName("bad name")},
		{"long name", strings.Repeat("a", 65), "hi", "0", validate.CommandName(strings.Repeat("a", 65))},
		{"too many lines", "raid", "1\n2\n3\n4\n5\n6", "0", validate.CommandResponse("1\n2\n3\n4\n5\n6")},
		{"cooldown over max", "raid", "hi", "86401", validate.Cooldown(86401)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.domainErr == nil {
				t.Fatalf("expected domain validate error for %s", c.name)
			}
			newRig(t).Client.PostJSON(saveAction, map[string]any{
				"name": c.cmdName, "response": c.response, "cooldown": c.cooldown,
			}).AssertStatus(400)
		})
	}
}
