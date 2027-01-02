// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings_test

import (
	"bytes"
	"net/url"
	"testing"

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

func TestImportIgnoresRetiredModule(t *testing.T) {
	const mixed = `{"timers":[{"message":"tick","interval_seconds":600}],"automod":{"block":["spam"],"allow":["hello"]}}`
	for _, status := range []string{"free", "paid", "vip"} {
		t.Run(status, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"`+status+`","active":true}`)
			subjects := g.Svc.Config.Subjects
			g.Answer(t, subjects.Modules+".list", `{"modules":[]}`)
			g.Answer(t, subjects.Modules+".patch", `{"modules":[]}`)
			g.Answer(t, subjects.Projector+".modules.replace", `{}`)
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/settings/import")
			preview := client.Post("/settings/import?/preview", importForm(string(importer.SourceStreamElements), mixed)).AssertOK()
			var body struct {
				Preview struct {
					Manifest map[string]any `json:"manifest"`
				} `json:"preview"`
			}
			require.NoError(t, codec.Unmarshal([]byte(preview.Body), &body))
			require.Contains(t, body.Preview.Manifest, "timers")
			require.NotContains(t, body.Preview.Manifest, "automod")

			client.Post("/settings/import?/commit", importForm("", mixed)).AssertOK()
			var patched []string
			for _, raw := range g.Seen(subjects.Modules + ".patch") {
				var module modulesrpc.DashboardRequest
				require.NoError(t, codec.Unmarshal([]byte(raw), &module))
				patched = append(patched, module.Name)
			}
			require.Equal(t, []string{"timers"}, patched)
		})
	}
}

const oneCommand = `{"commands":[{"name":"hi","responses":["yo"]}]}`

var importCases = []importCase{
	{"preview: undecodable file is refused", "preview", url.Values{"source": {"streamlabs_desktop"}}, []byte("not a sqlite database"), 422},
	{"preview: file over 20 MB is refused", "preview", url.Values{"source": {"streamlabs_desktop"}}, bytes.Repeat([]byte{1}, 20<<20+1), 400},
	{"preview: manifest over 8 MB is refused", "preview", importForm("streamelements", string(bytes.Repeat([]byte{' '}, 8<<20+1))), nil, 400},
	{"preview: broken manifest is refused", "preview", importForm("streamelements", "{broken"), nil, 400},
	{"preview: null manifest is refused", "preview", importForm("streamelements", "null"), nil, 400},
	{"preview: manifest passes through", "preview", importForm("streamelements", `{"commands":[]}`), nil, 200},
	{"commit: missing manifest is refused", "commit", url.Values{"source": {"streamelements"}}, nil, 400},
	{"commit: broken manifest is refused", "commit", importForm("streamelements", "{broken"), nil, 400},
	{"commit: unavailable command names fail their rows", "commit", importForm("", oneCommand), nil, 200},
	{"commit: unreachable commands service is a 502", "commit", url.Values{"manifest": {oneCommand}, "overwrite": {"on"}}, nil, 502},
	{"commit: empty selection succeeds", "commit", importForm("streamelements", `{}`), nil, 200},
}

func TestImportActionStatuses(t *testing.T) {
	for _, c := range importCases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			g.Answer(t, g.Svc.Config.Subjects.Modules+".automation.list", "{}")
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
