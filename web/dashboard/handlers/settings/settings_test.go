// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings_test

import (
	"encoding/json"
	"net/url"
	"slices"
	"testing"

	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/dashboard/tests"
)

func markReadIDs(g *tests.Rig) []string {
	var ids []string
	for _, body := range g.Seen(g.Svc.Config.Subjects.Notifications + ".mark_read") {
		var sent notificationsrpc.MarkReadRequest
		if err := json.Unmarshal([]byte(body), &sent); err == nil {
			ids = append(ids, sent.NotificationID)
		}
	}
	return ids
}

func TestMarkReadAcceptsWhatJSNumberAccepts(t *testing.T) {
	cases := []struct {
		name   string
		field  string
		value  string
		status int
		ids    []string
	}{
		{"decimal", "id", "42", 200, []string{"42"}},
		{"hex", "id", "0x10", 200, []string{"16"}},
		{"binary", "id", "0b11", 200, []string{"3"}},
		{"octal", "id", "0o7", 200, []string{"7"}},
		{"padded", "id", " 7 ", 200, []string{"7"}},
		{"zero", "id", "0", 400, nil},
		{"negative", "id", "-3", 400, nil},
		{"text", "id", "abc", 400, nil},
		{"hex float", "id", "0x1p4", 400, nil},
		{"separator", "id", "1_0", 400, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			g.Answer(t, g.Svc.Config.Subjects.Notifications+".mark_read", `{}`)
			client := g.Client.WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Referer", "/settings")
			client.Post("/settings?/markRead", url.Values{c.field: {c.value}}).AssertRedirect("/settings")
			res := client.Get("/settings")
			if got := res.Flash[forms.Result](forms.FlashKey); got.Status != c.status {
				t.Errorf("status = %d, want %d", got.Status, c.status)
			}
			if got := markReadIDs(g); !slices.Equal(got, c.ids) {
				t.Errorf("sent ids = %v, want %v", got, c.ids)
			}
		})
	}
}

func TestMarkAllReadSendsEveryPositiveId(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Answer(t, g.Svc.Config.Subjects.Notifications+".mark_read", `{}`)
	client := g.Client.WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Referer", "/settings")
	client.Post("/settings?/markAllRead", url.Values{"ids": {"1,0x10,abc,-2,,5"}})
	if got := markReadIDs(g); !slices.Equal(got, []string{"1", "16", "5"}) {
		t.Errorf("sent ids = %v, want [1 16 5]", got)
	}
}

func TestDelegateLinkSavesSendThePickedSections(t *testing.T) {
	for action, verb := range map[string]string{"create": ".create", "updateSections": ".update"} {
		t.Run(action, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			subject := g.Svc.Config.Subjects.Delegation + verb
			g.Answer(t, subject, `{"ok":true,"token":"tok"}`)
			client := g.Client.WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Referer", "/settings")
			client.Post("/settings?/"+action, url.Values{"token": {"tok"}, "commands": {"on"}, "billing": {"on"}}).AssertRedirect("/settings")

			var sent usersrpc.CreateDelegationRequest
			for _, body := range g.Seen(subject) {
				if err := json.Unmarshal([]byte(body), &sent); err != nil {
					t.Fatal(err)
				}
			}
			if !slices.Equal(sent.Sections, []string{"commands", "billing"}) {
				t.Errorf("sent sections = %v, want [commands billing]", sent.Sections)
			}
		})
	}
}

func TestAGrantThatIsGoneIsReportedAsGone(t *testing.T) {
	for action, verb := range map[string]string{"revoke": ".revoke", "updateSections": ".update"} {
		t.Run(action, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			g.Answer(t, g.Svc.Config.Subjects.Delegation+verb, `{"error":"not found","code":"not_found"}`)
			g.Client.PostJSON("/settings?/"+action, map[string]any{"token": "tok", "commands": "on"}).AssertStatus(404).
				AssertJSONPath("error", g.Svc.Catalog.Translate(kit.DefaultLocale, "settings.grantGone", nil))
		})
	}
}

func TestSettingsKeepsFailedReadsUnknown(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true,"session_replay":true}`)
	g.Answer(t, g.Svc.Config.Subjects.Delegation+".list", `{"grants":[]}`)
	g.Answer(t, g.Svc.Config.Subjects.Delegation+".access", `{"error":"down","code":"internal"}`)
	g.Client.Get("/settings").AssertOK().AssertInertia("Settings").
		AssertProp("given", []any{}).AssertProp("received", nil).AssertProp("sessionReplay.enabled", true)
}

func TestSettingsTellsWhetherASubscriptionIsStillRunning(t *testing.T) {
	cases := []struct {
		name    string
		state   string
		running bool
	}{
		{"a stored agreement", `{"status":"paid","active":true,"subscription_ref":"tbx-r-1"}`, true},
		{"a stored agreement on a free account", `{"status":"free","active":true,"subscription_ref":"tbx-r-1"}`, true},
		{"a pending cancellation", `{"status":"paid","active":true,"subscription_ref":"tbx-r-1","subscription_cancel_pending":true}`, false},
		{"no agreement", `{"status":"paid","active":true}`, false},
		{"an unreadable account", `{"error":"unavailable","code":"unavailable"}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, c.state)
			g.Client.Get("/settings").AssertOK().AssertInertia("Settings").AssertProp("subscriptionRunning", c.running)
		})
	}
}

func TestImportPreviewRefusals(t *testing.T) {
	t.Run("a delegate is refused", func(t *testing.T) {
		g := tests.NewDelegateRig(t, nil)
		g.AnswerState(t, `{"status":"free","active":true}`)
		client := g.Client.WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Referer", "/settings/import")
		client.Post("/settings/import?/preview", url.Values{"source": {"fossabot"}}).AssertRedirect("/delegate/exit")
	})
	cases := []struct {
		name   string
		form   url.Values
		status int
	}{
		{"a missing source is refused", url.Values{}, 400},
		{"an unknown source is refused", url.Values{"source": {"nope"}}, 400},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			client := g.Client.WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Referer", "/settings/import")
			client.Post("/settings/import?/preview", c.form).AssertRedirect("/settings/import")
			res := client.Get("/settings/import")
			if got := res.Flash[forms.Result](forms.FlashKey); got.Status != c.status || got.Data["step"] != "preview" {
				t.Errorf("result = %+v, want status %d on step preview", got, c.status)
			}
		})
	}
}

func TestImportPreviewIsRateLimitedPerUser(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	client := g.Client.WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Referer", "/settings/import")
	var last forms.Result
	for range 11 {
		client.Post("/settings/import?/preview", url.Values{}).AssertRedirect("/settings/import")
		last = client.Get("/settings/import").Flash[forms.Result](forms.FlashKey)
	}
	if last.Status != 429 || last.Data["code"] != "rate_limited" {
		t.Errorf("eleventh attempt = %+v, want 429 rate_limited", last)
	}
}
