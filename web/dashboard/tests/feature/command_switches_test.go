// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/dashboard/tests"
)

func TestCommandSwitchesKeepLaterChanges(t *testing.T) {
	pages := []struct{ module, mine, other string }{
		{"loyalty", "freeze", "points"},
		{"quotes", "addquote", "quote"},
		{"songqueue", "remove", "sr"},
	}
	cases := []struct {
		name   string
		stored string
		form   map[string]string
		want   string
	}{
		{"another command switched off later stays off", "other", map[string]string{"before": "", "disabledTriggers": "mine"}, "mine,other"},
		{"another command switched on later stays on", "", map[string]string{"before": "other", "disabledTriggers": "mine,other"}, "mine"},
		{"a command comes back on by itself", "mine,other", map[string]string{"before": "mine", "disabledTriggers": ""}, "other"},
		{"an older page saves its full list", "mine", map[string]string{"disabledTriggers": "bogus, !other "}, "other"},
	}
	for _, page := range pages {
		named := strings.NewReplacer("mine", page.mine, "other", page.other)
		for _, c := range cases {
			t.Run(page.module+" "+c.name, func(t *testing.T) {
				g := tests.NewRig(t, nil)
				g.AnswerState(t, `{"status":"paid","active":true}`)
				modules := g.Svc.Config.Subjects.Modules
				g.Answer(t, modules+".list", `{"modules":[{"name":"`+page.module+`","is_enabled":true,"revision":4,"configs":{"disabledTriggers":"`+named.Replace(c.stored)+`"}}]}`)
				g.Answer(t, modules+".patch", `{}`)
				form := map[string]string{}
				for field, value := range c.form {
					form[field] = named.Replace(value)
				}
				want := named.Replace(c.want)

				g.Client.PostJSON("/"+page.module+"?/triggers", form).AssertOK().AssertJSONPath("disabledTriggers", want)

				sent := g.Seen(modules + ".patch")
				require.Len(t, sent, 1)
				var patch modulesrpc.DashboardRequest
				require.NoError(t, codec.Unmarshal([]byte(sent[0]), &patch))
				require.Equal(t, modulesrpc.DashboardRequest{
					UserID: g.UID, Name: page.module, IsEnabled: true, ExpectedRev: new(4),
					Configs: codec.RawMessage(`{"disabledTriggers":"` + want + `"}`),
				}, patch)
			})
		}
	}
}
