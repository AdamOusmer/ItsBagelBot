// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loyalty

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"slices"
	"sync"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"go.uber.org/zap"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/lazyprop"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	winnersPerPage   = 20
	conflictFallback = "changed"
	failedFallback   = "actionFailed"
	moduleConflict   = "module revision changed"
	noLongerApplies  = "giveaway action no longer applies"
)

var refusalCopy = map[string]string{
	"giveaway.open.disabled":          "disabled",
	"giveaway.open.preset":            "invalidPreset",
	"giveaway.open.prize":             "prizeRequired",
	"giveaway.open.prize_length":      "prizeLength",
	"giveaway.prize_blocked":          "prizeBlocked",
	"giveaway.open.winners":           "invalidInput",
	"giveaway.open.window":            "invalidInput",
	"giveaway.open.loyalty_off":       "loyaltyOff",
	"giveaway.open.stalled":           "loyaltyStalled",
	"giveaway.open.busy":              "busyRaffle",
	"giveaway.extend.snapshot_expiry": "snapshotExpiry",
	"draw.open.busy_giveaway":         "busy",
	"draw.open.busy_raffle":           "busyRaffle",
}

var slotConflictCopy = map[services.DrawVerb]string{
	verbReroll:   "rerollUnavailable",
	verbEndSlots: "endSlotsUnavailable",
	verbSkipRule: "skipUnavailable",
}

var slotPhaseCopy = map[string]string{"open": "slotsBeforeDraw", "closing": "slotsDrawing"}

var drawActions = map[string]services.DrawVerb{
	"start": verbStart, "close": verbClose, "extend": verbExtend, "cancel": verbCancel,
	"reroll": verbReroll, "end": verbEndSlots, "skip": verbSkipRule, "deliver": verbDelivered,
}

var settingsKinds = []string{"settings", "presets", "toggle", "triggers"}

type giveawaySettingsView struct {
	Enabled          bool           `json:"enabled"`
	Revision         int            `json:"revision"`
	Config           giveawayConfig `json:"config"`
	DisabledTriggers string         `json:"disabledTriggers"`
	Degraded         bool           `json:"degraded"`
}

type winnerHistory struct {
	Page     int  `json:"page"`
	Winners  any  `json:"winners"`
	More     bool `json:"more"`
	Degraded bool `json:"degraded"`
}

func giveawaySettings(ctx context.Context, svc *services.Services, userID string) giveawaySettingsView {
	rows, err := svc.ListModulesForEditing(ctx, userID)
	if err != nil {
		svc.Log.Warn("giveaways settings unavailable", zap.Error(err))
		return giveawaySettingsView{Config: giveawayDefaults(), Degraded: true}
	}
	var view giveawaySettingsView
	var stored map[string]any
	if row := commands.ModuleRow(rows, catalog.ModGiveaway); row != nil {
		_ = json.Unmarshal(row.Configs, &stored)
		view.Enabled, view.Revision = row.IsEnabled, row.Revision
	}
	view.DisabledTriggers, _ = stored[catalog.DisabledTriggersKey].(string)
	view.Config = readGiveawayConfig(stored)
	return view
}

type operation struct {
	r       *web.Request
	svc     *services.Services
	session *session.Session
	uid     string
	form    forms.Form
}

func (o *operation) ctx() context.Context { return o.r.Context() }

func (o *operation) actor() services.GiveawayActor {
	return services.GiveawayActor{UserID: o.uid, ActorID: o.session.UserID}
}

type outcome struct {
	detail  string
	invalid bool
	refused *web.Response
}

var invalidInput = outcome{invalid: true}

func done(detail string) outcome { return outcome{detail: detail} }

type mutation func(*operation) (outcome, error)

func historyPage(raw string) int {
	selected := parseNumber(raw)
	safe := selected == math.Trunc(selected) && math.Abs(selected*winnersPerPage) <= kit.MaxSafeInteger
	if !safe {
		return 1
	}
	return int(math.Max(1, selected))
}

func pastWinners(ctx context.Context, svc *services.Services, userID, raw string) winnerHistory {
	page := historyPage(raw)
	limit := min(winnersPerPage+1, catalog.GiveawayLimits.GiveawayMaxRecentPage)
	winners, err := svc.PastWinners(ctx, userID, limit, (page-1)*winnersPerPage)
	if err != nil {
		return winnerHistory{Page: page, Winners: []any{}, Degraded: true}
	}
	return winnerHistory{Page: page, Winners: winners[:min(len(winners), winnersPerPage)], More: len(winners) > winnersPerPage}
}

func signedInModule(r *web.Request) (*session.Session, *web.Response) {
	cur := session.Current(r)
	if redirect := gate.GateModulePage(cur, catalog.ModGiveaway); redirect != nil {
		return nil, redirect
	}
	if cur == nil {
		return nil, web.Redirect("/login")
	}
	return cur, nil
}

