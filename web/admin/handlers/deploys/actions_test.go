// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package deploys

import (
	"encoding/json/v2"
	"net/url"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type echoed struct {
	Kind string `json:"kind"`
	PRs  []int  `json:"prs"`
}

func formEcho(r *web.Request) *web.Response {
	form, err := readDeployForm(r)
	if err != nil {
		return web.Fail(err)
	}
	form = form.trimmed()
	prs, refusal := prsOf(form)
	if refusal != nil {
		return web.Text("refused").WithStatus(400)
	}
	return web.JSON(echoed{Kind: form.Kind, PRs: prs})
}

func TestDeployFormReadsPrFields(t *testing.T) {
	cases := []struct {
		name string
		form url.Values
		want echoed
	}{
		{"repeated", url.Values{"kind": {" release "}, "pr": {"12", "34", " "}}, echoed{Kind: "release", PRs: []int{12, 34}}},
		{"single", url.Values{"pr": {"7"}}, echoed{PRs: []int{7}}},
		{"none", url.Values{"kind": {"release"}}, echoed{Kind: "release", PRs: []int{}}},
	}
	client := laraveltest.New(t, laravel.Options{Routes: laravel.Routes{
		API: func(r *routing.Router, _ *config.Config) { r.Post("/deploys", formEcho) },
	}})
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got echoed
			body := client.Post("/api/deploys", c.form).AssertOK().Body
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatalf("body %s: %v", body, err)
			}
			if got.Kind != c.want.Kind || !slices.Equal(got.PRs, c.want.PRs) {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
		})
	}
}
