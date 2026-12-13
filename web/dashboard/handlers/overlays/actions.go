// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

var digits = regexp.MustCompile(`^\d+$`)

var systemErrorKeys = []struct {
	err error
	key string
}{
	{overlaysrpc.ErrEveryRange, "overlays.invalidEvery"},
	{overlaysrpc.ErrShowRange, "overlays.invalidShow"},
	{overlaysrpc.ErrDirections, "overlays.invalidFrom"},
	{overlaysrpc.ErrAlign, "overlays.invalidAlign"},
	{overlaysrpc.ErrSongStyle, "overlays.invalidSongStyle"},
}

func whole(raw string) (int, bool) {
	if !digits.MatchString(raw) {
		return 0, false
	}
	n, err := strconv.Atoi(raw)
	return n, err == nil
}

func wholeOrInvalid(raw string) int {
	if n, ok := whole(raw); ok {
		return n
	}
	return -1
}

func wholeOrZero(raw string) uint64 {
	n, _ := whole(raw)
	return uint64(n)
}

func text(r *web.Request, key string, params map[string]string) string {
	return services.From(r.Context()).Catalog.Translate(middleware.RequestLocale(r), key, params)
}

func ownerOnly(r *web.Request, key string) (*session.Session, *web.Response) {
	cur := session.Current(r)
	switch {
	case cur == nil:
		return nil, forms.Fail(r, http.StatusUnauthorized, map[string]any{key: text(r, "serverErrors.notSignedIn", nil)})
	case !session.HasOwnerAccess(cur):
		return nil, forms.Fail(r, http.StatusForbidden, map[string]any{key: text(r, "serverErrors.ownerOnly", nil)})
	}
	return cur, nil
}

type idForm struct {
	ID string `json:"id"`
}

func formID(r *web.Request) uint64 {
	form, _ := r.Bind[idForm]()
	return wholeOrZero(form.ID)
}

func noStore(res *web.Response) *web.Response {
	return res.WithHeader("Cache-Control", "no-store")
}

type linkRun func(r *web.Request, cur *session.Session) (services.OverlayView, error)

func runLink(r *web.Request, cur *session.Session, audit string, run linkRun) *web.Response {
	view, err := run(r, cur)
	if err != nil {
		return noStore(forms.Fail(r, http.StatusServiceUnavailable, map[string]any{listErrorKey: text(r, "overlays.listFailed", nil)}))
	}
	services.From(r.Context()).AuditImpersonation(r.Context(), cur, audit, "")
	data := map[string]any{"id": view.ID, "revision": view.Revision}
	if view.URL != "" {
		data["url"] = view.URL
	}
	return noStore(forms.Ok(r, data))
}

func rotateLink(r *web.Request) *web.Response {
	cur, refused := ownerOnly(r, listErrorKey)
	if refused != nil {
		return refused
	}
	return runLink(r, cur, "overlays:rotate", func(r *web.Request, cur *session.Session) (services.OverlayView, error) {
		return services.From(r.Context()).OverlayRotate(r.Context(), cur, formID(r))
	})
}

type templateForm struct {
	Style    overlaysrpc.SongStyle `json:"style"`
	Template string                `json:"template"`
}

var addableTemplates = []overlays.Template{overlays.TemplatePowered, overlays.TemplateSongs}

func addTemplate(r *web.Request) *web.Response {
	cur, refused := ownerOnly(r, listErrorKey)
	if refused != nil {
		return refused
	}
	form, _ := r.Bind[templateForm]()
	template := overlays.Template(form.Template)
	instance := r.URL.Path == browsePath
	req := overlaysrpc.OverlayAddTemplateRequest{Template: form.Template, Instance: instance, Style: form.Style}
	if !slices.Contains(addableTemplates, template) || !validSelection(req) {
		return forms.Fail(r, http.StatusBadRequest, map[string]any{listErrorKey: text(r, "overlays.listFailed", nil)})
	}
	return runLink(r, cur, "overlays:add_template", func(r *web.Request, cur *session.Session) (services.OverlayView, error) {
		return services.From(r.Context()).OverlayAddTemplate(r.Context(), cur, req)
	})
}

