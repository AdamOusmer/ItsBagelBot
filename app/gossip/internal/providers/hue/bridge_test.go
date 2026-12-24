// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue_test

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/provider"
	"ItsBagelBot/app/gossip/internal/providers/hue"
	"ItsBagelBot/app/gossip/internal/providertest"

	"github.com/stretchr/testify/assert"
)

const (
	clip      = "/route/clip/v2/resource/"
	deskID    = "11111111-1111-4111-8111-111111111111"
	shelfID   = "22222222-2222-4222-8222-222222222222"
	hallID    = "33333333-3333-4333-8333-333333333333"
	officeID  = "44444444-4444-4444-8444-444444444444"
	officeSet = "55555555-5555-4555-8555-555555555555"
	streamID  = "66666666-6666-4666-8666-666666666666"
	streamSet = "77777777-7777-4777-8777-777777777777"
	sunsetID  = "88888888-8888-4888-8888-888888888888"
	tokenOK   = `{"access_token":"access-2","refresh_token":"refresh-2","expires_in":604800}`
)

const (
	deskLight = `{"id":"` + deskID + `","owner":{"rid":"dev-desk","rtype":"device"},"metadata":{"name":"Desk"},
		"on":{"on":true},"dimming":{"brightness":40.5},"color":{"xy":{"x":0.3,"y":0.4},"gamut_type":"C"},
		"color_temperature":{"mirek":null,"mirek_schema":{"mirek_minimum":153,"mirek_maximum":500}}}`
	shelfLight = `{"id":"` + shelfID + `","owner":{"rid":"dev-shelf","rtype":"device"},"metadata":{"name":"Shelf"},
		"on":{"on":true},"dimming":{"brightness":80},"color_temperature":{"mirek":300,"mirek_schema":{"mirek_minimum":200,"mirek_maximum":454}}}`
	hallLight = `{"id":"` + hallID + `","owner":{"rid":"dev-hall","rtype":"device"},"metadata":{"name":"Hall"},"on":{"on":false},"dimming":{"brightness":10}}`
)

type endpoint string

func bridgeState() map[endpoint]string {
	return map[endpoint]string{
		"POST /v2/oauth2/token":   tokenOK,
		"PUT /route/api/0/config": `[{"success":{"/config/linkbutton":true}}]`,
		"POST /route/api":         `[{"success":{"username":"app-key-new"}}]`,
		"GET " + clip + "light":   `{"errors":[],"data":[` + deskLight + `,` + shelfLight + `,` + hallLight + `]}`,
		"GET " + clip + "room": `{"errors":[],"data":[{"id":"` + officeID + `","metadata":{"name":"Office"},
			"children":[{"rid":"dev-desk","rtype":"device"},{"rid":"dev-shelf","rtype":"device"}],"services":[{"rid":"` + officeSet + `","rtype":"grouped_light"}]},
			{"id":"empty","metadata":{"name":"Empty"},"children":[],"services":[]}]}`,
		"GET " + clip + "zone": `{"errors":[],"data":[{"id":"` + streamID + `","metadata":{"name":"Stream"},
			"children":[{"rid":"` + hallID + `","rtype":"light"}],"services":[{"rid":"` + streamSet + `","rtype":"grouped_light"}]}]}`,
		"GET " + clip + "scene": `{"errors":[],"data":[
			{"id":"` + sunsetID + `","metadata":{"name":"Sunset"},"group":{"rid":"` + officeID + `","rtype":"room"}},
			{"id":"99999999-9999-4999-8999-999999999999","metadata":{"name":"Hallway"},"group":{"rid":"` + streamID + `","rtype":"zone"}}]}`,
	}
}

type call struct {
	Route  string
	Bearer string
	Body   string
}

type bridge struct {
	t      testing.TB
	mu     sync.Mutex
	bodies map[endpoint]string
	status map[endpoint]int
	calls  []call
}

func newBridge(t testing.TB) *bridge {
	return &bridge{t: t, bodies: bridgeState(), status: map[endpoint]int{}}
}

func (b *bridge) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	assert.NoError(b.t, err)
	route := endpoint(r.Method + " " + r.URL.Path)
	if strings.HasPrefix(r.URL.Path, clip) {
		assert.Equal(b.t, "app-key", r.Header.Get("hue-application-key"))
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls = append(b.calls, call{Route: string(route), Bearer: strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), Body: string(body)})
	if status := b.status[route]; status != 0 {
		w.WriteHeader(status)
	}
	_, _ = io.WriteString(w, b.reply(route))
}

func (b *bridge) reply(route endpoint) string {
	if body, ok := b.bodies[route]; ok {
		return body
	}
	return `{"errors":[],"data":[]}`
}

func (b *bridge) answer(route endpoint, status int, body string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.status[route], b.bodies[route] = status, body
}

func (b *bridge) changes() []call {
	b.mu.Lock()
	defer b.mu.Unlock()
	var puts []call
	for _, c := range b.calls {
		if strings.HasPrefix(c.Route, "PUT "+clip) {
			puts = append(puts, call{Route: strings.TrimPrefix(c.Route, "PUT "+clip), Body: c.Body})
		}
	}
	slices.SortFunc(puts, func(x, y call) int { return strings.Compare(x.Route, y.Route) })
	return puts
}

func (b *bridge) count(route endpoint) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for _, c := range b.calls {
		if c.Route == string(route) {
			n++
		}
	}
	return n
}

type custody struct {
	mu          sync.Mutex
	credentials core.HueCredentials
	rotated     []string
	dead        []string
}

func connected() *custody {
	return &custody{credentials: core.HueCredentials{RefreshToken: "refresh-1", AppKey: "app-key"}}
}

func (c *custody) Credentials(context.Context, string) (core.HueCredentials, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.credentials, nil
}

func (c *custody) Rotate(_ context.Context, _, prev, next string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rotated = append(c.rotated, prev+">"+next)
	c.credentials.RefreshToken = next
	return nil
}

func (c *custody) MarkDead(_ context.Context, _, token string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dead = append(c.dead, token)
	return nil
}

func newHue(t testing.TB, b *bridge, keys *custody) (provider.Provider, *providertest.MemStore) {
	t.Helper()
	store := providertest.NewMemStore()
	deps := providertest.Deps(store)
	deps.HueKeys = keys
	return hue.New(hue.Config{BaseURL: providertest.Upstream(t, b), ClientID: "client", ClientSecret: "secret"}, deps), store
}
