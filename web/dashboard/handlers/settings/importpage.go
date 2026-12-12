// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"cmp"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/handlers/settings/importflow"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	maxUploadBytes       = 20 * 1024 * 1024
	maxManifestJSONBytes = 8 * 1024 * 1024
	importBodyLimit      = 12 << 20
	importUploadLimit    = 32 << 20

	importerDown = "The importer service did not answer. Try again in a moment."
)

type importForm struct {
	Source     string      `json:"source"`
	Credential string      `json:"credential"`
	Manifest   string      `json:"manifest"`
	Overwrite  string      `json:"overwrite"`
	File       *web.Upload `json:"file"`
}

type importCall struct {
	call
	form importForm
}

func (c *importCall) failure(step string, status int, data map[string]any) *web.Response {
	data["step"] = step
	c.svc.Count("import.runs", c.form.Source, step+"_failed")
	return forms.Fail(c.r, status, data)
}

func (c *importCall) refuse(step string, status int, message string) *web.Response {
	return c.failure(step, status, map[string]any{"error": c.text(message)})
}

func (c *importCall) gate(step string) *web.Response {
	if !session.HasOwnerAccess(c.s) {
		return c.refuse(step, http.StatusForbidden, "Not allowed.")
	}
	if gate.ImportLimited(c.r.Context(), c.s.UserID) {
		return c.failure(step, http.StatusTooManyRequests, map[string]any{
			"error": c.text("Too many import attempts. Wait a minute and try again."), "code": "rate_limited",
		})
	}
	return nil
}

func newImportCall(r *web.Request) (*importCall, error) {
	body, err := r.Bind[importForm]()
	if err != nil {
		return nil, err
	}
	base := call{r: r, svc: services.From(r.Context()), locale: requestLocale(r), s: session.Current(r)}
	return &importCall{call: base, form: body}, nil
}

func nightbotToken(r *web.Request) string { return r.CookieValue(nightbotTokenCookie) }

func ConnectedSources(r *web.Request) map[importer.Source]bool {
	connected := map[importer.Source]bool{}
	for _, source := range importer.Sources {
		connected[source] = sourceConnected(r, source)
	}
	return connected
}

func showImport(r *web.Request) *web.Response {
	if !importOwner(r) {
		return redirectHome()
	}
	return inertia.Render("SettingsImport", inertia.Props{"connected": ConnectedSources(r)})
}

func welcomeImport(r *web.Request) *web.Response {
	target := "/welcome?import=1"
	for _, key := range []string{"source", "e"} {
		if value := r.URL.Query().Get(key); value != "" {
			target += "&" + key + "=" + url.QueryEscape(value)
		}
	}
	return web.Redirect(target).WithStatus(http.StatusSeeOther)
}

type sourceRefusal struct {
	status  int
	message string
}

func decodeManifest(raw string) (*importer.Manifest, *sourceRefusal) {
	if raw == "" {
		return nil, nil
	}
	if len(raw) > maxManifestJSONBytes {
		return nil, &sourceRefusal{http.StatusBadRequest, "The parsed import is too large to verify."}
	}
	var manifest importer.Manifest
	decodeFailed := &sourceRefusal{http.StatusBadRequest, "The parsed import could not be decoded. Run the preview again."}
	if strings.TrimSpace(raw) == "null" {
		return nil, decodeFailed
	}
	if err := unmarshalManifest(raw, &manifest); err != nil {
		return nil, decodeFailed
	}
	return &manifest, nil
}

func unmarshalManifest(raw string, manifest *importer.Manifest) error {
	value, err := importer.DecodeJSON([]byte(raw))
	if err != nil {
		return err
	}
	data, err := codec.Marshal(value)
	if err != nil {
		return err
	}
	return codec.UnmarshalCaseSensitive(data, manifest)
}