func validSelection(req overlaysrpc.OverlayAddTemplateRequest) bool {
	if req.Instance && req.Template == string(overlays.TemplateSongs) {
		return slices.Contains(overlaysrpc.SongStyles, req.Style)
	}
	return req.Style == ""
}

func deleteOverlay(r *web.Request) *web.Response {
	cur, refused := ownerOnly(r, listErrorKey)
	if refused != nil {
		return refused
	}
	svc := services.From(r.Context())
	if err := svc.OverlayDelete(r.Context(), cur, formID(r)); err != nil {
		return forms.Fail(r, http.StatusServiceUnavailable, map[string]any{listErrorKey: text(r, "overlays.listFailed", nil)})
	}
	svc.AuditImpersonation(r.Context(), cur, "overlays:delete", "")
	return forms.Ok(r, map[string]any{"deleted": true})
}

type poweredForm struct {
	ID           string `json:"id"`
	EveryMinutes string `json:"every_minutes"`
	ShowSeconds  string `json:"show_seconds"`
	Directions   string `json:"directions"`
	Align        string `json:"align"`
	ExpectedRev  string `json:"expected_rev"`
}

func directionsOf(raw string) []overlaysrpc.Direction {
	list := []overlaysrpc.Direction{}
	for _, part := range strings.Split(raw, ",") {
		if part != "" {
			list = append(list, overlaysrpc.Direction(part))
		}
	}
	return list
}

func (f poweredForm) save() (services.SystemSave, error) {
	every, show := wholeOrInvalid(f.EveryMinutes), wholeOrInvalid(f.ShowSeconds)
	config := overlaysrpc.PoweredConfig{EveryMinutes: every, ShowSeconds: show, Directions: directionsOf(f.Directions), Align: overlaysrpc.Align(f.Align)}
	return services.SystemSave{ID: wholeOrZero(f.ID), Config: config, Revision: wholeOrZero(f.ExpectedRev)}, config.Validate()
}

type songsForm struct {
	ProgressColor string `json:"progress_color"`
	Background    string `json:"background"`
	ID            string `json:"id"`
	Style         string `json:"style"`
	UpNext        string `json:"up_next"`
	ExpectedRev   string `json:"expected_rev"`
}

func (f songsForm) save() (services.SystemSave, error) {
	songs := overlaysrpc.SongsConfig{ProgressColor: f.ProgressColor, Style: overlaysrpc.SongStyle(f.Style), UpNext: f.UpNext == "1"}
	if f.Background != "" {
		songs.Background = &overlaysrpc.SongBackground{}
		if err := codec.Unmarshal([]byte(f.Background), songs.Background); err != nil {
			return services.SystemSave{}, err
		}
	}
	return services.SystemSave{ID: wholeOrZero(f.ID), Songs: songs, Revision: wholeOrZero(f.ExpectedRev)}, songs.Validate()
}

func poweredLimits() map[string]string {
	return map[string]string{
		"everyMin": strconv.Itoa(overlaysrpc.MinEveryMinutes), "everyMax": strconv.Itoa(overlaysrpc.MaxEveryMinutes),
		"showMin": strconv.Itoa(overlaysrpc.MinShowSeconds), "showMax": strconv.Itoa(overlaysrpc.MaxShowSeconds),
	}
}

func invalidSystem(r *web.Request, err error) *web.Response {
	for _, known := range systemErrorKeys {
		if errors.Is(err, known.err) {
			return forms.Fail(r, http.StatusBadRequest, map[string]any{errorKey: text(r, known.key, poweredLimits())})
		}
	}
	return forms.Fail(r, http.StatusBadRequest, map[string]any{errorKey: text(r, "overlays.saveInvalid", nil)})
}

