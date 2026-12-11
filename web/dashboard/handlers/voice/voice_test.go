// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package voice_test

import (
	"testing"

	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	okAllowance = `{"plan":"premium","period":"2026-11","limit_tokens":90000,"used_tokens":20025,"remaining_tokens":69975,"reason":"ok"}`
	noPlan      = `{"plan":"free","period":"2026-11","reason":"no_plan"}`
	ttsView     = `{"settings":{"voice":"Puck","enabled":true,"max_seconds":45},"configured":true,"revision":6}`
	down        = `{"error":"down","code":"internal"}`
)

func voiceRig(t *testing.T, allowance string) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"paid","active":true}`)
	g.Answer(t, g.Svc.Config.Subjects.Dashboard+".voice_get", allowance)
	return g
}

func TestVoicePageProps(t *testing.T) {
	cases := []struct {
		name      string
		allowance string
		locked    bool
		reason    string
		overlay   bool
	}{
		{"unlocked", okAllowance, false, "ok", true},
		{"no plan is locked", noPlan, true, "no_plan", false},
		{"allowance failure degrades", down, false, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := voiceRig(t, c.allowance)
			g.Answer(t, g.Svc.Config.Subjects.Overlays+".tts.get", ttsView)
			res := g.Client.Get("/voice").AssertOK().AssertInertia("Voice").AssertProp("readOnly", false).AssertProp("locked", c.locked)
			if c.reason != "" {
				res.AssertProp("allowance.reason", c.reason)
			} else {
				res.AssertProp("allowance", nil)
			}
			if c.overlay {
				res.AssertProp("overlay.revision", 6).AssertProp("alerts", nil)
				return
			}
			res.AssertProp("overlay", nil).AssertProp("safety", nil)
		})
	}
}

func TestVoicePageRedirectsDelegates(t *testing.T) {
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"commands"} })
	g.AnswerState(t, `{"status":"paid","active":true}`)
	g.Client.Get("/voice").AssertRedirect("/commands")
}

func TestVoiceActionsRedirectDelegates(t *testing.T) {
	actions := []string{"save", "saveCommand", "rotateOverlay", "testAlert", "blockViewer", "unblockViewer"}
	for _, action := range actions {
		t.Run(action, func(t *testing.T) {
			g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"voice"} })
			g.AnswerState(t, `{"status":"paid","active":true}`)
			g.Client.PostJSON("/voice?/"+action, map[string]string{}).AssertRedirect("/delegate/exit")
		})
	}
}

func TestVoiceTestAlertResults(t *testing.T) {
	cases := []struct {
		name, reply string
		status      int
		want        map[string]any
	}{
		{"queued", `{"status":"queued"}`, 200, map[string]any{"testAlertSent": true}},
		{"no link", `{"status":"no_link"}`, 409, map[string]any{"testAlertError": "Create an OBS link before sending a test alert."}},
		{"no minutes", `{"status":"no_minutes"}`, 409, map[string]any{"testAlertError": "You have no Premium voice minutes left."}},
		{"rate limited", `{"status":"rate_limited"}`, 429, map[string]any{"testAlertError": "Wait 10 seconds between test alerts."}},
		{"disabled", `{"status":"disabled"}`, 403, map[string]any{"testAlertError": "Premium voice is unavailable or turned off."}},
		{"no overlay", `{"status":"no_overlay"}`, 409, map[string]any{"testAlertError": "No OBS overlay is connected. Add the link as a browser source in OBS, then try again."}},
		{"unknown status", `{"status":"odd"}`, 503, map[string]any{"testAlertError": "Could not send the test alert. Try again."}},
		{"service failure", down, 503, map[string]any{"testAlertError": "Could not send the test alert. Try again."}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := voiceRig(t, okAllowance)
			g.Answer(t, "rpc.voice.test", c.reply)
			g.Client.PostJSON("/voice?/testAlert", map[string]string{}).AssertStatus(c.status).AssertExactJSON(c.want)
		})
	}
}

func TestVoiceRotateOverlayResults(t *testing.T) {
	cases := []struct {
		name, reply string
		status      int
		want        map[string]any
	}{
		{"rotated", `{"url":"https://overlay.example/tts#abc"}`, 200, map[string]any{"overlayUrl": "https://overlay.example/tts#abc"}},
		{"forbidden", `{"error":"no","code":"forbidden"}`, 403, map[string]any{"overlayError": "Cloud voice is unavailable for this account."}},
		{"failure", down, 503, map[string]any{"overlayError": "Could not create a link. Try again."}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := voiceRig(t, okAllowance)
			g.Answer(t, g.Svc.Config.Subjects.Overlays+".tts.rotate", c.reply)
			g.Client.PostJSON("/voice?/rotateOverlay", map[string]string{}).AssertStatus(c.status).
				AssertHeader("Cache-Control", "no-store").AssertExactJSON(c.want)
		})
	}
}

func TestVoiceBlockActions(t *testing.T) {
	cases := []struct {
		name, action string
		form         map[string]string
		reply        string
		status       int
		want         map[string]any
	}{
		{"unblock", "unblockViewer", map[string]string{"viewer_id": "5"}, `{"viewers":[]}`, 200, map[string]any{"blocksChanged": true}},
		{"unblock failure", "unblockViewer", map[string]string{"viewer_id": "5"}, down, 503, map[string]any{"blockError": "Could not update blocked viewers. Try again."}},
		{"block without a name", "blockViewer", map[string]string{"viewer": " @ "}, "", 400, map[string]any{"blockError": "No Twitch user with that name."}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := voiceRig(t, okAllowance)
			if c.reply != "" {
				g.Answer(t, g.Svc.Config.Subjects.Overlays+".tts.unblock", c.reply)
			}
			g.Client.PostJSON("/voice?/"+c.action, c.form).AssertStatus(c.status).AssertExactJSON(c.want)
		})
	}
}

func TestVoiceSaveRefusals(t *testing.T) {
	cases := []struct {
		name      string
		allowance string
		form      map[string]string
		status    int
		message   string
	}{
		{"empty body", okAllowance, map[string]string{}, 400, ""},
		{"bad voice", okAllowance, map[string]string{"voice": "kore", "enabled": "true", "max_seconds": "60", "expected_rev": "1"}, 400, ""},
		{"no plan", noPlan, map[string]string{"voice": "Kore", "enabled": "true", "max_seconds": "60", "expected_rev": "1"}, 403, "Premium voice settings are unavailable for this account."},
		{"allowance failure", down, map[string]string{"voice": "Kore", "enabled": "true", "max_seconds": "60", "expected_rev": "1"}, 503, "Could not save voice settings. Try again."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := voiceRig(t, c.allowance)
			res := g.Client.PostJSON("/voice?/save", c.form).AssertStatus(c.status)
			if c.message != "" {
				res.AssertJSONPath("error", c.message)
			}
		})
	}
}

func TestUnknownVoiceActionIsNotFound(t *testing.T) {
	voiceRig(t, okAllowance).Client.PostJSON("/voice?/nope", map[string]string{}).AssertNotFound()
}
