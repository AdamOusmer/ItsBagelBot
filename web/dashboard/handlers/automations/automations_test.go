// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations_test

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
	flow "ItsBagelBot/pkg/automation"

	"go.laravel.com/webtest"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

func premiumRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"paid","active":true}`)
	return g
}

func recipeRig(t *testing.T, modules, recipes string) *tests.Rig {
	t.Helper()
	g := premiumRig(t)
	subjects := g.Svc.Config.Subjects
	g.Answer(t, subjects.Projector+".commands.get", `{}`)
	g.Answer(t, subjects.Modules+".list", modules)
	g.Answer(t, subjects.Modules+".automation.list", recipes)
	g.Answer(t, subjects.Modules+".automation.upsert", `{"automation":{"id":"fresh","revision":1}}`)
	return g
}

func recipeFile(recipes string) webtest.File {
	text := `{"format":"` + flow.FlowFileFormat + `","version":1,"flows":[` + recipes + `]}`
	return webtest.File{Field: "file", Name: "flows.json", Content: []byte(text)}
}

func greetings(key string) string {
	var recipes []string
	for _, id := range []string{"f1", "f2", "f3"} {
		recipes = append(recipes, `{"`+key+`":"`+id+`","name":"`+id+`","definition":{"version":1,"trigger":{"type":"command","params":{"name":"`+id+`"}},"actions":[{"type":"chat","params":{"text":"Hi"}}]}}`)
	}
	return strings.Join(recipes, ",")
}

func TestEveryPickedRecipeIsImported(t *testing.T) {
	cases := []struct {
		name   string
		picked url.Values
		status int
		want   []string
	}{
		{"two of three", url.Values{"index[]": {"0", "2"}}, 200, []string{"created", "skipped", "created"}},
		{"one of three", url.Values{"index": {"1"}}, 200, []string{"skipped", "created", "skipped"}},
		{"none of three", nil, 400, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := recipeRig(t, `{}`, `{}`)
			res := g.Client.WithHeader("Accept", "application/json").Upload("/flows?/flowImportCommit", c.picked, recipeFile(greetings("ref"))).AssertStatus(c.status)

			var reply struct {
				Results []flow.FlowImportResult `json:"results"`
			}
			if err := json.Unmarshal([]byte(res.Body), &reply); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, result := range reply.Results {
				got = append(got, result.Status)
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("recipes came back %v, want %v: %s", got, c.want, res.Body)
			}
		})
	}
}

func TestEveryPickedRecipeIsExported(t *testing.T) {
	g := recipeRig(t, `{}`, `{"automations":[`+greetings("id")+`]}`)
	picked := url.Values{"flow[]": {"automation:f1", "automation:f3"}}
	res := g.Client.WithHeader("Accept", "application/json").Upload("/flows?/flowExport", picked).AssertOK()
	if !strings.Contains(res.Body, `"exported":2`) {
		t.Fatalf("two recipes were not exported: %s", res.Body)
	}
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

func TestRewardTitlesAreFreeForTheRecipeThatHasThem(t *testing.T) {
	cases := []struct {
		name, page      string
		status, updates int
	}{
		{"same recipe", "/flows/a-own", 200, 1},
		{"new recipe", "/flows/new", 409, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := premiumRig(t)
			subjects := g.Svc.Config.Subjects
			update := subjects.OutgressRPC + ".channelpoints.update"
			g.Answer(t, subjects.Modules+".list", `{}`)
			g.Answer(t, subjects.Modules+".automation.list", `{"automations":[{"id":"own","definition":{"trigger":{"type":"reward","params":{"reward_id":"rw-1","title":"Hydrate"}}}}]}`)
			g.Answer(t, subjects.Modules+".automation.get", `{"automation":{"id":"own","enabled":true}}`)
			g.Answer(t, subjects.OutgressRPC+".channelpoints.list", `{"rewards":[{"id":"rw-1","title":"Hydrate"}]}`)
			g.Answer(t, update, `{"reward":{"id":"rw-1","title":"Hydrate","cost":5}}`)

			g.Client.PostJSON(c.page+"?/reward", map[string]string{"payload": `{"title":"Hydrate","cost":5}`}).AssertStatus(c.status)

			if sent := len(g.Seen(update)); sent != c.updates {
				t.Fatalf("sent %d updates, want %d", sent, c.updates)
			}
		})
	}
}

func TestImportedRecipesArriveWithATakenRewardStillToPick(t *testing.T) {
	g := recipeRig(t, `{"modules":[{"name":"channelpoints","is_enabled":true,"configs":{"rewards":[{"id":"rw-1","title":"Hydrate"}]}}]}`, `{}`)
	subjects := g.Svc.Config.Subjects
	g.Answer(t, subjects.OutgressRPC+".channelpoints.list", `{"rewards":[{"id":"rw-1","title":"Hydrate"}]}`)
	recipe := `{"version":1,"trigger":{"type":"reward","params":{"reward_id":"setup-required","title":"Hydrate","cost":5}},"actions":[{"type":"chat","params":{"text":"Drink up"}}]}`
	file := recipeFile(`{"ref":"f1","name":"Hydrate","definition":` + recipe + `}`)

	res := g.Client.WithHeader("Accept", "application/json").Upload("/flows?/flowImportCommit", url.Values{"index": {"0"}}, file)

	if !strings.Contains(res.Body, `"status":"created"`) {
		t.Fatalf("recipe was not imported: %s", res.Body)
	}
	if saved := strings.Join(g.Seen(subjects.Modules+".automation.upsert"), ""); !strings.Contains(saved, `"reward_id":"setup-required"`) {
		t.Fatalf("recipe was saved without a reward to pick: %s", saved)
	}
}

func TestOldAutomationLinksOpenRecipes(t *testing.T) {
	for _, c := range []struct{ from, to string }{
		{"/automations", "/flows"},
		{"/automations/new", "/flows/new"},
		{"/automations/saved-123", "/flows/a-saved-123"},
	} {
		t.Run(c.from, func(t *testing.T) {
			premiumRig(t).Client.Get(c.from).AssertRedirect(c.to)
		})
	}
}

func TestRecipesBelongToTheOwner(t *testing.T) {
	payload := `{"flow":{"name":"Hug","enabled":true,"nodes":[{"id":"t","type":"twitch.chat.command","x":0,"y":0,"config":{"trigger":"hug"}}],"edges":[]},"ref":null}`
	cases := []struct {
		name string
		send func(*tests.Rig)
	}{
		{"page", func(g *tests.Rig) { g.Client.Get("/flows").AssertRedirect("/modules") }},
		{"save", func(g *tests.Rig) {
			g.Client.PostJSON("/flows/new?/save", map[string]string{"payload": payload}).AssertRedirect("/modules")
		}},
		{"run", func(g *tests.Rig) {
			g.Client.PostJSON("/flows/new?/run", map[string]string{"name": "Hug"}).AssertRedirect("/modules")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewDelegateRig(t, func(s *session.Session) {
				s.Sections = []string{"modules", "commands", "channelpoints", "billing"}
			})
			g.AnswerState(t, `{"status":"paid","active":true}`)
			modules := g.Svc.Config.Subjects.Modules + ".>"
			runs := g.Svc.Config.Subjects.Automations + ".>"
			g.Answer(t, modules, `{}`)
			g.Answer(t, runs, `{}`)

			c.send(g)

			if seen := append(g.Seen(modules), g.Seen(runs)...); len(seen) != 0 {
				t.Fatalf("helper reached the recipe services: %v", seen)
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
			res := premiumRig(t).Client.WithHeader("Accept", "application/json").Upload("/flows?/flowImportCommit", url.Values{"index[]": c.indexes}, file)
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