func powerRefused(r *web.Request, err error) *web.Response {
	switch rpc.CodeOf(err) {
	case rpc.CodeConflict:
		return forms.Fail(r, http.StatusConflict, map[string]any{"conflict": true})
	case rpc.CodeInvalid:
		return forms.Fail(r, http.StatusBadRequest, map[string]any{errorKey: text(r, "overlays.saveInvalid", nil)})
	}
	return forms.Fail(r, http.StatusServiceUnavailable, map[string]any{errorKey: text(r, "overlays.saveFailed", nil)})
}

type parseSystem func(r *web.Request) (services.SystemSave, error)

func saveSystem(audit string, parse parseSystem) web.Handler {
	return func(r *web.Request) *web.Response {
		cur, refused := ownerOnly(r, errorKey)
		if refused != nil {
			return refused
		}
		save, err := parse(r)
		if err != nil {
			return invalidSystem(r, err)
		}
		svc := services.From(r.Context())
		saved, err := svc.SystemSave(r.Context(), cur, save)
		if err != nil {
			return powerRefused(r, err)
		}
		svc.AuditImpersonation(r.Context(), cur, audit, "")
		return forms.Ok(r, map[string]any{"ok": true, "rev": saved.Revision})
	}
}

var savePowered = saveSystem("overlays:powered_save", func(r *web.Request) (services.SystemSave, error) {
	form, _ := r.Bind[poweredForm]()
	return form.save()
})

var saveSongs = saveSystem("overlays:songs_save", func(r *web.Request) (services.SystemSave, error) {
	form, _ := r.Bind[songsForm]()
	return form.save()
})

type customForm struct {
	ID       string `json:"id"`
	Document string `json:"document"`
}

var customRefusals = map[rpc.Code]struct {
	status int
	key    string
}{
	rpc.CodeConflict: {http.StatusConflict, "overlayEditor.save.conflict"},
	rpc.CodeInvalid:  {http.StatusBadRequest, "overlayEditor.save.invalid"},
}

func customRefused(r *web.Request, err error, current *services.CustomOverlay) *web.Response {
	if current != nil {
		return forms.Fail(r, http.StatusConflict, map[string]any{errorKey: text(r, "overlayEditor.save.conflict", nil), "current": current})
	}
	if known, ok := customRefusals[rpc.CodeOf(err)]; ok {
		return forms.Fail(r, known.status, map[string]any{errorKey: text(r, known.key, nil)})
	}
	return forms.Fail(r, http.StatusServiceUnavailable, map[string]any{errorKey: text(r, "overlayEditor.save.failed", nil)})
}

func persistCustom(r *web.Request, cur *session.Session, id uint64, doc overlays.Document) (services.CustomOverlay, string, *web.Response) {
	svc := services.From(r.Context())
	if id == 0 {
		view, err := svc.CustomCreate(r.Context(), cur, doc)
		if err != nil {
			return view, "", customRefused(r, err, nil)
		}
		return view, "overlays:custom_create", nil
	}
	view, current, err := svc.CustomSave(r.Context(), cur, services.CustomSave{ID: id, Document: doc})
	if err != nil {
		return view, "", customRefused(r, err, current)
	}
	return view, "overlays:custom_save", nil
}

func saveCustom(r *web.Request) *web.Response {
	cur, refused := ownerOnly(r, errorKey)
	if refused != nil {
		return refused
	}
	form, _ := r.Bind[customForm]()
	doc, err := overlays.Parse([]byte(form.Document))
	if err != nil {
		return forms.Fail(r, http.StatusBadRequest, map[string]any{errorKey: text(r, "overlayEditor.save.invalid", nil)})
	}
	view, audit, failed := persistCustom(r, cur, wholeOrZero(form.ID), doc)
	if failed != nil {
		return failed
	}
	services.From(r.Context()).AuditImpersonation(r.Context(), cur, audit, "")
	data := map[string]any{"ok": true, "id": view.ID, "revision": view.Revision}
	if view.URL != "" {
		data["url"] = view.URL
	}
	return forms.Ok(r, data)
}
