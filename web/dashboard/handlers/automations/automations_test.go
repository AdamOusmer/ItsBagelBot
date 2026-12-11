// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations_test

import (
	"net/url"
	"reflect"
	"strings"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
	flow "ItsBagelBot/pkg/automation"

	"go.laravel.com/webtest"

	"ItsBagelBot/web/dashboard/handlers/automations"
	"ItsBagelBot/web/dashboard/routes"
	"ItsBagelBot/web/dashboard/tests"
)

func init() {
	want := reflect.ValueOf(automations.Register).Pointer()
	for _, feature := range routes.AppFeatures {
		if reflect.ValueOf(feature).Pointer() == want {
			return
		}
	}
	routes.AppFeatures = append(routes.AppFeatures, automations.Register)
}

func premiumRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"paid","active":true}`)
	return g
}

func TestFlowExportReadsItsFormFields(t *testing.T) {
	g := premiumRig(t)
	res := g.Client.WithHeader("Accept", "application/json").Upload("/flows?/flowExport", url.Values{"flow": {"automation:one"}})
	res.AssertStatus(400)
	if !strings.Contains(res.Body, "Could not update. Try again in a moment.") {
		t.Fatalf("export never reached the flow store: %s", res.Body)
	}
}

func TestFlowImportReadsItsUpload(t *testing.T) {
	g := premiumRig(t)
	client := g.Client.WithHeader("Accept", "application/json")
	big := webtest.File{Field: "file", Name: "flows.json", Content: []byte(strings.Repeat(" ", flow.MaxFlowFileBytes+1))}
	client.Upload("/flows?/flowImportPreview", nil, big).AssertStatus(413)
	client.Upload("/flows?/flowImportCommit", nil).AssertStatus(400)
}

func TestSaveRefusesMalformedPayloads(t *testing.T) {
	cases := []struct{ name, payload, code string }{
		{"not json", "nope", "invalid_format"},
		{"no flow", `{"ref":null}`, "invalid_format"},
		{"bad node", `{"flow":{"name":"a","nodes":[{"id":1}],"edges":[]},"ref":null}`, "invalid_format"},
		{"missing ref", `{"flow":{"name":"a","nodes":[],"edges":[]}}`, "invalid_format"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := premiumRig(t)
			res := g.Client.PostJSON("/flows/new?/save", map[string]string{"payload": c.payload}).AssertOK()
			if !strings.Contains(res.Body, `"code":"`+c.code+`"`) {
				t.Fatalf("body %.200s lacks code %s", res.Body, c.code)
			}
		})
	}
}

func TestSaveRequiresAChatCommandTrigger(t *testing.T) {
	g := premiumRig(t)
	payload := `{"flow":{"name":"Hug","enabled":true,"nodes":[{"id":"t","type":"twitch.chat.command","x":0,"y":0,"config":{"trigger":"  "}}],"edges":[]},"ref":null}`
	res := g.Client.PostJSON("/flows/new?/save", map[string]string{"payload": payload}).AssertOK()
	if !strings.Contains(res.Body, `"code":"required"`) {
		t.Fatalf("body = %s", res.Body)
	}
}

func TestTestFetchValidatesTheDraftBeforeCallingTheService(t *testing.T) {
	cases := []struct {
		name   string
		form   map[string]string
		status int
	}{
		{"missing url blocks", map[string]string{"name": "d"}, 400},
		{"plain http blocks", map[string]string{"name": "d", "url": "http://api.example.com/x"}, 400},
		{"nameless draft runs", map[string]string{"url": "https://api.example.com/x"}, 502},
		{"bad name alone runs", map[string]string{"name": "", "url": "https://api.example.com/x"}, 502},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			premiumRig(t).Client.PostJSON("/flows/new?/testfetch", c.form).AssertStatus(c.status)
		})
	}
}

func TestUnknownFlowActionIsNotFound(t *testing.T) {
	premiumRig(t).Client.PostJSON("/flows?/nope", map[string]string{}).AssertNotFound()
}

func TestFlowEditorLoadFailuresKeepTheOriginalStatuses(t *testing.T) {
	cases := []struct {
		name   string
		answer string
		want   string
	}{
		{"missing flow is not found", `{"code":"not_found","error":"missing"}`, "/not-found"},
		{"store failure is a server error", "", "/error?code=500"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := premiumRig(t)
			if c.answer != "" {
				g.Answer(t, g.Svc.Config.Subjects.Modules+".automation.get", c.answer)
			}
			g.Client.Get("/flows/a-missing").AssertRedirect(c.want)
		})
	}
}

func TestRehearseGuardsMatchTheEditorActions(t *testing.T) {
	cases := []struct {
		name    string
		state   string
		payload string
		status  int
	}{
		{"free account", `{"status":"free","active":true}`, "{}", 403},
		{"oversized payload", `{"status":"paid","active":true}`, strings.Repeat(" ", 4*domain.MaxDefinitionBytes+1), 400},
		{"not json", `{"status":"paid","active":true}`, "nope", 400},
		{"reaches sesame", `{"status":"paid","active":true}`, `{"definition":{}}`, 502},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, c.state)
			g.Client.PostJSON("/flows/new?/rehearse", map[string]string{"payload": c.payload}).AssertStatus(c.status)
		})
	}
}

func TestRewardFailureBodyCarriesTheStatus(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		status  int
		body    string
	}{
		{"invalid draft", "nope", 400, `"error":"Invalid reward."`},
		{"unreachable service", `{"title":"Hydrate","cost":5}`, 502, `"status":502`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := premiumRig(t).Client.PostJSON("/flows/new?/reward", map[string]string{"payload": c.payload}).AssertStatus(c.status)
			if !strings.Contains(res.Body, c.body) {
				t.Fatalf("body %.200s lacks %s", res.Body, c.body)
			}
		})
	}
}

func TestRevisionFieldReadsLikeJavascriptNumber(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"", ""},
		{"7", `"expected_revision":7`},
		{" 7 ", `"expected_revision":7`},
		{" ", `"expected_revision":0`},
		{"0x10", `"expected_revision":16`},
		{"1e1", `"expected_revision":10`},
		{"1.5", ""},
		{"abc", ""},
		{"Infinity", ""},
		{"9007199254740993", ""},
	}
	for _, c := range cases {
		t.Run("revision "+c.raw, func(t *testing.T) {
			g := premiumRig(t)
			subject := g.Svc.Config.Subjects.Modules + ".automation.set_enabled"
			g.Answer(t, subject, `{}`)
			g.Client.PostJSON("/automations?/setEnabled", map[string]string{"id": "a", "revision": c.raw})
			seen := g.Seen(subject)
			if len(seen) != 1 {
				t.Fatalf("seen = %v, want 1 request", seen)
			}
			if strings.Contains(seen[0], "expected_revision") != (c.want != "") || !strings.Contains(seen[0], c.want) {
				t.Fatalf("request %v lacks %q", seen, c.want)
			}
		})
	}
}

func TestImportSelectionReadsLikeJavascriptNumber(t *testing.T) {
	cases := []struct {
		name    string
		indexes []string
		nothing bool
	}{
		{"fraction and text are dropped", []string{"1.5", "abc"}, true},
		{"out of range is dropped", []string{"-1", "9999"}, true},
		{"whitespace reads as zero", []string{" "}, false},
		{"hex reads as its value", []string{"0x1"}, false},
		{"padded digits", []string{" 2 "}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			file := webtest.File{Field: "file", Name: "flows.json", Content: []byte("{}")}
			res := premiumRig(t).Client.WithHeader("Accept", "application/json").Upload("/flows?/flowImportCommit", url.Values{"index": c.indexes}, file)
			if got := strings.Contains(res.Body, "Nothing selected to import."); got != c.nothing {
				t.Fatalf("nothing selected = %v, want %v: %.200s", got, c.nothing, res.Body)
			}
		})
	}
}

func TestSceneValueIsCompactJSON(t *testing.T) {
	g := premiumRig(t)
	g.Answer(t, g.Svc.Config.Subjects.Gossip+".govee.scenes", `{"scenes":[{"id":"1","name":"Dusk","type":"t","instance":"i","value":{ "a": 1,
 "b": [1, 2] }}]}`)
	res := g.Client.PostJSON("/flows/new?/scenes", map[string]string{"device": "AA:BB", "sku": "H6001"}).AssertOK()
	if want := `"sceneValue":"{\"a\":1,\"b\":[1,2]}"`; !strings.Contains(res.Body, want) {
		t.Fatalf("body %.300s lacks %s", res.Body, want)
	}
}
