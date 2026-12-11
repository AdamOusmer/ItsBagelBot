// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importflow

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	maxQuoteAddedBy   = 64
	maxTimerInterval  = 7 * 86400
	defaultChatWindow = 5
	maxLabelLength    = 80
)

type Command struct {
	Name         string
	Aliases      []string
	Response     string
	IsActive     bool
	OnlineOnly   bool
	Perm         catalog.Perm
	Cooldown     float64
	UserCooldown float64
}

type Quote struct {
	Text      string
	AddedBy   string
	CreatedAt string
}

type ModulePatch struct {
	Name    string
	Configs map[string]any
}

type UserID string

type Store interface {
	CommandNames(ctx context.Context, userID UserID) ([]string, error)
	Modules(ctx context.Context, userID UserID) ([]projection.ModuleView, error)
	UpsertCommand(ctx context.Context, userID UserID, command Command) error
	AddQuote(ctx context.Context, userID UserID, quote Quote) error
	PatchModule(ctx context.Context, userID UserID, patch ModulePatch) error
	RecipeLeftNames(ctx context.Context, userID UserID) (map[string]bool, error)
	Committed(ctx context.Context, userID UserID)
}

type Engine struct {
	Store Store
	Legs  Legs
}

type PreviewRequest struct {
	Source     string
	Credential string
	FileB64    string
	Manifest   *importer.Manifest
}

type CommitRequest struct {
	Source    string
	Manifest  importer.Manifest
	Overwrite bool
}

func (e Engine) Preview(ctx context.Context, userID string, req PreviewRequest) (importer.PreviewResponse, error) {
	outcome := e.parse(ctx, req)
	if outcome.Refusal != nil {
		return *outcome.Refusal, nil
	}
	return e.finishPreview(ctx, userID, outcome.Result.Manifest, outcome.Result.Diagnostics), nil
}

func (e Engine) parse(ctx context.Context, req PreviewRequest) importer.Outcome {
	if req.Manifest != nil {
		return importer.Outcome{Result: &importer.ParseResult{Manifest: *req.Manifest, Diagnostics: []importer.Diagnostic{}}}
	}
	if leg, ok := e.Legs[importer.Source(req.Source)]; ok {
		return leg(ctx, req)
	}
	return importer.Refused(importer.CodeUnsupportedSource, unsupportedMessage(req.Source))
}

func unsupportedMessage(source string) string {
	if source == "" {
		return "source required"
	}
	return source + ": unsupported source"
}

func (e Engine) finishPreview(ctx context.Context, userID string, manifest importer.Manifest, parseDiags []importer.Diagnostic) importer.PreviewResponse {
	diags := append(append([]importer.Diagnostic{}, parseDiags...), importer.ValidateManifest(&manifest)...)
	resp := importer.PreviewResponse{Manifest: &manifest, Diagnostics: diags, Stats: importer.StatsOf(&manifest)}
	names, err := e.Store.CommandNames(ctx, UserID(userID))
	if err != nil {
		resp.Diagnostics = append(resp.Diagnostics, importer.WarnDiag(-1, importer.CodeCollisionLookupFailed, errText(err)))
		return resp
	}
	resp.Collisions = importer.FindCollisions(names, &manifest)
	return resp
}

type commit struct {
	store        Store
	userID       UserID
	manifest     importer.Manifest
	overwrite    bool
	failed       *importer.FailedItems
	skipCommands map[string]bool
	collisions   []importer.CollisionRef
	diags        []importer.Diagnostic
	failures     []importer.FailedItem
	applied      importer.Stats
	modules      []projection.ModuleView
	modulesOK    bool
}

func (e Engine) Commit(ctx context.Context, userID string, req CommitRequest) (importer.CommitResponse, error) {
	diags := importer.ValidateManifest(&req.Manifest)
	c := &commit{
		store: e.Store, userID: UserID(userID), manifest: req.Manifest, overwrite: req.Overwrite,
		failed: importer.NewFailedItems(diags), skipCommands: map[string]bool{}, diags: diags,
	}
	if err := c.run(ctx); err != nil {
		return importer.CommitResponse{}, err
	}
	e.Store.Committed(ctx, UserID(userID))
	return importer.CommitResponse{Applied: c.applied, Skipped: nonNil(c.collisions), Failed: c.failures, Diagnostics: nonNil(c.diags)}, nil
}

