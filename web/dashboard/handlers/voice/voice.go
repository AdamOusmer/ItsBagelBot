// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package voice

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/domain/rpc/projection"
	sesamerpc "ItsBagelBot/internal/domain/rpc/sesame"
	"ItsBagelBot/internal/domain/voiceplan"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/handlers/voice/settings"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/loginresolver"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	allowanceOK  = "ok"
	alertsModule = "alerts"
	ttsModule    = "tts"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/voice", Show)
	r.Post("/voice", Action)
}

func concurrently(work ...func()) {
	var group sync.WaitGroup
	for _, run := range work {
		group.Go(run)
	}
	group.Wait()
}

func alertsView(row *projection.ModuleView) map[string]any {
	config, revision := services.ModuleEditState(row)
	return map[string]any{"config": settings.AlertConfig(config), "revision": revision}
}

func commandView(row *projection.ModuleView) map[string]any {
	config, revision := services.ModuleEditState(row)
	return map[string]any{"config": settings.CommandConfig(config), "enabled": row != nil && row.IsEnabled, "revision": revision}
}

func emptyPanels() inertia.Props {
	return inertia.Props{"overlay": nil, "alerts": nil, "command": nil, "safety": nil}
}

func readSafety(ctx context.Context, svc *services.Services, sess *session.Session) any {
	var manual []overlaysrpc.TtsViewerBlock
	var paused int64
	var manualErr, pausedErr error
	concurrently(
		func() { manual, manualErr = svc.VoiceBlocks(ctx, sess) },
		func() { paused, pausedErr = svc.VoiceSafetyPausedUntil(ctx, sess) },
	)
	if manualErr != nil || pausedErr != nil {
		return nil
	}
	if manual == nil {
		manual = []overlaysrpc.TtsViewerBlock{}
	}
	return map[string]any{"manual": manual, "pausedUntil": paused}
}

func voicePanels(ctx context.Context, svc *services.Services, sess *session.Session) inertia.Props {
	var overlay *overlaysrpc.TtsView
	var rows []projection.ModuleView
	var rowsErr error
	var safety any
	concurrently(
		func() {
			if view, err := svc.VoiceOverlay(ctx, sess); err == nil {
				overlay = &view
			}
		},
		func() { rows, rowsErr = svc.ListModulesForEditing(ctx, sess.UserID) },
		func() { safety = readSafety(ctx, svc, sess) },
	)
	panels := inertia.Props{"overlay": overlay, "alerts": nil, "command": nil, "safety": safety}
	if rowsErr != nil || overlay == nil {
		return panels
	}
	panels["alerts"] = alertsView(commands.ModuleRow(rows, alertsModule))
	panels["command"] = commandView(commands.ModuleRow(rows, ttsModule))
	return panels
}

func ownerProps(ctx context.Context, svc *services.Services, sess *session.Session) inertia.Props {
	props := inertia.Props{"readOnly": false, "locked": false, "allowance": nil}
	allowance, err := svc.VoiceAllowance(ctx, sess)
	if err != nil {
		maps(props, emptyPanels())
		return props
	}
	props["allowance"] = allowance
	props["locked"] = allowance.Reason == "no_plan"
	if allowance.Reason != allowanceOK {
		maps(props, emptyPanels())
		return props
	}
	maps(props, voicePanels(ctx, svc, sess))
	return props
}

func maps(into, from inertia.Props) {
	for key, value := range from {
		into[key] = value
	}
}

func Show(r *web.Request) *web.Response {
	sess := session.Current(r)
	if sess == nil {
		return web.Redirect("/login?next=%2Fvoice")
	}
	if !session.HasOwnerAccess(sess) {
		props := inertia.Props{"readOnly": true, "locked": false, "allowance": nil}
		maps(props, emptyPanels())
		return inertia.Render("Voice", props)
	}
	return inertia.Render("Voice", ownerProps(r.Context(), services.From(r.Context()), sess))
}

type call struct {
	r      *web.Request
	svc    *services.Services
	sess   *session.Session
	locale kit.Locale
}

func (c call) text(key string) string {
	return c.svc.Catalog.Translate(c.locale, key, nil)
}

func (c call) fail(status int, field, key string) *web.Response {
	return forms.Fail(c.r, status, map[string]any{field: c.text(key)})
}

func (c call) audit(action string) {
	sess := c.sess
	c.r.Background(func(ctx context.Context) error {
		c.svc.AuditImpersonation(ctx, sess, action, "")
		return nil
	})
}

func (c call) fields() settings.Fields {
	fields, _ := c.r.Bind[map[string]string]()
	return fields
}