func showGiveaways(r *web.Request) *web.Response {
	cur, redirect := signedInModule(r)
	if redirect != nil {
		return redirect
	}
	ctx, svc, uid := r.Context(), services.From(r.Context()), cur.EffectiveID()
	settings := sync.OnceValue(func() giveawaySettingsView { return giveawaySettings(ctx, svc, uid) })
	current := sync.OnceValue(func() services.LiveGiveaways { return svc.LiveGiveaways(ctx, uid) })
	history := sync.OnceValue(func() winnerHistory { return pastWinners(ctx, svc, uid, r.URL.Query().Get("winners")) })
	if r.Header.Get("X-Inertia-Partial-Data") == "" {
		var wg sync.WaitGroup
		wg.Go(func() { settings() })
		wg.Go(func() { current() })
		wg.Go(func() { history() })
		wg.Wait()
	}
	return inertia.Render("Giveaways", inertia.Props{
		"enabled":          lazyprop.Pick(settings, func(p giveawaySettingsView) bool { return p.Enabled }),
		"revision":         lazyprop.Pick(settings, func(p giveawaySettingsView) int { return p.Revision }),
		"config":           lazyprop.Pick(settings, func(p giveawaySettingsView) giveawayConfig { return p.Config }),
		"disabledTriggers": lazyprop.Pick(settings, func(p giveawaySettingsView) string { return p.DisabledTriggers }),
		"degraded":         lazyprop.Pick(settings, func(p giveawaySettingsView) bool { return p.Degraded }),
		"serverNow":        lazyprop.Pick(current, func(services.LiveGiveaways) int64 { return time.Now().UnixMilli() }),
		"live":             lazyprop.Pick(current, func(p services.LiveGiveaways) services.LiveGiveaways { return p }),
		"history":          lazyprop.Pick(history, func(p winnerHistory) winnerHistory { return p }),
	})
}

func eligible(r *web.Request) *web.Response {
	cur, redirect := signedInModule(r)
	if redirect != nil {
		return redirect
	}
	preset := r.URL.Query().Get("preset")
	if preset != "" && !isPresetName(preset) {
		return web.JSON(nil).WithStatus(http.StatusBadRequest)
	}
	count, err := services.From(r.Context()).EligibleCount(r.Context(), cur.EffectiveID(), preset)
	if err != nil {
		count = nil
	}
	return noStore(web.JSON(count))
}

func live(r *web.Request) *web.Response {
	cur, redirect := signedInModule(r)
	if redirect != nil {
		return redirect
	}
	return noStore(web.JSON(services.From(r.Context()).LiveGiveaways(r.Context(), cur.EffectiveID())))
}

func giveawayAction(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	if verb, ok := drawActions[name]; ok {
		return giveawayMutation(r, verb)
	}
	kind := map[string]string{"savePresets": "presets", "saveSettings": "settings", "saveTriggers": "triggers", "toggle": "toggle"}[name]
	if slices.Contains(settingsKinds, kind) {
		return giveawaySave(r, kind)
	}
	return forms.UnknownAction(name)
}

func translate(r *web.Request, svc *services.Services, key string) string {
	return svc.Catalog.Translate(middleware.RequestLocale(r), key, nil)
}

func failedDraw(r *web.Request, svc *services.Services, err error, conflictKey string) *web.Response {
	refusal := err
	var drawn *services.DrawRefusal
	isDraw := errors.As(err, &drawn)
	if isDraw {
		refusal = drawn.Refusal
	}
	status := rpc.ClientStatus(refusal)
	key := failedFallback
	if status == http.StatusConflict {
		key = conflictKey
	}
	if mapped, ok := refusalCopy[reasonOf(drawn, isDraw)]; ok {
		key = mapped
	}
	return forms.Fail(r, status, map[string]any{"ok": false, "error": translate(r, svc, "giveaways."+key)})
}

func reasonOf(refusal *services.DrawRefusal, isDraw bool) string {
	if !isDraw {
		return ""
	}
	return refusal.Reason
}

func unresolvedSlotConflict(err error) bool {
	var drawn *services.DrawRefusal
	if !errors.As(err, &drawn) || drawn.Reason != "" {
		return false
	}
	return drawn.Refusal.Code == rpc.CodeConflict && drawn.Refusal.Message == noLongerApplies
}

func slotRefusalCopy(o *operation, err error, verb services.DrawVerb, roundID string) string {
	fallback := slotConflictCopy[verb]
	if fallback == "" || !unresolvedSlotConflict(err) {
		return fallback
	}
	live := o.svc.LiveGiveaways(o.ctx(), o.uid)
	if live.Degraded {
		return fallback
	}
	i := slices.IndexFunc(live.Rounds, func(round drawrpc.GiveawayRound) bool { return round.ID == roundID })
	if i < 0 {
		return "slotsRoundEnded"
	}
	if phase, ok := slotPhaseCopy[live.Rounds[i].Phase]; ok {
		return phase
	}
	return fallback
}

