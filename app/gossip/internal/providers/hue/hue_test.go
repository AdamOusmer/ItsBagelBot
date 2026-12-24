// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue_test

import (
	"net/http"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const refused = `{"errors":[{"description":"attribute (.color) cannot be written"}],"data":[]}`

func sunset() *gossiprpc.LightScene {
	return &gossiprpc.LightScene{ID: sunsetID, Name: "Sunset", Type: "scene", Instance: "recall", Value: codec.RawMessage(`"` + sunsetID + `"`)}
}

func target(kind, id string, req gossiprpc.Request) gossiprpc.Request {
	req.ChannelID, req.SKU, req.Device = "2", kind, id
	return req
}

func TestDevicesListRoomsZonesThenLights(t *testing.T) {
	b := newBridge(t)
	p, _ := newHue(t, b, connected())

	reply := providertest.Call[gossiprpc.LightDevicesReply](t, p, "devices", gossiprpc.Request{ChannelID: "2"})

	assert.Equal(t, gossiprpc.LightDevicesReply{Devices: []gossiprpc.LightDevice{
		{Device: officeSet, SKU: "room", Name: "Office", Power: true, Brightness: true, Color: true, KelvinMin: 2000, KelvinMax: 6535},
		{Device: streamSet, SKU: "zone", Name: "Stream", Power: true, Brightness: true},
		{Device: deskID, SKU: "light", Name: "Desk", Power: true, Brightness: true, Color: true, KelvinMin: 2000, KelvinMax: 6535},
		{Device: shelfID, SKU: "light", Name: "Shelf", Power: true, Brightness: true, KelvinMin: 2202, KelvinMax: 5000},
		{Device: hallID, SKU: "light", Name: "Hall", Power: true, Brightness: true},
	}}, reply)

	providertest.Call[gossiprpc.LightDevicesReply](t, p, "devices", gossiprpc.Request{ChannelID: "2"})
	assert.Equal(t, 1, b.count("GET "+clip+"light"), "a second read is served from the cache")
	providertest.Call[gossiprpc.LightDevicesReply](t, p, "devices", gossiprpc.Request{ChannelID: "2", Fresh: true})
	assert.Equal(t, 2, b.count("GET "+clip+"light"), "a fresh read goes to the bridge")
	assert.Equal(t, 1, b.count("POST /v2/oauth2/token"))
}

func TestScenesBelongToTheChosenRoom(t *testing.T) {
	for _, tc := range []struct {
		name, device string
		want         []gossiprpc.LightScene
	}{
		{"room", officeSet, []gossiprpc.LightScene{*sunset()}},
		{"single light", deskID, []gossiprpc.LightScene{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := newHue(t, newBridge(t), connected())
			reply := providertest.Call[gossiprpc.LightScenesReply](t, p, "scenes", gossiprpc.Request{ChannelID: "2", Device: tc.device})
			assert.Equal(t, tc.want, reply.Scenes)
			assert.Empty(t, reply.Error)
		})
	}
}

func TestControlSendsOneCommandPerLook(t *testing.T) {
	ok := gossiprpc.LightControlReply{OK: true}
	for _, tc := range []struct {
		name string
		req  gossiprpc.Request
		put  []call
		want gossiprpc.LightControlReply
	}{
		{"room colour", target("room", officeSet, gossiprpc.Request{ColorRGB: 0xFF0000}),
			[]call{{Route: "grouped_light/" + officeSet, Body: `{"on":{"on":true},"color":{"xy":{"x":0.6401,"y":0.33}}}`}}, ok},
		{"light warmth and brightness", target("light", deskID, gossiprpc.Request{Kelvin: 4000, Brightness: 70}),
			[]call{{Route: "light/" + deskID, Body: `{"on":{"on":true},"dimming":{"brightness":70},"color_temperature":{"mirek":250}}`}}, ok},
		{"warmth past the coldest Hue white", target("light", deskID, gossiprpc.Request{Kelvin: 9000}),
			[]call{{Route: "light/" + deskID, Body: `{"on":{"on":true},"color_temperature":{"mirek":153}}`}}, ok},
		{"power off", target("zone", streamSet, gossiprpc.Request{PowerOff: true}),
			[]call{{Route: "grouped_light/" + streamSet, Body: `{"on":{"on":false}}`}}, ok},
		{"black means off", target("light", deskID, gossiprpc.Request{ColorRGB: 0}),
			[]call{{Route: "light/" + deskID, Body: `{"on":{"on":false}}`}}, ok},
		{"last look", target("light", deskID, gossiprpc.Request{KeepLook: true}),
			[]call{{Route: "light/" + deskID, Body: `{"on":{"on":true}}`}}, ok},
		{"scene with brightness", target("room", officeSet, gossiprpc.Request{Scene: sunset(), Brightness: 55}),
			[]call{{Route: "scene/" + sunsetID, Body: `{"recall":{"action":"active","dimming":{"brightness":55}}}`}}, gossiprpc.LightControlReply{OK: true, SceneApplied: true}},
		{"path injection in the light id", target("light", "../../bridge", gossiprpc.Request{ColorRGB: 1}), nil,
			gossiprpc.LightControlReply{Error: "this light or scene is no longer on your Hue bridge"}},
		{"unknown kind", target("H6159", deskID, gossiprpc.Request{ColorRGB: 1}), nil,
			gossiprpc.LightControlReply{Error: "this light or scene is no longer on your Hue bridge"}},
		{"scene that is not a bridge id", target("room", officeSet, gossiprpc.Request{Scene: &gossiprpc.LightScene{Type: "scene", Instance: "recall", Value: codec.RawMessage(`"../x"`)}}), nil,
			gossiprpc.LightControlReply{Error: "invalid scene"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBridge(t)
			p, _ := newHue(t, b, connected())
			assert.Equal(t, tc.want, providertest.Call[gossiprpc.LightControlReply](t, p, "control", tc.req))
			assert.Equal(t, tc.put, b.changes())
		})
	}
}

func TestControlExplainsRefusals(t *testing.T) {
	warned := `{"errors":[{"description":"device (light) x is \"soft off\", command (.dimming) may not have effect"}],"data":[]}`
	offline := `{"errors":[{"description":"device (light) x has communication issues, command (on) may not have effect"}],"data":[]}`
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"warning only", 207, warned, ""},
		{"light offline", 207, offline, "could not reach your lights"},
		{"rejected in the body", 200, refused, "Hue rejected this command for your light: attribute (.color) cannot be written"},
		{"rejected by status", 400, refused, "Hue rejected this command for your light: attribute (.color) cannot be written"},
		{"bridge access removed", 403, `{}`, gossiprpc.HueReconnect},
		{"light removed", 404, `{}`, "this light or scene is no longer on your Hue bridge"},
		{"bridge busy", 429, `{}`, gossiprpc.LightsBusy},
		{"bridge down", 503, `{}`, "could not reach your lights"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBridge(t)
			b.answer("PUT "+clip+"light/"+deskID, tc.status, tc.body)
			p, _ := newHue(t, b, connected())
			reply := providertest.Call[gossiprpc.LightControlReply](t, p, "control", target("light", deskID, gossiprpc.Request{ColorRGB: 0xFF}))
			assert.Equal(t, gossiprpc.LightControlReply{OK: tc.want == "", Error: tc.want}, reply)
		})
	}
}

