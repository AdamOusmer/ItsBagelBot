// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	paidState    = `{"status":"paid","active":true}`
	freeState    = `{"status":"free","active":true}`
	viewReply    = `{"id":5,"kind":"system","template":"powered","name":"P","revision":2,"url":"https://o.example/p"}`
	poweredBody  = `{"id":"5","every_minutes":"30","show_seconds":"10","directions":"top","align":"center","expected_rev":"1"}`
	refusalReply = `{"error":"%s","code":"%s"}`
)

func paidRig(t *testing.T, edit func(*session.Session)) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, edit)
	g.AnswerState(t, paidState)
	return g
}

func subject(g *tests.Rig, verb string) string { return g.Svc.Config.Subjects.Overlays + "." + verb }

func TestEveryAccountGetsTheOverlayHub(t *testing.T) {
	pages := []struct{ path, component string }{
		{"/overlays/hub", "OverlaysHub"},
		{"/overlays/browse", "OverlaysBrowse"},
		{"/overlays/browse/support", "OverlaysBrowse"},
	}
	for _, page := range pages {
		t.Run(page.path, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, freeState)
			g.Client.Get(page.path).AssertOK().AssertInertia(page.component)
		})
	}
}

func TestRankedLibraryRequiresAlpha(t *testing.T) {
	const path = "/overlays/browse/mcsr"
	for _, state := range []string{freeState, paidState} {
		g := tests.NewRig(t, nil)
		g.AnswerState(t, state)
		g.Client.Get(path).AssertRedirect("/overlays/hub")
	}
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true,"alpha":true}`)
	g.Client.Get(path).AssertOK().AssertInertia("OverlaysBrowse")
}

func TestLibraryTellsThePageAboutAlpha(t *testing.T) {
	for state, want := range map[string]bool{freeState: false, paidState: false, `{"status":"free","active":true,"alpha":true}`: true} {
		g := tests.NewRig(t, nil)
		g.AnswerState(t, state)
		if got := g.Client.Get("/overlays/browse").AssertOK().Prop[bool]("alpha"); got != want {
			t.Errorf("alpha = %v for %s, want %v", got, state, want)
		}
	}
}

func TestLibrarySaysWhenTheAccountCannotBeRead(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.Client.Get("/overlays/browse/mcsr").AssertRedirect("/overlays/browse")
	if !g.Client.Get("/overlays/browse").AssertOK().Prop[bool]("unavailable") {
		t.Error("a failed account read must be reported")
	}
	g.AnswerState(t, `{"status":"free","active":true,"alpha":true}`)
	if g.Client.Get("/overlays/browse/mcsr").AssertOK().Prop[bool]("unavailable") {
		t.Error("a later read must recover")
	}
}

func TestRootRedirectsToTheHubWithinDelegateScope(t *testing.T) {
	free := tests.NewRig(t, nil)
	free.AnswerState(t, freeState)
	free.Client.Get("/overlays").AssertRedirect("/overlays/hub")

	del := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"overlays"} })
	del.AnswerState(t, paidState)
	del.Client.Get("/overlays").AssertRedirect("/delegate/exit")
}

func TestOverlayLinkActions(t *testing.T) {
	cases := []struct {
		name, path, verb, reply string
		status                  int
		want                    map[string]any
	}{
		{"add", "/overlays/hub?/add", "overlay.add_template", viewReply, 200, map[string]any{"id": 5, "revision": 2, "url": "https://o.example/p"}},
		{"rotate", "/overlays/powered?/rotate", "overlay.rotate", viewReply, 200, map[string]any{"id": 5, "revision": 2, "url": "https://o.example/p"}},
		{"unavailable", "/overlays/hub?/add", "overlay.add_template", fmt.Sprintf(refusalReply, "down", "unavailable"), 503, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := paidRig(t, nil)
			g.Answer(t, subject(g, "overlay.get"), viewReply)
			g.Answer(t, subject(g, c.verb), c.reply)
			res := g.Client.PostJSON(c.path, map[string]string{"id": "5", "template": "songqueue"}).AssertStatus(c.status).AssertHeader("Cache-Control", "no-store")
			if c.want != nil {
				res.AssertExactJSON(c.want)
			}
		})
	}
}

func TestOverlayActionsRefuseDelegates(t *testing.T) {
	paths := []string{"/overlays/hub?/add", "/overlays/hub?/delete", "/overlays/powered?/save", "/overlays/songqueue?/savesongs", "/overlays/mcsr?/save", "/overlays/pet?/save"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"overlays"} })
			g.AnswerState(t, paidState)
			g.Client.PostJSON(path, map[string]string{}).AssertRedirect("/delegate/exit")
		})
	}
}

func TestDeleteOverlay(t *testing.T) {
	g := paidRig(t, nil)
	g.Answer(t, subject(g, "overlay.get"), viewReply)
	g.Answer(t, subject(g, "overlay.delete"), `{}`)
	g.Client.PostJSON("/overlays/hub?/delete", map[string]string{"id": "5"}).AssertOK().AssertExactJSON(map[string]any{"deleted": true})
	failing := paidRig(t, nil)
	failing.Answer(t, subject(failing, "overlay.get"), viewReply)
	failing.Answer(t, subject(failing, "overlay.delete"), fmt.Sprintf(refusalReply, "down", "unavailable"))
	failing.Client.PostJSON("/overlays/hub?/delete", map[string]string{"id": "5"}).AssertServiceUnavailable()
}

func TestPoweredSave(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		reply  string
		status int
		want   map[string]any
	}{
		{"saved", poweredBody, `{"id":5,"kind":"system","template":"powered","name":"P","revision":3}`, 200, map[string]any{"ok": true, "rev": 3}},
		{"conflict", poweredBody, fmt.Sprintf(refusalReply, "stale", "conflict"), 409, map[string]any{"conflict": true}},
		{"invalid from service", poweredBody, fmt.Sprintf(refusalReply, "bad", "invalid"), 400, nil},
		{"unavailable", poweredBody, fmt.Sprintf(refusalReply, "down", "unavailable"), 503, nil},
		{"every below range", strings.Replace(poweredBody, `"30"`, `"4"`, 1), "", 400, nil},
		{"every above range", strings.Replace(poweredBody, `"30"`, `"121"`, 1), "", 400, nil},
		{"every not whole", strings.Replace(poweredBody, `"30"`, `"3.5"`, 1), "", 400, nil},
		{"show below range", strings.Replace(poweredBody, `"10"`, `"5"`, 1), "", 400, nil},
		{"two directions", strings.Replace(poweredBody, `"top"`, `"top,left"`, 1), "", 400, nil},
		{"unknown powered style", strings.Replace(poweredBody, `"align"`, `"style":"deck","align"`, 1), "", 400, nil},
		{"unknown align", strings.Replace(poweredBody, `"center"`, `"middle"`, 1), "", 400, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := paidRig(t, nil)
			if c.reply != "" {
				g.Answer(t, subject(g, "overlay.save"), c.reply)
			}
			var form map[string]string
			if err := json.Unmarshal([]byte(c.body), &form); err != nil {
				t.Fatal(err)
			}
			res := g.Client.PostJSON("/overlays/powered?/save", form).AssertStatus(c.status)
			if c.want != nil {
				res.AssertExactJSON(c.want)
			}
		})
	}
}

func TestSongsSave(t *testing.T) {
	const body = `{"id":"6","style":"deck","up_next":"1","expected_rev":"1"}`
	cases := []struct {
		name   string
		body   string
		reply  string
		status int
		want   map[string]any
	}{
		{"saved", body, `{"id":6,"kind":"system","template":"songqueue","name":"S","revision":2}`, 200, map[string]any{"ok": true, "rev": 2}},
		{"conflict", body, fmt.Sprintf(refusalReply, "stale", "conflict"), 409, map[string]any{"conflict": true}},
		{"unavailable", body, fmt.Sprintf(refusalReply, "down", "unavailable"), 503, nil},
		{"invalid progress color", `{"style":"pulse","progress_color":"url(image)"}`, "", 400, nil},
		{"invalid background", `{"style":"poster","background":"broken"}`, "", 400, nil},
		{"invalid opacity", `{"style":"poster","background":"{\"kind\":\"solid\",\"stops\":[{\"color\":\"#151518\",\"position\":0}],\"opacity\":101}"}`, "", 400, nil},
		{"unknown style", strings.Replace(body, `"deck"`, `"wide"`, 1), "", 400, nil},
		{"empty style", strings.Replace(body, `"deck"`, `""`, 1), "", 400, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := paidRig(t, nil)
			if c.reply != "" {
				g.Answer(t, subject(g, "overlay.save"), c.reply)
			}
			var form map[string]string
			if err := json.Unmarshal([]byte(c.body), &form); err != nil {
				t.Fatal(err)
			}
			res := g.Client.PostJSON("/overlays/songqueue?/savesongs", form).AssertStatus(c.status)
			if c.want != nil {
				res.AssertExactJSON(c.want)
			}
		})
	}
}

func TestSongsSaveForwardsTransparentGradient(t *testing.T) {
	g := paidRig(t, nil)
	save := subject(g, "overlay.save")
	g.Answer(t, save, `{"id":6,"kind":"system","template":"songqueue","revision":2}`)
	g.Client.PostJSON("/overlays/songqueue?/savesongs", map[string]string{
		"id": "6", "expected_rev": "1", "style": "poster", "progress_color": "#44BB88", "background": `{"kind":"random","angle":135,"opacity":0,"seed":923,"fade":70,"stops":[{"color":"#112233","position":0},{"color":"#224466","position":80}]}`,
	}).AssertStatus(200)
	var body overlaysrpc.OverlaySaveRequest
	calls := g.Seen(save)
	if len(calls) != 1 {
		t.Fatalf("save requests = %d, want 1", len(calls))
	}
	if err := json.Unmarshal([]byte(calls[0]), &body); err != nil {
		t.Fatal(err)
	}
	if body.Songs.ProgressColor != "#44BB88" {
		t.Fatalf("unexpected progress color %q", body.Songs.ProgressColor)
	}
	want := overlaysrpc.SongBackground{Kind: "random", Stops: []overlaysrpc.SongStop{{Color: "#112233", Position: 0}, {Color: "#224466", Position: 80}}, Opacity: 0, Angle: 135, Seed: 923, Fade: 70}
	if got := body.Songs.Background; !reflect.DeepEqual(got, &want) {
		t.Fatalf("background = %+v, want %+v", got, want)
	}
}

func TestAddTemplateRefusesUnknownTemplates(t *testing.T) {
	for _, template := range []string{"", "custom", "Powered", "emotewall", "eventlist", "chatbox"} {
		t.Run(template, func(t *testing.T) {
			g := paidRig(t, nil)
			g.Client.PostJSON("/overlays/hub?/add", map[string]string{"template": template}).AssertStatus(400)
			if got := len(g.Seen(subject(g, "overlay.add_template"))); got != 0 {
				t.Errorf("service calls = %d, want 0", got)
			}
		})
	}
}

func TestGalleryAddsIndependentStyle(t *testing.T) {
	for _, tc := range []struct{ template, style, invalid string }{
		{"songqueue", "fluid", "ink"},
		{"powered", "ink", "fluid"},
		{"mcsr", "detailed", ""}, {"mcsr", "compact", "ink"}, {"mcsr", "minimal", "fluid"},
		{"mcsr", "bastion", "treasure"},
		{"pet", "", "ink"},
	} {
		t.Run(tc.template, func(t *testing.T) {
			g := paidRig(t, nil)
			add := subject(g, "overlay.add_template")
			g.Answer(t, add, fmt.Sprintf(`{"id":7,"kind":"system","template":"%s","revision":1}`, tc.template))
			g.Client.Get("/overlays/browse").AssertOK().AssertInertia("OverlaysBrowse")
			form := map[string]string{"template": tc.template, "style": tc.invalid}
			g.Client.PostJSON("/overlays/browse?/add", form).AssertStatus(400)
			form["style"] = tc.style
			g.Client.PostJSON("/overlays/browse?/add", form).AssertStatus(200)
			calls := g.Seen(add)
			if len(calls) != 1 {
				t.Fatalf("add requests = %d, want 1", len(calls))
			}
			var req overlaysrpc.OverlayAddTemplateRequest
			if err := json.Unmarshal([]byte(calls[0]), &req); err != nil {
				t.Fatal(err)
			}
			if req.Instance == (tc.template == "pet") || string(req.Style) != tc.style {
				t.Fatalf("unexpected selection %+v", req)
			}
		})
	}
}

func TestMissingCopyNeverFallsBackToAnotherSongOverlay(t *testing.T) {
	g := paidRig(t, nil)
	g.Answer(t, subject(g, "overlay.list"), `{"overlays":[{"id":6,"kind":"system","template":"songqueue","revision":1}]}`)
	for _, route := range []string{"/overlays/browse?id=7", "/overlays/songqueue?id=bad"} {
		g.Client.Get(route).AssertRedirect("/overlays/hub")
	}
}

func TestCustomOverlayEndpointsRemoved(t *testing.T) {
	g := paidRig(t, nil)
	for _, path := range []string{"/overlays/custom", "/overlays/assets", "/overlays/imports", "/overlays/feed"} {
		g.Client.PostJSON(path, map[string]string{}).AssertNotFound()
	}
}

func TestChatboxEditorRemoved(t *testing.T) {
	g := paidRig(t, nil)
	g.Client.Get("/overlays/widget?id=9").AssertRedirect("/not-found")
	g.Client.PostJSON("/overlays/widget?/savewidget", map[string]string{"id": "9"}).AssertNotFound()
	g.Client.PostJSON("/overlays/browse?/add", map[string]string{"template": "chatbox"}).AssertStatus(400)
}

func TestLegacyRootActionsRemoved(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, freeState)
	g.Client.PostJSON("/overlays?/savewidget", map[string]string{"id": "9"}).AssertStatus(http.StatusMethodNotAllowed)
	if len(g.Seen(subject(g, "overlay.save"))) != 0 {
		t.Fatal("unexpected save of hidden chatbox")
	}
}

func TestDashboardCannotChangeHiddenLinks(t *testing.T) {
	for _, reply := range []string{`{"id":9,"kind":"custom"}`, `{"id":9,"kind":"system","template":"chatbox"}`} {
		g := paidRig(t, nil)
		g.Answer(t, subject(g, "overlay.get"), reply)
		for _, action := range []string{"rotate", "delete"} {
			g.Client.PostJSON("/overlays/hub?/"+action, map[string]string{"id": "9"}).AssertServiceUnavailable()
			if len(g.Seen(subject(g, "overlay."+action))) != 0 {
				t.Fatalf("unexpected %s of hidden overlay", action)
			}
		}
	}
}

func TestWidgetSave(t *testing.T) {
	cases := []struct {
		kind, settings string
		want           map[string]any
	}{
		{"mcsr", `{"font":"modern","layout":"bastion","bastions":["housing","bridge"],"tint":true}`,
			map[string]any{"font": "modern", "layout": "bastion", "bastions": []any{"housing", "bridge"}, "tint": true}},
		{"pet", `{"animal":"rex","color":"mint","name":"Crumb","bits":false}`,
			map[string]any{"animal": "rex", "color": "mint", "name": "Crumb", "bits": false}},
	}
	for _, c := range cases {
		t.Run(c.kind, func(t *testing.T) {
			g := paidRig(t, nil)
			save := subject(g, "overlay.save")
			g.Answer(t, save, fmt.Sprintf(`{"id":8,"kind":"system","template":"%s","revision":4}`, c.kind))
			g.Client.PostJSON("/overlays/"+c.kind+"?/save", map[string]string{"id": "8", "expected_rev": "3", "settings": c.settings}).AssertOK()
			var body overlaysrpc.OverlaySaveRequest
			if err := json.Unmarshal([]byte(g.Seen(save)[0]), &body); err != nil {
				t.Fatal(err)
			}
			want := &overlaysrpc.WidgetConfig{Kind: c.kind, Settings: c.want}
			if !reflect.DeepEqual(body.Widget, want) || body.Revision != 3 {
				t.Fatalf("unexpected save: %+v", body)
			}
		})
	}
}

func TestPetPageWithoutAPetOpensTheLibrary(t *testing.T) {
	g := paidRig(t, nil)
	g.Answer(t, subject(g, "overlay.list"), `{"overlays":[]}`)
	g.Client.Get("/overlays/pet").AssertRedirect("/overlays/browse")
}

func TestPetPageCarriesTheExtensionID(t *testing.T) {
	for _, id := range []string{"", "abc123"} {
		g := paidRig(t, nil)
		g.Svc.Config.TwitchExtensionID = id
		g.Answer(t, subject(g, "overlay.list"), `{"overlays":[{"id":9,"kind":"system","template":"pet","revision":1}]}`)
		g.Answer(t, subject(g, "overlay.get"), `{"id":9,"kind":"system","template":"pet","revision":1}`)
		page := g.Client.Get("/overlays/pet").AssertOK().AssertInertia("OverlaysPet")
		if got := page.Prop[string]("extensionId"); got != id {
			t.Errorf("extensionId = %q, want %q", got, id)
		}
	}
}