func writableSession(cur *session.Session) bool {
	def, ok := catalog.Module(catalog.ModGiveaway)
	return cur != nil && ok && !def.Hidden && gate.DelegateCanOpen(def, cur)
}

func deniedGiveaway(r *web.Request, svc *services.Services, cur *session.Session) *web.Response {
	if cur == nil {
		return forms.Fail(r, http.StatusUnauthorized, map[string]any{"ok": false, "error": translate(r, svc, "serverErrors.notSignedIn")})
	}
	return forms.Fail(r, http.StatusForbidden, map[string]any{"ok": false, "error": translate(r, svc, "serverErrors.notAllowed")})
}

type giveawayRun struct {
	audit   string
	invalid string
	run     mutation
	failed  func(*operation, error) *web.Response
}

func runGiveawayFlow(r *web.Request, flow giveawayRun) *web.Response {
	svc := services.From(r.Context())
	cur := session.Current(r)
	if !writableSession(cur) {
		return deniedGiveaway(r, svc, cur)
	}
	form, readErr := forms.ReadForm(r)
	if readErr != nil {
		return web.Fail(readErr)
	}
	o := &operation{r: r, svc: svc, session: cur, uid: cur.EffectiveID(), form: form}
	result, err := flow.run(o)
	switch {
	case err != nil:
		return flow.failed(o, err)
	case result.refused != nil:
		return result.refused
	case result.invalid:
		return forms.Fail(r, http.StatusBadRequest, map[string]any{"ok": false, "error": translate(r, svc, flow.invalid)})
	}
	svc.AuditImpersonation(r.Context(), cur, flow.audit, result.detail)
	return forms.Ok(r, map[string]any{"ok": true})
}

func giveawayMutation(r *web.Request, verb services.DrawVerb) *web.Response {
	return runGiveawayFlow(r, giveawayRun{
		audit:   "giveaway:" + string(verb),
		invalid: "giveaways.invalidInput",
		run: func(o *operation) (outcome, error) {
			input, ok := drawInput(verb, o.form)
			if !ok {
				return invalidInput, nil
			}
			err := o.svc.MutateGiveaway(o.ctx(), verb, o.actor(), input)
			if err == nil {
				return done(input.RoundID), nil
			}
			key := slotRefusalCopy(o, err, verb, input.RoundID)
			if key == "" {
				key = conflictFallback
			}
			return outcome{refused: failedDraw(o.r, o.svc, err, key)}, nil
		},
		failed: func(o *operation, err error) *web.Response { return failedDraw(o.r, o.svc, err, conflictFallback) },
	})
}

func settingsPatch(kind string, f forms.Form) (map[string]any, bool) {
	switch kind {
	case "settings":
		return settingPatch(f)
	case "presets":
		return presetPatch(f)
	case "triggers":
		return triggersPatch(f), true
	}
	return map[string]any{}, true
}

type settingsChange struct {
	partial     map[string]any
	expectedRev int
	enabled     bool
}

func settingsInput(kind string, f forms.Form) (settingsChange, bool) {
	partial, ok := settingsPatch(kind, f)
	expected := math.NaN()
	if _, present := f["expected_rev"]; present {
		expected = parseNumber(f.Text("expected_rev"))
	}
	enabled := f.Text("is_enabled")
	valid := ok && kit.IsSafeWhole(expected) && expected >= 0 && (enabled == "on" || enabled == "off")
	return settingsChange{partial: partial, expectedRev: int(expected), enabled: enabled == "on"}, valid
}

func giveawaySave(r *web.Request, kind string) *web.Response {
	invalid := "giveaways.invalidInput"
	if kind == "presets" {
		invalid = "giveaways.invalidPresets"
	}
	return runGiveawayFlow(r, giveawayRun{
		audit:   "giveaway:settings",
		invalid: invalid,
		run: func(o *operation) (outcome, error) {
			change, ok := settingsInput(kind, o.form)
			if !ok {
				return invalidInput, nil
			}
			patch := services.ModulePatch{
				UserID: o.uid, Name: catalog.ModGiveaway, IsEnabled: change.enabled,
				Partial: change.partial, ExpectedRev: &change.expectedRev,
			}
			result, err := o.svc.PatchModule(o.ctx(), patch)
			if err == nil && result.Conflict {
				conflict := &rpc.Error{Message: moduleConflict, Code: rpc.CodeConflict}
				return outcome{refused: failedDraw(o.r, o.svc, conflict, conflictFallback)}, nil
			}
			return done(kind), err
		},
		failed: func(o *operation, err error) *web.Response {
			o.svc.Log.Warn("giveaways settings update failed", zap.Error(err))
			return failedDraw(o.r, o.svc, err, conflictFallback)
		},
	})
}
