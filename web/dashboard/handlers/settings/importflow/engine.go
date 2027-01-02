// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importflow

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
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
	Name     string
	Revision int
	Configs  map[string]any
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

func needsCollisionLookup(m importer.Manifest) bool {
	return len(m.Commands) > 0 || len(m.Fetches) > 0
}

func (e Engine) finishPreview(ctx context.Context, userID string, manifest importer.Manifest, parseDiags []importer.Diagnostic) importer.PreviewResponse {
	diags := append(append([]importer.Diagnostic{}, parseDiags...), importer.ValidateManifest(&manifest)...)
	resp := importer.PreviewResponse{Manifest: &manifest, Diagnostics: diags, Stats: importer.StatsOf(&manifest)}
	if !needsCollisionLookup(manifest) {
		return resp
	}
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
	if !importer.IsEmptyStats(c.applied) {
		e.Store.Committed(ctx, UserID(userID))
	}
	return importer.CommitResponse{Applied: c.applied, Skipped: nonNil(c.collisions), Failed: c.failures, Diagnostics: nonNil(c.diags)}, nil
}

func (c *commit) run(ctx context.Context) error {
	steps := []func(context.Context) error{c.commitCommands, c.commitTimersAndTriggers, c.commitQuotes}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (c *commit) skipTakenNames(ctx context.Context) error {
	if err := c.skipCollisions(ctx); err != nil {
		return err
	}
	return c.skipRecipeNames(ctx)
}

func (c *commit) skipRecipeNames(ctx context.Context) error {
	if len(c.manifest.Commands) == 0 {
		return nil
	}
	left, err := c.store.RecipeLeftNames(ctx, c.userID)
	if err != nil {
		return err
	}
	taken := importer.FindCollisions(slices.Collect(maps.Keys(left)), &importer.Manifest{Commands: c.manifest.Commands})
	c.skip(slices.DeleteFunc(taken, func(ref importer.CollisionRef) bool { return c.skipCommands[ref.Name] }))
	return nil
}

func (c *commit) skipCollisions(ctx context.Context) error {
	if c.overwrite || !needsCollisionLookup(c.manifest) {
		return nil
	}
	names, err := c.store.CommandNames(ctx, c.userID)
	if err != nil {
		return err
	}
	c.skip(importer.FindCollisions(names, &c.manifest))
	return nil
}

func (c *commit) skip(refs []importer.CollisionRef) {
	c.collisions = append(c.collisions, refs...)
	for _, ref := range refs {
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

func (c *commit) pendingCommands() []int {
	return slices.DeleteFunc(c.eligible("commands", len(c.manifest.Commands)), func(idx int) bool {
		return c.skipCommands[importer.NormalizeName(c.manifest.Commands[idx].Name)]
	})
}

func (c *commit) failPendingCommands() {
	for _, idx := range c.pendingCommands() {
		c.failures = append(c.failures, importer.FailedItem{Kind: importer.FailedCommand, Name: importer.NormalizeName(c.manifest.Commands[idx].Name), Reason: importer.ReasonModule})
	}
}

func (c *commit) commitCommands(ctx context.Context) error {
	if err := c.skipTakenNames(ctx); err != nil {
		c.diags = append(c.diags, importer.ErrDiag(-1, importer.CodeCollisionLookupFailed, errText(err)))
		c.failPendingCommands()
		return nil
	}
	for _, idx := range c.pendingCommands() {
		if err := c.upsertOne(ctx, idx, c.manifest.Commands[idx]); err != nil {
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

func (c *commit) blob(name string) map[string]any {
	for _, row := range c.modules {
		if row.Name == name {
			return decodeConfigs(row.Configs)
		}
	}
	return map[string]any{}
}

func (c *commit) patchModule(ctx context.Context, name string, configs map[string]any) error {
	_, revision := services.ModuleEditState(services.ModuleRow(c.modules, name))
	return c.store.PatchModule(ctx, c.userID, ModulePatch{Name: name, Revision: revision, Configs: configs})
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
}

func (c *commit) commitTimersAndTriggers(ctx context.Context) error {
	if len(c.manifest.Timers) == 0 && len(c.manifest.Triggers) == 0 {
		return nil
	}
	modules, err := c.store.Modules(ctx, c.userID)
	if err != nil {
		message := fmt.Sprintf("modules unavailable (%s); timers and triggers not imported", errText(err))
		c.diags = append(c.diags, importer.ErrDiag(-1, importer.CodeModuleReadFailed, message))
		c.failUnavailableModules()
		return nil
	}
	c.modules = modules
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