func (c *commit) run(ctx context.Context) error {
	c.skipCollisions(ctx)
	c.skipRecipeNames(ctx)
	steps := []func(context.Context) error{c.commitCommands, c.loadModules, c.commitTimersAndTriggers, c.commitQuotes, c.commitAutomod}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (c *commit) skipRecipeNames(ctx context.Context) {
	left, err := c.store.RecipeLeftNames(ctx, c.userID)
	if err != nil {
		return
	}
	for name := range left {
		c.skipCommands[name] = true
	}
}

func (c *commit) skipCollisions(ctx context.Context) {
	names, err := c.store.CommandNames(ctx, c.userID)
	if err != nil {
		c.diags = append(c.diags, importer.WarnDiag(-1, importer.CodeCollisionLookupFailed, errText(err)))
		return
	}
	if c.overwrite {
		return
	}
	c.collisions = importer.FindCollisions(names, &c.manifest)
	for _, ref := range c.collisions {
		if ref.Kind == "command" {
			c.skipCommands[ref.Name] = true
		}
	}
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func isRefusal(err error) bool {
	var refusal *rpc.Error
	return errors.As(err, &refusal)
}

type rowRef struct {
	kind  importer.FailedKind
	label string
	idx   int
}

func (c *commit) failRow(row rowRef, reason importer.FailedReason, err error) error {
	if !isRefusal(err) {
		return err
	}
	c.failures = append(c.failures, importer.FailedItem{Kind: row.kind, Name: row.label, Reason: reason})
	c.diags = append(c.diags, importer.ErrDiag(row.idx, importer.CodeWriteFailed, errText(err)))
	return nil
}

func (c *commit) commitCommands(ctx context.Context) error {
	for idx, cmd := range c.manifest.Commands {
		if c.failed.Has("commands", idx) || c.skipCommands[importer.NormalizeName(cmd.Name)] {
			continue
		}
		if err := c.upsertOne(ctx, idx, cmd); err != nil {
			return err
		}
	}
	return nil
}

func (c *commit) upsertOne(ctx context.Context, idx int, cmd importer.ManifestCommand) error {
	aliases := make([]string, len(cmd.Aliases))
	for i, alias := range cmd.Aliases {
		aliases[i] = importer.NormalizeName(alias)
	}
	perm := cmd.Permission
	if perm == "" {
		perm = catalog.PermEveryone
	}
	err := c.store.UpsertCommand(ctx, c.userID, Command{
		Name: importer.NormalizeName(cmd.Name), Aliases: aliases, Response: strings.Join(cmd.Responses, "\n"),
		IsActive: !cmd.Disabled, OnlineOnly: cmd.OnlineOnly, Perm: perm,
		Cooldown: importer.ClampCooldown(cmd.CooldownSeconds), UserCooldown: importer.ClampCooldown(cmd.UserCooldownSeconds),
	})
	if err != nil {
		return c.failRow(rowRef{importer.FailedCommand, importer.NormalizeName(cmd.Name), idx}, importer.ReasonRejected, err)
	}
	c.applied.Commands++
	return nil
}

func (c *commit) loadModules(ctx context.Context) error {
	modules, err := c.store.Modules(ctx, c.userID)
	if err != nil {
		message := fmt.Sprintf("modules unavailable (%s); timers, triggers and automod terms not imported", errText(err))
		c.diags = append(c.diags, importer.ErrDiag(-1, importer.CodeModuleReadFailed, message))
		return nil
	}
	c.modules, c.modulesOK = modules, true
	return nil
}

func (c *commit) blob(name string) map[string]any {
	for _, row := range c.modules {
		if row.Name == name {
			return decodeConfigs(row.Configs)
		}
	}
	return map[string]any{}
}

func (c *commit) eligible(collection string, count int) []int {
	var out []int
	for i := range count {
		if !c.failed.Has(collection, i) {
			out = append(out, i)
		}
	}
	return out
}

func (c *commit) failUnavailableModules() {
	for _, idx := range c.eligible("timers", len(c.manifest.Timers)) {
		c.failures = append(c.failures, importer.FailedItem{Kind: importer.FailedTimer, Name: timerLabel(c.manifest.Timers[idx]), Reason: importer.ReasonModule})
	}
	for _, idx := range c.eligible("triggers", len(c.manifest.Triggers)) {
		c.failures = append(c.failures, importer.FailedItem{Kind: importer.FailedTrigger, Name: triggerLabel(c.manifest.Triggers[idx]), Reason: importer.ReasonModule})
	}
	if c.manifest.Automod != nil {
		c.failures = append(c.failures, importer.FailedItem{Kind: importer.FailedAutomod, Name: "automod", Reason: importer.ReasonModule})
	}
}

func (c *commit) commitTimersAndTriggers(ctx context.Context) error {
	if !c.modulesOK {
		c.failUnavailableModules()
		return nil
	}
	if err := c.applyTimers(ctx); err != nil {
		return err
	}
	return c.applyTriggers(ctx)
}

func (c *commit) commitQuotes(ctx context.Context) error {
	for _, idx := range c.eligible("quotes", len(c.manifest.Quotes)) {
		q := c.manifest.Quotes[idx]
		err := c.store.AddQuote(ctx, c.userID, Quote{Text: importer.TrimJS(q.Text), AddedBy: kit.UTF16Prefix(q.AddedBy, maxQuoteAddedBy), CreatedAt: q.CreatedAt})
		if err != nil {
			if failure := c.failRow(rowRef{importer.FailedQuote, quoteLabel(q), idx}, importer.ReasonRejected, err); failure != nil {
				return failure
			}
			continue
		}
		c.applied.Quotes++
	}
	return nil
}

func (c *commit) commitAutomod(ctx context.Context) error {
	if c.manifest.Automod == nil || !c.modulesOK {
		return nil
	}
	blob := c.blob("automod")
	partial := map[string]any{}
	for _, list := range []struct {
		key      string
		imported []string
	}{{"block_terms", c.manifest.Automod.Block}, {"allow_terms", c.manifest.Automod.Allow}} {
		existing, _ := blob[list.key].(string)
		merged := mergeTermList(splitTermList(existing), list.imported)
		partial[list.key] = merged.value
		c.diags = append(c.diags, merged.diags...)
	}
	err := c.store.PatchModule(ctx, c.userID, ModulePatch{Name: "automod", Configs: partial})
	if err == nil {
		return nil
	}
	if !isRefusal(err) {
		return err
	}
	c.failures = append(c.failures, importer.FailedItem{Kind: importer.FailedAutomod, Name: "automod", Reason: importer.ReasonModule})
	c.diags = append(c.diags, importer.ErrDiag(-1, importer.CodeWriteFailed, "module automod patch failed: "+errText(err)))
	return nil
}