func TestFlashPutsEveryLightOfTheRoomBack(t *testing.T) {
	b := newBridge(t)
	p, store := newHue(t, b, connected())
	flash := target("room", officeSet, gossiprpc.Request{ColorRGB: 0x0000FF, HoldS: 5, HoldID: "flash"})
	require.Equal(t, gossiprpc.LightControlReply{OK: true}, providertest.Call[gossiprpc.LightControlReply](t, p, "control", flash))
	assert.Equal(t, 65*time.Second, store.Retention("hue:hold:2:"+officeSet))

	reply := providertest.Call[gossiprpc.LightRestoreReply](t, p, "restore", flash)

	assert.Equal(t, gossiprpc.LightRestoreReply{OK: true, Restored: 1}, reply)
	assert.Equal(t, []call{
		{Route: "grouped_light/" + officeSet, Body: `{"on":{"on":true},"color":{"xy":{"x":0.15,"y":0.06}}}`},
		{Route: "light/" + deskID, Body: `{"on":{"on":true},"dimming":{"brightness":40.5},"color":{"xy":{"x":0.3,"y":0.4}}}`},
		{Route: "light/" + shelfID, Body: `{"on":{"on":true},"dimming":{"brightness":80},"color_temperature":{"mirek":300}}`},
	}, b.changes())
}

