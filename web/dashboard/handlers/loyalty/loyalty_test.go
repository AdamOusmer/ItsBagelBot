// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loyalty_test

import (
	"encoding/json"
	"maps"
	"net/url"
	"reflect"
	"strings"
	"testing"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const roundID = "32ff6551-4646-4fb4-bf55-02268d943b1a"

type rig struct {
	*tests.Rig
	t *testing.T
}

func newRig(t *testing.T) rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	return rig{Rig: g, t: t}
}

func (g rig) answer(subject, reply string) string {
	g.Answer(g.t, subject, reply)
	return subject
}

func (g rig) modules(rows string) {
	g.answer(g.Svc.Config.Subjects.Projector+".modules.get", `{"modules":`+rows+`}`)
	g.answer(g.Svc.Config.Subjects.Modules+".list", `{"modules":`+rows+`}`)
}

func (g rig) only(subject string, into any) bool {
	g.t.Helper()
	seen := g.Seen(subject)
	if len(seen) == 0 {
		return false
	}
	if len(seen) > 1 || json.Unmarshal([]byte(seen[0]), into) != nil {
		g.t.Fatalf("%s requests = %v, want one", subject, seen)
	}
	return true
}

func (g rig) configsOf(subject string) map[string]any {
	g.t.Helper()
	var request modulesrpc.DashboardRequest
	if !g.only(subject, &request) {
		return nil
	}
	configs := map[string]any{}
	if err := json.Unmarshal(request.Configs, &configs); err != nil {
		g.t.Fatal(err)
	}
	return configs
}

func (g rig) copyOf(key string) string {
	return g.Svc.Catalog.Translate(kit.DefaultLocale, "giveaways."+key, nil)
}

func TestFreezeTakesWholeMinutesWithinTheCap(t *testing.T) {
	cases := map[string]bool{"": false, "0": false, "1.5": false, "31": false, "abc": false, "1": true, "30": true}
	for raw, accepted := range cases {
		g := newRig(t)
		subject := g.answer(g.Svc.Config.Subjects.Loyalty+"."+loyaltyrpc.VerbFreezeSet, `{}`)
		res := g.Client.PostJSON("/loyalty?/freeze", map[string]any{"minutes": raw})
		sent := g.only(subject, &map[string]any{})
		if sent != accepted || (res.Status == 400) == accepted {
			t.Errorf("minutes %q: sent=%v status=%d, want sent=%v", raw, sent, res.Status, accepted)
		}
	}
}

func TestSaveNormalizesTheLoyaltyConfig(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want map[string]any
	}{
		{"not json", "{", nil},
		{"clamps rates and permissions", `{"pointsName":"  bagels  ","subPoints":5000000,"resubPoints":-4,"giftSubPoints":"12",` +
			`"modSetPoints":-3,"viewerTransfers":7,"watchSubBonus":true,"watchTier1Percent":50,"watchTier2Percent":5000,"watchTier3Percent":0}`,
			map[string]any{"pointsName": "bagels", "subPoints": 1e6, "resubPoints": -1.0, "giftSubPoints": 12.0, "modSetPoints": -1.0,
				"viewerTransfers": 0.0, "watchSubBonus": true, "watchTier1Percent": 100.0, "watchTier2Percent": 1000.0, "watchTier3Percent": 0.0}},
		{"name cut at 32", `{"pointsName":"` + strings.Repeat("a", 40) + `"}`, map[string]any{"pointsName": strings.Repeat("a", 32)}},
		{"an unchanged form writes nothing", `[]`, map[string]any{}},
		{"only known fields are kept", `{"disabledTriggers":"points","modAdjustPoints":-1}`, map[string]any{"modAdjustPoints": -1.0}},
		{"null is refused", "null", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			g.modules(`[]`)
			subject := g.answer(g.Svc.Config.Subjects.Modules+".patch", `{}`)
			g.Client.PostJSON("/loyalty?/save", map[string]any{"changes": c.raw})
			if saved := g.configsOf(subject); !reflect.DeepEqual(saved, c.want) {
				t.Fatalf("saved %v, want %v", saved, c.want)
			}
		})
	}
}

