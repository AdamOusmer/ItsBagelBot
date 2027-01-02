// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package govee_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

type rig struct {
	*tests.Rig
	patch   string
	rewards string
}

func newRig(t *testing.T, stored, afterDelete string) rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	modules, rewards := g.Svc.Config.Subjects.Modules, g.Svc.Config.Subjects.OutgressRPC+".channelpoints"
	g.AnswerFunc(t, modules+".list", func([]byte) string {
		bindings := stored
		if len(g.Seen(rewards+".delete")) > 0 {
			bindings = afterDelete
		}
		return `{"modules":[{"name":"govee","is_enabled":true,"revision":4,"configs":{"bindings":` + bindings + `,"groups":[]}}]}`
	})
	g.Answer(t, modules+".patch", `{"modules":[]}`)
	return rig{Rig: g, patch: modules + ".patch", rewards: rewards}
}

func (g rig) savedRewards(t *testing.T) [][]string {
	t.Helper()
	var saves [][]string
	for _, body := range g.Seen(g.patch) {
		var request struct {
			Configs struct {
				Bindings []services.GoveeBinding `json:"bindings"`
			} `json:"configs"`
		}
		require.NoError(t, codec.UnmarshalFromString(body, &request))
		rewards := []string{}
		for _, light := range request.Configs.Bindings {
			rewards = append(rewards, light.RewardID)
		}
		saves = append(saves, rewards)
	}
	return saves
}

func TestAKeyGoveeRefusesLeavesTheSavedKeyInPlace(t *testing.T) {
	const (
		accepted   = `{"devices":[]}`
		refused    = `{"devices":null,"error":"Govee did not accept this API key","key_rejected":true}`
		unanswered = `{"devices":null,"error":"device lookup failed"}`
	)
	for _, c := range []struct {
		name   string
		check  string
		save   string
		status int
		reply  map[string]any
		saves  int
	}{
		{"accepted", accepted, `{}`, 200, map[string]any{"ok": true}, 1},
		{"refused", refused, `{}`, 400, map[string]any{"ok": false, "code": services.KeyInvalid}, 0},
		{"Govee does not answer", unanswered, `{}`, 200, map[string]any{"ok": true, "code": services.KeyUnchecked}, 1},
		{"not checked and not saved", unanswered, `{"error":"storage refused"}`, 400, map[string]any{"ok": false, "error": "storage refused"}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, `[]`, `[]`)
			devices, keys := g.Svc.Config.Subjects.Gossip+".govee.devices", g.Svc.Config.Subjects.GoveeKey
			g.Answer(t, devices, c.check)
			g.Answer(t, keys+".set", c.save)
			g.Answer(t, keys+".clear", `{}`)

			g.Client.PostJSON("/govee?/saveKey", map[string]any{"key": " typed-key "}).AssertStatus(c.status).AssertExactJSON(c.reply)

			require.JSONEq(t, `{"account":"","channel_id":"`+g.UID+`","govee_key":"typed-key","fresh":true}`, strings.Join(g.Seen(devices), ","))
			require.Len(t, g.Seen(keys+".set"), c.saves)
			require.Empty(t, g.Seen(keys+".clear"))
		})
	}
}

func TestSavingARemovedLinkDoesNotLinkItAgain(t *testing.T) {
	for _, c := range []struct {
		name   string
		action string
		target map[string]any
	}{
		{"a light", "saveReward", map[string]any{"device": "lamp", "sku": "H1", "deviceName": "Lamp"}},
		{"a light group", "saveGroup", map[string]any{"name": "Desk", "lights": `[{"device":"lamp","sku":"H1"},{"device":"strip","sku":"H2"}]`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, `[]`, `[]`)
			g.Answer(t, g.rewards+".create", `{"reward":{"id":"created","title":"Color","cost":5}}`)
			form := map[string]any{"reward_id": "gone", "title": "Color", "cost": "5"}
			maps.Copy(form, c.target)

			g.Client.PostJSON("/govee?/"+c.action, form).AssertStatus(400).AssertJSONPath("code", "not_found")

			require.Empty(t, g.Seen(g.rewards+".create"))
			require.Empty(t, g.Seen(g.patch))
		})
	}
}

func TestDeletingALightRewardRemovesOnlyTheShownReward(t *testing.T) {
	const (
		unset = `[{"device":"lamp","sku":"H1"}]`
		blue  = `[{"device":"lamp","sku":"H1","rewardId":"blue"}]`
		red   = `[{"device":"lamp","sku":"H1","rewardId":"red"}]`
	)
	deleted, changed := map[string]any{"ok": true}, map[string]any{"ok": false, "code": "not_found"}
	for _, c := range []struct {
		name        string
		stored      string
		afterDelete string
		form        map[string]any
		status      int
		reply       map[string]any
		deletes     int
		saves       [][]string
	}{
		{"the shown reward", blue, blue, map[string]any{"device": "lamp", "reward_id": "blue"}, 200, deleted, 1, [][]string{{}}},
		{"a light linked again since", blue, blue, map[string]any{"device": "lamp", "reward_id": "red"}, 400, changed, 0, nil},
		{"a light linked since it showed no reward", blue, blue, map[string]any{"device": "lamp", "reward_id": ""}, 400, changed, 0, nil},
		{"a light that still has no reward", unset, unset, map[string]any{"device": "lamp", "reward_id": ""}, 200, deleted, 0, [][]string{{}}},
		{"a light linked again during the delete", blue, red, map[string]any{"device": "lamp", "reward_id": "blue"}, 200, deleted, 1, [][]string{{"red"}}},
		{"a page that names no reward", blue, blue, map[string]any{"device": "lamp"}, 200, deleted, 1, [][]string{{}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, c.stored, c.afterDelete)
			g.Answer(t, g.rewards+".delete", `{}`)

			g.Client.PostJSON("/govee?/deleteReward", c.form).AssertStatus(c.status).AssertJSON(c.reply)

			require.Len(t, g.Seen(g.rewards+".delete"), c.deletes)
			require.Equal(t, c.saves, g.savedRewards(t))
		})
	}
}