func (c call) invalid(key settings.ErrKey) *web.Response {
	params := map[string]string{"min": strconv.Itoa(voiceplan.MinClipSeconds), "max": strconv.Itoa(voiceplan.MaxClipSeconds)}
	text := c.svc.Catalog.Translate(c.locale, string(key), params)
	return forms.Fail(c.r, http.StatusBadRequest, map[string]any{"error": text})
}

type action struct {
	errorField string
	run        func(call) *web.Response
}

var actions = map[string]action{
	"save":          {"error", save},
	"saveCommand":   {"error", saveCommand},
	"rotateOverlay": {"overlayError", rotateOverlay},
	"testAlert":     {"testAlertError", testAlert},
	"blockViewer":   {"blockError", blockViewer},
	"unblockViewer": {"blockError", unblockViewer},
}

func Action(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	chosen, ok := actions[name]
	if !ok {
		return forms.UnknownAction(name)
	}
	c := call{r: r, svc: services.From(r.Context()), sess: session.Current(r), locale: middleware.RequestLocale(r)}
	if c.sess == nil {
		return c.fail(http.StatusUnauthorized, chosen.errorField, "serverErrors.notSignedIn")
	}
	if !session.HasOwnerAccess(c.sess) {
		return c.fail(http.StatusForbidden, chosen.errorField, "serverErrors.ownerOnly")
	}
	return chosen.run(c)
}

type voiceOutcome struct {
	res      *web.Response
	revision *int
}

func conflictResponse(c call) *web.Response {
	return forms.Fail(c.r, http.StatusConflict, map[string]any{"conflict": true})
}

func anyValues(values map[string]string) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}

func saveAlerts(c call, save settings.VoiceSave) (conflict bool, rev int, err error) {
	if len(save.Alerts) == 0 && save.ExpectedRev != nil {
		return false, *save.ExpectedRev, nil
	}
	ctx := c.r.Context()
	rows, err := c.svc.ListModulesForEditing(ctx, c.sess.UserID)
	if err != nil {
		return false, 0, err
	}
	row := commands.ModuleRow(rows, alertsModule)
	if len(save.Alerts) == 0 {
		_, current := services.ModuleEditState(row)
		return false, current, nil
	}
	expected := 0
	if save.ExpectedRev != nil {
		expected = *save.ExpectedRev
	}
	patch := services.ModulePatch{UserID: c.sess.UserID, Name: alertsModule, IsEnabled: row == nil || row.IsEnabled, Partial: anyValues(save.Alerts), ExpectedRev: &expected}
	result, err := c.svc.PatchModule(ctx, patch)
	return result.Conflict, result.Rev, err
}

func writeVoice(c call, save settings.VoiceSave, outcome *voiceOutcome) error {
	ctx := c.r.Context()
	allowance, err := c.svc.VoiceAllowance(ctx, c.sess)
	if err != nil {
		return err
	}
	if allowance.Reason != allowanceOK {
		outcome.res = c.fail(http.StatusForbidden, "error", "voice.saveUnavailable")
		return nil
	}
	conflict, rev, err := saveAlerts(c, save)
	if err != nil {
		return err
	}
	if conflict {
		outcome.res = conflictResponse(c)
		return nil
	}
	outcome.revision = &rev
	if !save.Account.Empty() {
		overlay, err := c.svc.VoiceOverlay(ctx, c.sess)
		if err != nil {
			return err
		}
		merged := overlaysrpc.TtsSaveRequest{Settings: save.Account.Apply(overlay.Settings), Revision: overlay.Revision}
		if _, err := c.svc.VoiceSave(ctx, c.sess, merged); err != nil {
			return err
		}
	}
	c.audit("voice:save")
	outcome.res = forms.Ok(c.r, map[string]any{"ok": true, "rev": rev})
	return nil
}

func save(c call) *web.Response {
	parsed, bad := settings.ParseVoice(c.fields())
	if bad != "" {
		return c.invalid(bad)
	}
	outcome := voiceOutcome{revision: parsed.ExpectedRev}
	err := writeVoice(c, parsed, &outcome)
	if err == nil {
		return outcome.res
	}
	if rpc.CodeOf(err) == rpc.CodeConflict {
		return conflictResponse(c)
	}
	data := map[string]any{"error": c.text("voice.saveFailed")}
	if outcome.revision != nil {
		data["revision"] = *outcome.revision
	}
	return forms.Fail(c.r, http.StatusServiceUnavailable, data)
}

func saveCommand(c call) *web.Response {
	parsed, bad := settings.ParseCommand(c.fields())
	if bad != "" {
		return c.invalid(bad)
	}
	result, err := writeCommand(c, parsed)
	if err != nil {
		return c.fail(http.StatusServiceUnavailable, "error", "voice.saveFailed")
	}
	if result.refused != nil {
		return result.refused
	}
	if result.Conflict {
		return conflictResponse(c)
	}
	c.audit("voice:command_save")
	return forms.Ok(c.r, map[string]any{"ok": true, "rev": result.Rev})
}