func TestLoyaltyWritesKeepFieldsOutsideTheirChange(t *testing.T) {
	stored := `[{"name":"loyalty","is_enabled":true,"revision":7,"configs":{"pointsName":"old","viewerTransfers":-1,"disabledTriggers":"points"}}]`
	cases := []struct {
		name        string
		action      string
		fields      map[string]any
		wantEnabled bool
		wantRev     *int
		wantConfigs string
	}{
		{"toggle writes only the flag", "toggle", map[string]any{"is_enabled": "false"}, false, nil, `{}`},
		{"save writes only the changed fields", "save", map[string]any{"changes": `{"pointsName":"new"}`}, true, new(7), `{"pointsName":"new"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			g.modules(stored)
			subject := g.answer(g.Svc.Config.Subjects.Modules+".patch", `{}`)
			g.Client.PostJSON("/loyalty?/"+c.action, c.fields)
			var sent modulesrpc.DashboardRequest
			if !g.only(subject, &sent) {
				t.Fatal("no patch sent")
			}
			got := [3]any{sent.IsEnabled, reflect.DeepEqual(sent.ExpectedRev, c.wantRev), string(sent.Configs)}
			if got != [3]any{c.wantEnabled, true, c.wantConfigs} {
				t.Fatalf("sent %+v configs %s", sent, sent.Configs)
			}
		})
	}
}

func TestLoyaltySaveRefusesAStaleRevision(t *testing.T) {
	g := newRig(t)
	g.modules(`[{"name":"loyalty","is_enabled":true,"revision":3}]`)
	g.answer(g.Svc.Config.Subjects.Modules+".patch", `{"conflict":true,"rev":4}`)
	g.Client.PostJSON("/loyalty?/save", map[string]any{"changes": `{"pointsName":"new"}`}).AssertStatus(409)
	subjects := g.Svc.Config.Subjects
	if len(g.Seen(subjects.Modules+".list")) != 1 || len(g.Seen(subjects.Projector+".modules.get")) != 0 {
		t.Fatal("a config-only write must preserve the primary flag without reading a projection")
	}
}

func TestLoyaltySaveKeepsANewerValueOfTheSameField(t *testing.T) {
	for _, c := range []struct {
		name   string
		before string
		status int
	}{
		{"the field is as it was opened", `{"subPoints":20}`, 200},
		{"the field was saved since", `{"subPoints":10}`, 409},
		{"a field that was never stored", `{"subPoints":20,"resubPoints":0}`, 200},
		{"a page without the opened values", ``, 200},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			g.modules(`[{"name":"loyalty","is_enabled":true,"revision":3,"configs":{"subPoints":"20","pointsName":"newer"}}]`)
			subject := g.answer(g.Svc.Config.Subjects.Modules+".patch", `{}`)
			g.Client.PostJSON("/loyalty?/save", map[string]any{"changes": `{"subPoints":70,"resubPoints":5}`, "before": c.before}).AssertStatus(c.status)
			if sent := len(g.Seen(subject)); sent != map[int]int{200: 1, 409: 0}[c.status] {
				t.Fatalf("patches sent = %d with status %d", sent, c.status)
			}
		})
	}
}

func TestLoyaltyPageNormalizesRaffleMidCount(t *testing.T) {
	g := newRig(t)
	g.modules(`[{"name":"loyalty","is_enabled":true},{"name":"raffle","is_enabled":true,"revision":4,"configs":{"bareRaffle":"split","midCountEnabled":false}}]`)
	type game struct {
		ID       string            `json:"id"`
		Enabled  bool              `json:"enabled"`
		Config   map[string]string `json:"config"`
		Revision int               `json:"revision"`
	}
	want := game{ID: "raffle", Enabled: true, Revision: 4, Config: map[string]string{"bareRaffle": "split", "midCountEnabled": "off"}}
	for _, got := range g.Client.Get("/loyalty").Prop[[]game]("games") {
		if got.ID == want.ID && !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
		if got.ID == want.ID {
			return
		}
	}
	t.Fatal("raffle is not a loyalty game")
}

func TestDrawActionsReadTheirInput(t *testing.T) {
	delivered := false
	cases := []struct {
		name   string
		action string
		fields map[string]any
		want   drawrpc.GiveawayRequest
	}{
		{"start", "start", map[string]any{"preset": "Regulars", "prize": "A game", "winners": "3", "window_seconds": "90"},
			drawrpc.GiveawayRequest{Preset: "regulars", Prize: "A game", Winners: 3, WindowSeconds: 90}},
		{"start over the winner cap", "start", map[string]any{"winners": "101"}, drawrpc.GiveawayRequest{}},
		{"close", "close", map[string]any{"round_id": roundID}, drawrpc.GiveawayRequest{RoundID: roundID}},
		{"close with a bad round", "close", map[string]any{"round_id": "bad"}, drawrpc.GiveawayRequest{}},
		{"reroll slot 0", "reroll", map[string]any{"round_id": roundID, "slot": "0"}, drawrpc.GiveawayRequest{RoundID: roundID}},
		{"skip needs slot 1", "skip", map[string]any{"round_id": roundID, "slot": "0"}, drawrpc.GiveawayRequest{}},
		{"skip slot 4", "skip", map[string]any{"round_id": roundID, "slot": "4"}, drawrpc.GiveawayRequest{RoundID: roundID, Slot: 4}},
		{"deliver garbage", "deliver", map[string]any{"round_id": roundID, "slot": "1", "delivered": "nah"}, drawrpc.GiveawayRequest{}},
		{"deliver false", "deliver", map[string]any{"round_id": roundID, "slot": "1", "delivered": "false"},
			drawrpc.GiveawayRequest{RoundID: roundID, Slot: 1, Delivered: &delivered}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			subject := g.answer(drawrpc.GiveawayPrefix+".>", `{"done":true}`)
			g.Client.PostJSON("/giveaways?/"+c.action, c.fields)
			var sent drawrpc.GiveawayRequest
			if g.only(subject, &sent) {
				sent.UserID, sent.Source, sent.ActorID = "", "", ""
			}
			if !reflect.DeepEqual(sent, c.want) {
				t.Fatalf("sent %+v, want %+v", sent, c.want)
			}
		})
	}
}

const refused = "refused"

func patched(saved map[string]any, key string) any {
	if saved == nil {
		return refused
	}
	return saved[key]
}

func TestGiveawaySettingsSaveOnlyValidPatches(t *testing.T) {
	rules := `{"min_watch_seconds":7200,"sub_luck_percent":200,"skip_winners_days":3}`
	preset := func(name string) string {
		return `{"name":"` + name + `","rules":` + rules + `,"freezeWhileOpen":false}`
	}
	cases := []struct {
		name   string
		action string
		fields map[string]any
		key    string
		want   any
	}{
		{"claim off", "saveSettings", map[string]any{"key": "claimSeconds", "value": "0"}, "claimSeconds", 0.0},
		{"claim 120", "saveSettings", map[string]any{"key": "claimSeconds", "value": "120"}, "claimSeconds", 120.0},
		{"claim default", "saveSettings", map[string]any{"key": "claimSeconds", "value": ""}, "claimSeconds", 120.0},
		{"claim too short", "saveSettings", map[string]any{"key": "claimSeconds", "value": "29"}, "claimSeconds", refused},
		{"claim too long", "saveSettings", map[string]any{"key": "claimSeconds", "value": "901"}, "claimSeconds", refused},
		{"preset saves", "savePresets", map[string]any{"presets": "[" + preset("Regulars") + "]", "default_preset": "Regulars"}, "defaultPreset", "regulars"},
		{"duplicate presets", "savePresets", map[string]any{"presets": "[" + preset("Regulars") + "," + preset("regulars") + "]", "default_preset": "Regulars"}, "defaultPreset", refused},
		{"default preset missing", "savePresets", map[string]any{"presets": "[" + preset("Regulars") + "]", "default_preset": "missing"}, "defaultPreset", refused},
		{"unknown rule", "savePresets", map[string]any{"presets": `[{"name":"a","rules":{"nope":1}}]`}, "defaultPreset", refused},
		{"triggers drop unknown and repeats", "saveTriggers", map[string]any{"disabledTriggers": "!TICKET, unknown, claim, ticket"}, "disabledTriggers", "claim,ticket"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			subject := g.answer(g.Svc.Config.Subjects.Modules+".patch", `{}`)
			body := map[string]any{"expected_rev": "0", "is_enabled": "on"}
			maps.Copy(body, c.fields)
			g.Client.PostJSON("/giveaways?/"+c.action, body)
			if got := patched(g.configsOf(subject), c.key); got != c.want {
				t.Fatalf("saved %s=%v, want %v", c.key, got, c.want)
			}
		})
	}
}

func TestGiveawaysPageReadsStoredToggles(t *testing.T) {
	g := newRig(t)
	g.modules(`[{"name":"giveaway","is_enabled":true,"configs":{"defaultPrize":"A game","refusalEnabled":false}}]`)
	fields := g.Client.Get("/giveaways").Prop[map[string]string]("config.fields")
	want := map[string]string{"defaultPrize": "A game", "refusalEnabled": "off", "winners": "1"}
	maps.DeleteFunc(fields, func(key, _ string) bool { _, kept := want[key]; return !kept })
	if !reflect.DeepEqual(fields, want) {
		t.Fatalf("fields %v, want %v", fields, want)
	}
}

func TestGiveawaySettingsReloadReadsOnlySettings(t *testing.T) {
	g := newRig(t)
	g.modules(`[{"name":"giveaway","is_enabled":true,"revision":5}]`)
	live := g.answer(drawrpc.GiveawayPrefix+"."+drawrpc.VerbGiveawayLive, `{"rounds":[]}`)
	recent := g.answer(g.Svc.Config.Subjects.Modules+modulesrpc.GiveawaySuffix+"."+modulesrpc.VerbGiveawayRecent, `{}`)
	visit := g.Client.WithHeader("X-Inertia", "true")
	version := visit.Get("/giveaways").Header.Get("X-Inertia-Version")
	before := len(g.Seen(live)) + len(g.Seen(recent))
	partial := visit.WithHeader("X-Inertia-Version", version).
		WithHeader("X-Inertia-Partial-Component", "Giveaways").
		WithHeader("X-Inertia-Partial-Data", "enabled,revision")
	body := partial.Get("/giveaways").AssertOK().Body
	if !strings.Contains(body, `"revision":5`) || len(g.Seen(live))+len(g.Seen(recent)) != before {
		t.Fatalf("settings reload body %s or read live and history", body)
	}
}

func TestRerollRefusalNamesTheRoundState(t *testing.T) {
	const gone = `{"error":"giveaway action no longer applies","code":"conflict"}`
	cases := []struct {
		name      string
		action    string
		verb      string
		reply     string
		rounds    string
		key       string
		readsLive bool
	}{
		{"round gone", "reroll", drawrpc.VerbGiveawayReroll, gone, `[]`, "slotsRoundEnded", true},
		{"named reason", "reroll", drawrpc.VerbGiveawayReroll, `{"error":"giveaway action no longer applies","code":"conflict","reason":"giveaway.extend.snapshot_expiry"}`, `[]`, "snapshotExpiry", false},
		{"other conflict", "reroll", drawrpc.VerbGiveawayReroll, `{"error":"stale","code":"conflict"}`, `[]`, "rerollUnavailable", false},
		{"stale start", "start", drawrpc.VerbGiveawayStart, `{"error":"stale","code":"conflict"}`, `[]`, "changed", false},
		{"busy raffle", "start", drawrpc.VerbGiveawayStart, `{"error":"busy","code":"conflict","reason":"giveaway.open.busy"}`, `[]`, "busyRaffle", false},
		{"reroll while settling", "reroll", drawrpc.VerbGiveawayReroll, gone, `[{"id":"` + roundID + `","phase":"settling"}]`, "rerollUnavailable", true},
		{"end while settling", "end", drawrpc.VerbGiveawayEndSlots, gone, `[{"id":"` + roundID + `","phase":"settling"}]`, "endSlotsUnavailable", true},
		{"skip while settling", "skip", drawrpc.VerbGiveawaySkipRule, gone, `[{"id":"` + roundID + `","phase":"settling"}]`, "skipUnavailable", true},
		{"reroll while open", "reroll", drawrpc.VerbGiveawayReroll, gone, `[{"id":"` + roundID + `","phase":"open"}]`, "slotsBeforeDraw", true},
		{"end while closing", "end", drawrpc.VerbGiveawayEndSlots, gone, `[{"id":"` + roundID + `","phase":"closing"}]`, "slotsDrawing", true},
		{"skip after the round ended", "skip", drawrpc.VerbGiveawaySkipRule, gone, `[]`, "slotsRoundEnded", true},
		{"extend past the snapshot", "extend", drawrpc.VerbGiveawayExtend, `{"error":"giveaway action no longer applies","code":"conflict","reason":"giveaway.extend.snapshot_expiry"}`, `[]`, "snapshotExpiry", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			g.answer(drawrpc.GiveawayPrefix+"."+c.verb, c.reply)
			live := g.answer(drawrpc.GiveawayPrefix+"."+drawrpc.VerbGiveawayLive, `{"rounds":`+c.rounds+`}`)
			res := g.Client.PostJSON("/giveaways?/"+c.action, map[string]any{"round_id": roundID, "slot": "1", "prize": "A game"}).AssertStatus(409)
			if !strings.Contains(res.Body, g.copyOf(c.key)) || g.only(live, &map[string]any{}) != c.readsLive {
				t.Fatalf("body %s, want copy %s with live read %v", res.Body, c.key, c.readsLive)
			}
		})
	}
}

func delegateRig(t *testing.T, sections ...string) rig {
	t.Helper()
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = sections })
	g.AnswerState(t, `{"status":"free","active":true}`)
	return rig{Rig: g, t: t}
}

func TestDelegatedDrawActionsUseTheBroadcasterAndTheActor(t *testing.T) {
	cases := []struct{ action, verb string }{
		{"start", drawrpc.VerbGiveawayStart}, {"close", drawrpc.VerbGiveawayClose}, {"extend", drawrpc.VerbGiveawayExtend},
		{"cancel", drawrpc.VerbGiveawayCancel}, {"reroll", drawrpc.VerbGiveawayReroll}, {"end", drawrpc.VerbGiveawayEndSlots},
		{"skip", drawrpc.VerbGiveawaySkipRule}, {"deliver", drawrpc.VerbGiveawayMarkDelivered},
	}
	for _, c := range cases {
		t.Run(c.action, func(t *testing.T) {
			g := delegateRig(t, "modules")
			subject := g.answer(drawrpc.GiveawayPrefix+"."+c.verb, `{"done":true}`)
			fields := map[string]any{"preset": "regulars", "prize": "A game", "winners": "3", "window_seconds": "90", "round_id": roundID, "slot": "4", "delivered": "false"}
			g.Client.PostJSON("/giveaways?/"+c.action, fields).AssertOK()
			var sent drawrpc.GiveawayRequest
			if !g.only(subject, &sent) {
				t.Fatalf("expected one request on %s", subject)
			}
			if [3]string{sent.UserID, sent.ActorID, sent.Source} != [3]string{g.OwnerID, g.UID, "dashboard"} {
				t.Fatalf("sent %+v, want broadcaster %s and actor %s", sent, g.OwnerID, g.UID)
			}
		})
	}
}

func TestDrawActionsRefuseBeforeTheRPC(t *testing.T) {
	cases := []struct {
		name     string
		sections []string
		redirect string
	}{
		{"delegate without the modules section", []string{"commands"}, "/commands"},
		{"delegate without sections", nil, "/delegate/exit"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := delegateRig(t, c.sections...)
			subject := g.answer(drawrpc.GiveawayPrefix+".>", `{"done":true}`)
			g.Client.PostJSON("/giveaways?/close", map[string]any{"round_id": roundID}).AssertRedirect(c.redirect)
			if g.only(subject, &map[string]any{}) {
				t.Fatalf("reached the service")
			}
		})
	}
	t.Run("signed out", func(t *testing.T) {
		client := tests.New(t).WithoutRedirects().WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Accept", "application/json")
		client.Post("/giveaways?/start", url.Values{}).AssertStatus(401)
	})
}

func TestBlockedPrizeRefusalIsForbiddenWithItsCopy(t *testing.T) {
	g := newRig(t)
	g.answer(drawrpc.GiveawayPrefix+"."+drawrpc.VerbGiveawayStart, `{"error":"refused","code":"forbidden","reason":"giveaway.prize_blocked"}`)
	res := g.Client.PostJSON("/giveaways?/start", map[string]any{"prize": "A game"}).AssertStatus(403)
	if !strings.Contains(res.Body, g.copyOf("prizeBlocked")) {
		t.Fatalf("body %s lacks the prize copy", res.Body)
	}
}

func TestGiveawayFormResultReachesThePage(t *testing.T) {
	g := newRig(t)
	client := g.Client.WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Referer", "/giveaways")
	client.Post("/giveaways?/start", url.Values{"winners": {"101"}}).AssertRedirect("/giveaways")
	res := client.Get("/giveaways").AssertInertia("Giveaways")
	got := res.Flash[forms.Result](forms.FlashKey)
	if got.Action != "start" || got.Status != 400 {
		t.Fatalf("flashed %+v, want the start refusal", got)
	}
	if got.Data["ok"] != false {
		t.Fatalf("flashed %+v, want ok=false", got)
	}
}

func TestWinnerHistoryPagesOnlyWholeSafeNumbers(t *testing.T) {
	cases := map[string]int{"": 0, "0": 0, "-3": 0, "2": 20, "abc": 0, "1.5": 0, "9007199254740991": 0}
	for raw, offset := range cases {
		g := newRig(t)
		g.modules(`[]`)
		subject := g.answer(g.Svc.Config.Subjects.Modules+modulesrpc.GiveawaySuffix+"."+modulesrpc.VerbGiveawayRecent, `{}`)
		g.Client.Get("/giveaways?winners=" + raw)
		var sent modulesrpc.GiveawayRequest
		if !g.only(subject, &sent) || sent.Offset != offset {
			t.Errorf("winners=%q offset = %d, want %d", raw, sent.Offset, offset)
		}
	}
}
