// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	alphaState   = `{"status":"paid","active":true,"alpha":true}`
	freeState    = `{"status":"free","active":true}`
	viewReply    = `{"id":5,"kind":"system","template":"powered","name":"P","revision":2,"url":"https://o.example/p"}`
	customReply  = `{"id":7,"kind":"custom","name":"Mine","revision":1}`
	hexHash      = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	poweredBody  = `{"id":"5","every_minutes":"30","show_seconds":"10","directions":"top","align":"center","expected_rev":"1"}`
	refusalReply = `{"error":"%s","code":"%s"}`
)

func alphaRig(t *testing.T, edit func(*session.Session)) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, edit)
	g.AnswerState(t, alphaState)
	return g
}

func subject(g *tests.Rig, verb string) string { return g.Svc.Config.Subjects.Overlays + "." + verb }

func TestAlphaOnlyRoutesAreNotFoundForOtherAccounts(t *testing.T) {
	paths := []string{"/overlays/browse", "/overlays/hub", "/overlays/powered", "/overlays/songqueue", "/overlays/custom", "/overlays/assets"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, freeState)
			version := g.Client.WithHeader("X-Inertia", "true").Get("/not-found").Header.Get("X-Inertia-Version")
			g.Client.Get(path).AssertRedirect("/not-found")
			g.Client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).Get(path).AssertNotFound()
		})
	}
	g := tests.NewRig(t, nil)
	g.AnswerState(t, freeState)
	g.Client.PostJSON("/overlays/hub?/add", map[string]string{}).AssertNotFound()
	g.Client.PostJSON("/overlays/feed", map[string]string{}).AssertNotFound()
}

func TestRootRedirectFollowsAccountAlphaAndDelegateScope(t *testing.T) {
	alpha := alphaRig(t, nil)
	alpha.Client.Get("/overlays").AssertRedirect("/overlays/hub")

	free := tests.NewRig(t, nil)
	free.AnswerState(t, freeState)
	free.Client.Get("/overlays").AssertOK().AssertInertia("Overlays")

	del := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"overlays"} })
	del.AnswerState(t, alphaState)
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
			g := alphaRig(t, nil)
			g.Answer(t, subject(g, c.verb), c.reply)
			res := g.Client.PostJSON(c.path, map[string]string{"id": "5", "template": "songqueue"}).AssertStatus(c.status).AssertHeader("Cache-Control", "no-store")
			if c.want != nil {
				res.AssertExactJSON(c.want)
			}
		})
	}
}

func TestOverlayActionsRefuseDelegates(t *testing.T) {
	paths := []string{"/overlays/hub?/add", "/overlays/hub?/delete", "/overlays/powered?/save", "/overlays/songqueue?/savesongs", "/overlays/custom?/save"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"overlays"} })
			g.AnswerState(t, alphaState)
			g.Client.PostJSON(path, map[string]string{}).AssertRedirect("/delegate/exit")
		})
	}
}