func TestOnlyARefusedGrantIsRetired(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		dead   []string
		want   gossiprpc.LightDevicesReply
	}{
		{"refused grant", http.StatusBadRequest, `{"error":"invalid_grant"}`, []string{"refresh-1"}, gossiprpc.LightDevicesReply{Error: gossiprpc.HueReconnect, KeyRejected: true}},
		{"our app is misconfigured", http.StatusUnauthorized, `{"error":"invalid_client"}`, nil, gossiprpc.LightDevicesReply{Error: "could not reach your lights"}},
		{"Hue is down", http.StatusBadGateway, `{}`, nil, gossiprpc.LightDevicesReply{Error: "could not reach your lights"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, keys := newBridge(t), connected()
			b.answer("POST /v2/oauth2/token", tc.status, tc.body)
			p, _ := newHue(t, b, keys)
			assert.Equal(t, tc.want, providertest.Call[gossiprpc.LightDevicesReply](t, p, "devices", gossiprpc.Request{ChannelID: "2"}))
			assert.Equal(t, tc.dead, keys.dead)
		})
	}
}

func TestARejectedAccessTokenIsRefreshedOnTheNextCall(t *testing.T) {
	b, keys := newBridge(t), connected()
	p, _ := newHue(t, b, keys)
	look := target("light", deskID, gossiprpc.Request{ColorRGB: 0xFF})
	b.answer("PUT "+clip+"light/"+deskID, http.StatusUnauthorized, `{}`)
	assert.Equal(t, gossiprpc.LightControlReply{Error: "could not reach your lights"}, providertest.Call[gossiprpc.LightControlReply](t, p, "control", look))

	b.answer("PUT "+clip+"light/"+deskID, http.StatusOK, `{"errors":[],"data":[]}`)
	b.answer("POST /v2/oauth2/token", http.StatusOK, `{"access_token":"access-3","refresh_token":"refresh-3","expires_in":604800}`)
	assert.Equal(t, gossiprpc.LightControlReply{OK: true}, providertest.Call[gossiprpc.LightControlReply](t, p, "control", look))
	assert.Equal(t, []string{"refresh-1>refresh-2", "refresh-2>refresh-3"}, keys.rotated)
}

func TestExchangeRegistersTheBotOnTheBridge(t *testing.T) {
	signIn := gossiprpc.Request{ChannelID: "2", Code: "code-1"}
	for _, tc := range []struct {
		name   string
		route  endpoint
		body   string
		status int
		want   gossiprpc.HueExchangeReply
	}{
		{"connected", "", "", 0, gossiprpc.HueExchangeReply{RefreshToken: "refresh-2", AppKey: "app-key-new"}},
		{"code refused", "POST /v2/oauth2/token", `{"error":"invalid_grant"}`, 400, gossiprpc.HueExchangeReply{Error: gossiprpc.HueCodeSignIn}},
		{"no bridge on the account", "PUT /route/api/0/config", `{}`, 404, gossiprpc.HueExchangeReply{Error: gossiprpc.HueCodeBridge}},
		{"bridge refuses the app", "POST /route/api", `[{"error":{"description":"link button not pressed"}}]`, 200, gossiprpc.HueExchangeReply{Error: gossiprpc.HueCodeBridge}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBridge(t)
			if tc.route != "" {
				b.answer(tc.route, tc.status, tc.body)
			}
			p, _ := newHue(t, b, connected())
			assert.Equal(t, tc.want, providertest.Call[gossiprpc.HueExchangeReply](t, p, "exchange", signIn))
		})
	}
}

func TestMissingConnectionNeverReachesHue(t *testing.T) {
	b := newBridge(t)
	p, _ := newHue(t, b, &custody{})
	assert.Equal(t, gossiprpc.LightDevicesReply{Error: gossiprpc.HueNoAccount}, providertest.Call[gossiprpc.LightDevicesReply](t, p, "devices", gossiprpc.Request{ChannelID: "2"}))
	assert.Equal(t, gossiprpc.LightControlReply{Error: gossiprpc.HueNoAccount}, providertest.Call[gossiprpc.LightControlReply](t, p, "control", target("light", deskID, gossiprpc.Request{ColorRGB: 1})))
	assert.Empty(t, b.calls)
}
