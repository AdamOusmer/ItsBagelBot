// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
	"go.laravel.com/httpclienttest"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	nightbotAccess   = "access:token"
	nightbotCallback = "/settings/import/nightbot/callback"
)

func serveNightbot(t *testing.T) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+nightbotAccess {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"commands":[{"name":"!hi","message":"yo"}]}`)
	}))
	t.Cleanup(server.Close)
	transport := http.DefaultTransport.(*http.Transport)
	transport.DialTLSContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, network, server.Listener.Addr().String())
	}
	t.Cleanup(func() { transport.DialTLSContext = nil })
}

func nightbotRig(t *testing.T) (*tests.Rig, session.Session) {
	t.Helper()
	var next session.Session
	g := tests.NewRig(t, func(s *session.Session) {
		next = *s
		next.UserID = consoletest.UniqueID()
		next.SID = "sid-" + next.UserID
	})
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Svc.Config.Nightbot = services.NightbotApp{ClientID: "client", ClientSecret: "secret", RedirectURI: "https://dashboard.test" + nightbotCallback}
	httpclienttest.New(g.Client).Respond("api.nightbot.tv/oauth2/token", httpclienttest.JSON(map[string]string{"access_token": nightbotAccess}))
	serveNightbot(t)
	return g, next
}

func TestNightbotConnectionBelongsToTheAccountThatMadeIt(t *testing.T) {
	const wizard = "/settings/import?source=nightbot"
	cases := []struct {
		name         string
		switchBefore string
		redirect     string
		connected    bool
		preview      int
	}{
		{"the account that connected imports", "", wizard, true, http.StatusOK},
		{"an account that signs in afterwards connects its own", "import", wizard, false, http.StatusBadRequest},
		{"an account that signs in before approval starts again", "callback", wizard + "&e=nb_oauth", false, http.StatusBadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, next := nightbotRig(t)
			authorize, err := url.Parse(g.Client.Get("/settings/import/nightbot/connect").Header.Get("Location"))
			require.NoError(t, err)
			if c.switchBefore == "callback" {
				g.Client.WithSession(map[string]any{session.Key: next})
			}
			approved := url.Values{"code": {"code"}, "state": {authorize.Query().Get("state")}}
			g.Client.Get(nightbotCallback + "?" + approved.Encode()).AssertRedirect(c.redirect)
			if c.switchBefore == "import" {
				g.Client.WithSession(map[string]any{session.Key: next})
			}
			g.Client.Get("/settings/import").AssertProp("connected.nightbot", c.connected)
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/settings/import")
			client.Post("/settings/import?/preview", importForm("nightbot", "")).AssertStatus(c.preview)
		})
	}
}

func TestNightbotConnectionWithoutAnAccountIsNotConnected(t *testing.T) {
	g, _ := nightbotRig(t)
	g.Client.WithCookie("nb_import_token", nightbotAccess).Get("/settings/import").AssertProp("connected.nightbot", false)
}