func TestDeleteOverlay(t *testing.T) {
	g := alphaRig(t, nil)
	g.Answer(t, subject(g, "overlay.delete"), `{}`)
	g.Client.PostJSON("/overlays/hub?/delete", map[string]string{"id": "5"}).AssertOK().AssertExactJSON(map[string]any{"deleted": true})
	failing := alphaRig(t, nil)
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
		{"unknown align", strings.Replace(poweredBody, `"center"`, `"middle"`, 1), "", 400, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := alphaRig(t, nil)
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
			g := alphaRig(t, nil)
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
	g := alphaRig(t, nil)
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
	for _, template := range []string{"", "custom", "Powered"} {
		t.Run(template, func(t *testing.T) {
			g := alphaRig(t, nil)
			g.Client.PostJSON("/overlays/hub?/add", map[string]string{"template": template}).AssertStatus(400)
			if got := len(g.Seen(subject(g, "overlay.add_template"))); got != 0 {
				t.Errorf("service calls = %d, want 0", got)
			}
		})
	}
}

func customDocument(t *testing.T, edit func(doc map[string]any)) string {
	t.Helper()
	doc := map[string]any{"version": 2, "kind": "custom", "id": "c1", "name": "Mine", "width": 1920, "height": 1080, "rev": 0, "widgets": []any{}, "assets": map[string]any{}}
	if edit != nil {
		edit(doc)
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func widget(settings map[string]any, edit func(w map[string]any)) map[string]any {
	w := map[string]any{"id": "w1", "name": "n", "kind": "text", "x": 0, "y": 0, "w": 10, "h": 10, "rotation": 0, "opacity": 1, "hidden": false, "locked": false, "settings": settings}
	if edit != nil {
		edit(w)
	}
	return w
}

func withWidgets(widgets ...map[string]any) func(map[string]any) {
	return func(doc map[string]any) {
		list := make([]any, len(widgets))
		for i, w := range widgets {
			list[i] = w
		}
		doc["widgets"] = list
	}
}

func set(key string, value any) func(map[string]any) {
	return func(doc map[string]any) { doc[key] = value }
}

// Verdicts follow web/kit/lib/overlay-document.ts validateDocument, the original gate of this action.
func TestCustomDocumentVerdictsMatchTheOriginalValidator(t *testing.T) {
	system := func(doc map[string]any) {
		doc["kind"], doc["template"], doc["width"], doc["height"] = "system", "powered", 0, 0
		doc["config"] = map[string]any{"every_minutes": 30, "show_seconds": 10, "directions": []string{"top"}, "align": "center"}
	}
	cases := []struct {
		name   string
		edit   func(map[string]any)
		accept bool
	}{
		{"minimal custom", nil, true},
		{"null widgets and assets", func(d map[string]any) { d["widgets"], d["assets"] = nil, nil }, true},
		{"padded name", set("name", "  Mine  "), true},
		{"one widget", withWidgets(widget(map[string]any{}, nil)), true},
		{"system powered", system, true},
		{"old version", set("version", 1), false},
		{"unknown kind", set("kind", "other"), false},
		{"bad id", set("id", "bad id"), false},
		{"blank name", set("name", "   "), false},
		{"negative revision", set("rev", -1), false},
		{"canvas too small", set("width", 100), false},
		{"canvas too large", set("height", 7681), false},
		{"fractional width", set("width", 1920.5), false},
		{"text width", set("width", "1920"), false},
		{"unknown field", set("extra", true), false},
		{"template on custom", set("template", "powered"), false},
		{"widget with unknown field", withWidgets(widget(map[string]any{}, set("extra", 1))), false},
		{"widget opacity above one", withWidgets(widget(map[string]any{}, set("opacity", 2))), false},
		{"widget unknown kind", withWidgets(widget(map[string]any{}, set("kind", "nope"))), false},
		{"widget empty name", withWidgets(widget(map[string]any{}, set("name", ""))), false},
		{"widget without settings", withWidgets(widget(nil, nil)), false},
		{"duplicate widget ids", withWidgets(widget(map[string]any{}, nil), widget(map[string]any{}, nil)), false},
		{"legacy media reference", withWidgets(widget(map[string]any{"src": "/media/" + hexHash + ".png"}, nil)), false},
		{"unknown asset reference", withWidgets(widget(map[string]any{"src": "asset:nope"}, nil)), false},
		{"custom widget without bundle", withWidgets(widget(map[string]any{}, set("kind", "custom"))), false},
		{"asset outside the cdn", set("assets", map[string]any{"a1": map[string]any{"type": "png", "bytes": 10, "w": 1, "h": 1, "duration_ms": 0, "sha256": hexHash, "url": "https://evil.example/a.png"}}), false},
		{"asset over its byte limit", set("assets", map[string]any{"a1": map[string]any{"type": "png", "bytes": 11 << 20, "w": 1, "h": 1, "duration_ms": 0, "sha256": hexHash, "url": "https://cdn.itsbagelbot.com/a.png"}}), false},
		{"system with a canvas", func(d map[string]any) { system(d); d["width"] = 1920 }, false},
		{"system without config", func(d map[string]any) { system(d); delete(d, "config") }, false},
		{"system unknown template", func(d map[string]any) { system(d); d["template"] = "x" }, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := alphaRig(t, nil)
			g.Answer(t, subject(g, "overlay.create_custom"), customReply)
			res := g.Client.PostJSON("/overlays/custom?/save", map[string]string{"document": customDocument(t, c.edit)})
			if c.accept {
				res.AssertOK().AssertJSONPath("ok", true)
				return
			}
			res.AssertBadRequest()
		})
	}
}

func TestCustomSaveRefusals(t *testing.T) {
	conflict := `{"error":"stale","code":"conflict","id":7,"kind":"custom","name":"Held","revision":4,"document":` +
		customDocument(t, set("name", "Held")) + `}`
	cases := []struct {
		name, reply string
		status      int
	}{
		{"saved", customReply, 200},
		{"conflict carries the held document", conflict, 409},
		{"invalid", fmt.Sprintf(refusalReply, "bad", "invalid"), 400},
		{"unavailable", fmt.Sprintf(refusalReply, "down", "unavailable"), 503},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := alphaRig(t, nil)
			g.Answer(t, subject(g, "overlay.save"), c.reply)
			res := g.Client.PostJSON("/overlays/custom?/save", map[string]string{"id": "7", "document": customDocument(t, nil)}).AssertStatus(c.status)
			if c.status == 409 {
				res.AssertJSONPath("current.name", "Held")
			}
		})
	}
}