type commandResult struct {
	services.ModulePatchResult
	refused *web.Response
}

func writeCommand(c call, parsed settings.CommandSave) (commandResult, error) {
	ctx := c.r.Context()
	allowance, err := c.svc.VoiceAllowance(ctx, c.sess)
	if err != nil {
		return commandResult{}, err
	}
	if allowance.Reason != allowanceOK {
		return commandResult{refused: c.fail(http.StatusForbidden, "error", "voice.saveUnavailable")}, nil
	}
	rows, err := c.svc.ListModulesForEditing(ctx, c.sess.UserID)
	if err != nil {
		return commandResult{}, err
	}
	row := commands.ModuleRow(rows, ttsModule)
	enabled := row != nil && row.IsEnabled
	if parsed.Enabled != nil {
		enabled = *parsed.Enabled
	}
	patch := services.ModulePatch{UserID: c.sess.UserID, Name: ttsModule, IsEnabled: enabled, Partial: anyValues(parsed.Partial), ExpectedRev: &parsed.ExpectedRev}
	patched, err := c.svc.PatchModule(ctx, patch)
	return commandResult{ModulePatchResult: patched}, err
}

func rotateOverlay(c call) *web.Response {
	url, err := c.svc.VoiceRotateOverlay(c.r.Context(), c.sess)
	switch {
	case err == nil:
		c.audit("voice:overlay_rotate")
		return noStore(forms.Ok(c.r, map[string]any{"overlayUrl": url}))
	case rpc.CodeOf(err) == rpc.CodeForbidden:
		return noStore(c.fail(http.StatusForbidden, "overlayError", "voice.overlayUnavailable"))
	}
	return noStore(c.fail(http.StatusServiceUnavailable, "overlayError", "voice.overlayFailed"))
}

func noStore(res *web.Response) *web.Response {
	return res.WithHeader("Cache-Control", "no-store")
}

type testRefusal struct {
	status int
	key    string
}

var testAlertRefusals = map[sesamerpc.VoiceTestStatus]testRefusal{
	sesamerpc.VoiceTestNoLink:      {http.StatusConflict, "voice.testNoLink"},
	sesamerpc.VoiceTestNoMinutes:   {http.StatusConflict, "voice.testNoMinutes"},
	sesamerpc.VoiceTestRateLimited: {http.StatusTooManyRequests, "voice.testRateLimited"},
	sesamerpc.VoiceTestDisabled:    {http.StatusForbidden, "voice.testDisabled"},
	sesamerpc.VoiceTestNoOverlay:   {http.StatusConflict, "voice.testNoOverlay"},
}

func testAlert(c call) *web.Response {
	status, err := c.svc.VoiceTestAlert(c.r.Context(), c.sess)
	if err != nil {
		return c.fail(http.StatusServiceUnavailable, "testAlertError", "voice.testFailed")
	}
	if status == sesamerpc.VoiceTestQueued {
		c.audit("voice:test_alert")
		return forms.Ok(c.r, map[string]any{"testAlertSent": true})
	}
	refusal, known := testAlertRefusals[status]
	if !known {
		return c.fail(http.StatusServiceUnavailable, "testAlertError", "voice.testFailed")
	}
	return c.fail(refusal.status, "testAlertError", refusal.key)
}

func blockOutcome(c call, audit string, refusal string, err error) *web.Response {
	if err != nil {
		return c.fail(http.StatusServiceUnavailable, "blockError", "voice.blocks.failed")
	}
	if refusal != "" {
		return c.fail(http.StatusBadRequest, "blockError", refusal)
	}
	c.audit(audit)
	return forms.Ok(c.r, map[string]any{"blocksChanged": true})
}

func blockViewer(c call) *web.Response {
	login := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(c.fields()["viewer"]), "@"))
	refusal, err := blockByName(c, login)
	return blockOutcome(c, "voice:block", refusal, err)
}

func blockByName(c call, login string) (string, error) {
	if login == "" {
		return "voice.blocks.unknown", nil
	}
	resolved := c.svc.Identity().ResolveViewer(c.r.Context(), login)
	switch resolved.Kind {
	case loginresolver.Missing:
		return "voice.blocks.unknown", nil
	case loginresolver.Found:
		_, err := c.svc.VoiceBlock(c.r.Context(), c.sess, overlaysrpc.TtsViewerBlock{ViewerID: resolved.Value, ViewerLogin: login})
		return "", err
	}
	return "voice.blocks.failed", nil
}

func unblockViewer(c call) *web.Response {
	_, err := c.svc.VoiceUnblock(c.r.Context(), c.sess, overlaysrpc.TtsViewerBlock{ViewerID: c.fields()["viewer_id"]})
	return blockOutcome(c, "voice:unblock", "", err)
}
