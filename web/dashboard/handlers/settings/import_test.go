// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings_test

import (
	"bytes"
	"cmp"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/webtest"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/tests"
)

type importCase struct {
	name   string
	action string
	form   url.Values
	file   []byte
	status int
}

func importForm(source, manifest string) url.Values {
	return url.Values{"source": {source}, "manifest": {manifest}}
}

func assertAutoModExclusion(t *testing.T, diagnostics []importer.Diagnostic, premium bool) {
	t.Helper()
	warning := importer.WarnDiag(-1, importer.CodeAutomodPremiumExcluded, "AutoMod terms were excluded. Importing them requires Premium.")
	if premium {
		assert.NotContains(t, diagnostics, warning)
		return
	}
	assert.Contains(t, diagnostics, warning)
}

func TestImportAutoModRequiresPremium(t *testing.T) {
	const mixed = `{"timers":[{"message":"tick","interval_seconds":600}],"automod":{"block":["spam"],"allow":["hello"]}}`
	for _, tc := range []struct {
		status  string
		premium bool
	}{
		{"free", false},
		{"paid", true},
		{"vip", true},
	} {
		t.Run(tc.status, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"`+tc.status+`","active":true}`)
			subjects := g.Svc.Config.Subjects
			g.Answer(t, subjects.Modules+".list", `{"modules":[]}`)
			g.Answer(t, subjects.Modules+".patch", `{"modules":[]}`)
			g.Answer(t, subjects.Projector+".modules.replace", `{}`)
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/settings/import")
			preview := client.Post("/settings/import?/preview", importForm(string(importer.SourceStreamElements), mixed)).AssertOK()
			var body struct {
				Preview importer.PreviewResponse `json:"preview"`
			}
			require.NoError(t, codec.Unmarshal([]byte(preview.Body), &body))
			require.NotNil(t, body.Preview.Manifest)
			assert.Equal(t, tc.premium, body.Preview.Manifest.Automod != nil)
			assertAutoModExclusion(t, body.Preview.Diagnostics, tc.premium)

			commit := client.Post("/settings/import?/commit", importForm("", mixed)).AssertOK()
			var report struct {
				Commit importer.CommitResponse `json:"commit"`
			}
			require.NoError(t, codec.Unmarshal([]byte(commit.Body), &report))
			assertAutoModExclusion(t, report.Commit.Diagnostics, tc.premium)
			if !tc.premium {
				commit.AssertJSONPath("commit.failed.0.kind", "automod")
			}
			want := []string{"timers"}
			if tc.premium {
				want = append(want, "automod")
			}
			var patched []string
			for _, raw := range g.Seen(subjects.Modules + ".patch") {
				var module modulesrpc.DashboardRequest
				require.NoError(t, codec.Unmarshal([]byte(raw), &module))
				patched = append(patched, module.Name)
			}
			require.Equal(t, want, patched)
		})
	}
}

var importCases = []importCase{
	{"preview: free account cannot import only AutoMod", "preview", importForm(string(importer.SourceStreamElements), `{"automod":{"allow":["hello"]}}`), nil, 403},
	{"commit: free account cannot enable AutoMod", "commit", importForm("", `{"automod":{"allow":["hello"]}}`), nil, 403},
	{"preview: undecodable file is refused", "preview", url.Values{"source": {"streamlabs_desktop"}}, []byte("not a sqlite database"), 422},
	{"preview: file over 20 MB is refused", "preview", url.Values{"source": {"streamlabs_desktop"}}, bytes.Repeat([]byte{1}, 20<<20+1), 400},
	{"preview: manifest over 8 MB is refused", "preview", importForm("streamelements", string(bytes.Repeat([]byte{' '}, 8<<20+1))), nil, 400},
	{"preview: broken manifest is refused", "preview", importForm("streamelements", "{broken"), nil, 400},
	{"preview: null manifest is refused", "preview", importForm("streamelements", "null"), nil, 400},
	{"preview: manifest passes through", "preview", importForm("streamelements", `{"commands":[]}`), nil, 200},
	{"commit: missing manifest is refused", "commit", url.Values{"source": {"streamelements"}}, nil, 400},
	{"commit: broken manifest is refused", "commit", importForm("streamelements", "{broken"), nil, 400},
	{"commit: unreachable commands service is a 502", "commit", importForm("streamelements", `{"commands":[{"name":"hi","responses":["yo"]}]}`), nil, 502},
	{"commit: empty selection succeeds", "commit", importForm("streamelements", `{}`), nil, 200},
}

func TestImportActionStatuses(t *testing.T) {
	for _, c := range importCases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/settings/import")
			path := "/settings/import?/" + c.action
			var res *webtest.Response
			if c.file != nil {
				res = client.Upload(path, c.form, webtest.File{Field: "file", Name: "Chatbot.db", Content: c.file})
			} else {
				res = client.Post(path, c.form)
			}
			if res.Status != c.status {
				t.Fatalf("status = %d, want %d (body %.200s)", res.Status, c.status, res.Body)
			}
			if c.status < 400 {
				return
			}
			var body map[string]any
			if err := codec.Unmarshal([]byte(res.Body), &body); err != nil || body["step"] != c.action {
				t.Errorf("body = %.200s, want JSON with step %q", res.Body, c.action)
			}
		})
	}
}

func TestImportCallbackOnlyConsumesTheCurrentOwnersChallenge(t *testing.T) {
	const provider = string(importer.SourceNightbot)
	const callback = "/settings/import/" + provider + "/callback?error=access_denied&state=challenge"
	const failed = "/settings/import?source=" + provider + "&e=nb_oauth"
	const welcome = "/welcome?import=1&source=" + provider + "&e=nb_oauth"
	for _, tc := range []struct {
		name, token, target string
		delegate            bool
	}{
		{"stale", "earlier", failed, false},
		{"other account", "challenge:other", failed, false},
		{"delegate without sections", "", "/delegate/exit", true},
		{"declined", "", welcome, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newRig := tests.NewRig
			if tc.delegate {
				newRig = tests.NewDelegateRig
			}
			g := newRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			token := cmp.Or(tc.token, "challenge:"+cmp.Or(g.OwnerID, g.UID))
			client := g.Client.WithCookie("nb_oauth_state", token).WithCookie("nb_import_return", "welcome")
			res := client.Get(callback).AssertRedirect(tc.target)
			if tc.target == welcome {
				res.AssertCookieExpired("nb_oauth_state").AssertCookieExpired("nb_import_return")
				return
			}
			res.AssertCookieMissing("nb_oauth_state").AssertCookieMissing("nb_import_return")
		})
	}
}