func TestOverlayAPIRedirectsDelegates(t *testing.T) {
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"overlays"} })
	g.AnswerState(t, alphaState)
	g.Client.GetJSON("/overlays/assets").AssertRedirect("/delegate/exit")
	g.Client.PostJSON("/overlays/feed", map[string]any{"action": "pause"}).AssertRedirect("/delegate/exit")
}

func TestOverlayAPIGates(t *testing.T) {
	cases := []struct {
		name, method, path string
		body               any
		status             int
		code               string
	}{
		{"delete without id", "DELETE", "/overlays/assets", nil, 400, "invalid"},
		{"delete with bad id", "DELETE", "/overlays/assets?id=a%20b", nil, 400, "invalid"},
		{"feed unknown action", "POST", "/overlays/feed", map[string]any{"action": "explode"}, 400, "invalid"},
		{"feed numeric action", "POST", "/overlays/feed", map[string]any{"action": 3}, 400, "invalid"},
		{"feed args not an object", "POST", "/overlays/feed", map[string]any{"action": "pause", "args": []int{1}}, 400, "invalid"},
		{"put without ticket", "PUT", "/overlays/assets?part=1", nil, 400, "invalid"},
		{"put without part or done", "PUT", "/overlays/imports?ticket=abcdefghijklmnop", nil, 400, "invalid"},
		{"put part zero", "PUT", "/overlays/assets?ticket=abcdefghijklmnop&part=0", nil, 400, "invalid"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := alphaRig(t, nil)
			res := g.Client.GetJSON(c.path)
			switch c.method {
			case "POST":
				res = g.Client.PostJSON(c.path, c.body)
			case "DELETE":
				res = g.Client.DeleteJSON(c.path)
			case "PUT":
				res = g.Client.PutJSON(c.path, struct{}{})
			}
			res.AssertStatus(c.status).AssertHeader("Cache-Control", "no-store").AssertExactJSON(map[string]any{"error": c.code})
		})
	}
}

func TestUploadBeginMapsServiceRefusals(t *testing.T) {
	cases := []struct {
		name, reply string
		status      int
		body        map[string]any
	}{
		{"issued", `{"ticket":"abcdefghijklmnop"}`, 200, map[string]any{"declared_size": 10, "name": "a.png"}},
		{"rate limited", fmt.Sprintf(refusalReply, "rate_limited", "forbidden"), 429, map[string]any{"declared_size": 10}},
		{"forbidden", fmt.Sprintf(refusalReply, "quota", "forbidden"), 403, map[string]any{"declared_size": 10}},
		{"conflict", fmt.Sprintf(refusalReply, "busy", "conflict"), 409, map[string]any{"declared_size": 10}},
		{"unknown code", fmt.Sprintf(refusalReply, "odd", "internal"), 503, map[string]any{"declared_size": 10}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := alphaRig(t, nil)
			g.Answer(t, subject(g, "assets.begin"), c.reply)
			g.Client.PostJSON("/overlays/assets", c.body).AssertStatus(c.status).AssertHeader("Cache-Control", "no-store")
		})
	}
}

func TestGalleryAddsIndependentStyle(t *testing.T) {
	g := alphaRig(t, nil)
	add := subject(g, "overlay.add_template")
	g.Answer(t, add, `{"id":7,"kind":"system","template":"songqueue","revision":1}`)
	g.Client.Get("/overlays/browse").AssertOK().AssertInertia("OverlaysBrowse")
	g.Client.PostJSON("/overlays/browse?/add", map[string]string{"template": "songqueue", "style": "unknown"}).AssertStatus(400)
	g.Client.PostJSON("/overlays/browse?/add", map[string]string{"template": "songqueue", "style": "fluid"}).AssertStatus(200)
	calls := g.Seen(add)
	if len(calls) != 1 {
		t.Fatalf("add requests = %d, want 1", len(calls))
	}
	var req overlaysrpc.OverlayAddTemplateRequest
	if err := json.Unmarshal([]byte(calls[0]), &req); err != nil {
		t.Fatal(err)
	}
	if !req.Instance || req.Style != "fluid" {
		t.Fatalf("unexpected selection %+v", req)
	}
}

func TestMissingCopyNeverFallsBackToAnotherSongOverlay(t *testing.T) {
	g := alphaRig(t, nil)
	g.Answer(t, subject(g, "overlay.list"), `{"overlays":[{"id":6,"kind":"system","template":"songqueue","revision":1}]}`)
	for _, route := range []string{"/overlays/browse?id=7", "/overlays/songqueue?id=bad"} {
		g.Client.Get(route).AssertRedirect("/overlays/hub")
	}
}