func readUpload(file *web.Upload) (string, *sourceRefusal) {
	if file == nil || file.Size == 0 {
		return "", nil
	}
	if file.Size > maxUploadBytes {
		return "", &sourceRefusal{http.StatusBadRequest, "That file is too large. Exported bot configs should be well under 20 MB."}
	}
	handle, err := file.Open()
	if err != nil {
		return "", &sourceRefusal{http.StatusBadRequest, "Could not read that file."}
	}
	defer handle.Close()
	data, err := io.ReadAll(handle)
	if err != nil {
		return "", &sourceRefusal{http.StatusBadRequest, "Could not read that file."}
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

func (c *importCall) sourceInput(source importer.Source) (importer.SourceInput, *sourceRefusal) {
	manifest, refused := decodeManifest(c.form.Manifest)
	if refused != nil {
		return importer.SourceInput{}, refused
	}
	fileB64, refused := readUpload(c.form.File)
	if refused != nil {
		return importer.SourceInput{}, refused
	}
	input := importer.SourceInput{PreManifest: manifest, FileB64: fileB64}
	if fileB64 == "" {
		input.Credential = importer.TrimJS(c.form.Credential)
	}
	if refusal := importer.AcceptInput(source, input); refusal != nil {
		return input, &sourceRefusal{refusal.Status, refusal.Error}
	}
	return input, nil
}

func strategyOf(source importer.Source) importer.Strategy {
	for _, strategy := range importer.Strategies {
		if strategy.ID == source {
			return strategy
		}
	}
	return importer.Strategy{ID: source}
}

func (c *importCall) usableSource() (importer.Source, *web.Response) {
	if !importer.IsSource(c.form.Source) {
		return "", c.refuse("preview", http.StatusBadRequest, "Pick a source to import from.")
	}
	strategy := strategyOf(importer.Source(c.form.Source))
	if !strategy.Available {
		message := c.svc.Catalog.Translate(c.locale, "serverErrors.importUnavailable", map[string]string{"source": strategy.Label})
		return "", c.failure("preview", http.StatusBadRequest, map[string]any{"error": message})
	}
	return strategy.ID, nil
}

func (c *importCall) engine() importflow.Engine {
	return importflow.Engine{Store: importflow.RPCStore{Svc: c.svc}, Legs: importLegs()}
}

func (c *importCall) restrictAutomod(step string, manifest *importer.Manifest, diags *[]importer.Diagnostic) *web.Response {
	if manifest.Automod == nil {
		return nil
	}
	def, ok := catalog.Module(catalog.ModAutomod)
	if !ok {
		return c.refuse(step, http.StatusForbidden, "Not allowed.")
	}
	status, message := gate.ModuleWriteDenial(c.r.Context(), c.svc, c.s, def)
	if status == 0 {
		return nil
	}
	manifest.Automod = nil
	premiumExcluded := message == gate.PremiumOnly
	if premiumExcluded {
		message = c.svc.Catalog.Translate(c.locale, "import.automodPremiumExcluded", nil)
	}
	if importer.IsEmptyStats(importer.StatsOf(manifest)) {
		return c.refuse(step, status, message)
	}
	if premiumExcluded {
		*diags = slices.DeleteFunc(*diags, func(d importer.Diagnostic) bool {
			return d.Code == importer.CodeAutomodTermsTooMany
		})
		*diags = append(*diags, importer.WarnDiag(-1, "automod_premium_excluded", message))
	}
	return nil
}

func (c *importCall) preview() *web.Response {
	if refused := c.gate("preview"); refused != nil {
		return refused
	}
	source, refused := c.usableSource()
	if refused != nil {
		return refused
	}
	input, problem := c.sourceInput(source)
	if problem != nil {
		return c.refuse("preview", problem.status, problem.message)
	}
	credential, connected := c.credential(source, input)
	if !connected {
		message := c.svc.Catalog.Translate(c.locale, "serverErrors.importConnectFirst", map[string]string{"source": strategyOf(source).Label})
		return c.failure("preview", http.StatusBadRequest, map[string]any{"error": message})
	}
	result, err := c.engine().Preview(c.r.Context(), c.s.UserID, importflow.PreviewRequest{
		Source: string(source), Credential: credential, FileB64: input.FileB64, Manifest: input.PreManifest,
	})
	if err != nil {
		return c.failure("preview", http.StatusBadGateway, map[string]any{"error": c.text(importerDown), "code": "unavailable"})
	}
	if result.Manifest == nil {
		message := cmp.Or(result.Error, "Nothing could be imported from that source.")
		return c.refuse("preview", http.StatusUnprocessableEntity, message)
	}
	if refused := c.restrictAutomod("preview", result.Manifest, &result.Diagnostics); refused != nil {
		return refused
	}
	c.svc.Count("import.runs", string(source), "preview_ok")
	return forms.Ok(c.r, map[string]any{"ok": true, "step": "preview", "source": source, "preview": result})
}

func (c *importCall) commit() *web.Response {
	if refused := c.gate("commit"); refused != nil {
		return refused
	}
	if c.form.Manifest == "" {
		return c.refuse("commit", http.StatusBadRequest, "Nothing selected to import.")
	}
	var manifest importer.Manifest
	if err := unmarshalManifest(c.form.Manifest, &manifest); err != nil {
		return c.refuse("commit", http.StatusBadRequest, "The selection could not be decoded. Run the preview again.")
	}
	requestedTerms := manifest.Automod != nil
	var diags []importer.Diagnostic
	if refused := c.restrictAutomod("commit", &manifest, &diags); refused != nil {
		return refused
	}
	source := ""
	if importer.IsSource(c.form.Source) {
		source = c.form.Source
	}
	result, err := c.engine().Commit(c.r.Context(), c.s.UserID, importflow.CommitRequest{
		Source: source, Manifest: manifest, Overwrite: c.form.Overwrite == "on",
	})
	if err != nil {
		return c.failure("commit", http.StatusBadGateway, map[string]any{"error": c.text(importerDown), "code": "unavailable"})
	}
	result.Diagnostics = append(result.Diagnostics, diags...)
	return c.commitResult(source, result, requestedTerms && manifest.Automod == nil)
}

func (c *importCall) commitResult(source string, result importer.CommitResponse, termsDenied bool) *web.Response {
	if termsDenied {
		result.Failed = append(result.Failed, importer.FailedItem{Kind: importer.FailedAutomod, Name: "automod", Reason: importer.ReasonModule})
	}
	res := forms.Ok(c.r, map[string]any{"ok": true, "step": "commit", "commit": result})
	if importer.Source(source) == importer.SourceNightbot {
		res = res.WithoutCookie(nightbotTokenCookie)
	}
	c.svc.Count("import.runs", c.form.Source, "committed")
	return res
}

func importAction(r *web.Request) *web.Response {
	c, err := newImportCall(r)
	if err != nil {
		return web.Fail(err)
	}
	switch name := forms.ActionName(r); name {
	case "preview":
		return c.preview()
	case "commit":
		return c.commit()
	default:
		return forms.UnknownAction(name)
	}
}
