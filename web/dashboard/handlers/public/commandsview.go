// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/handlers/public/directory"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
)

const builtinCategory = "Built-in"

type commandKind string

const (
	kindAll     commandKind = "all"
	kindCustom  commandKind = "custom"
	kindModule  commandKind = "module"
	kindBuiltin commandKind = "builtin"
)

type msgKey string

type rowSpec struct {
	trigger, response, perm, source string
	aliases                         []string
	kind                            commandKind
}

type cmRow struct {
	Trigger, Aliases, Response, Perm, Search, Uses, Announce string
	Kind                                                     commandKind
	CooldownTitle, UserCooldownTitle, UserCooldownShort      string
	Cooldown, UserCooldown                                   uint
	LiveOnly                                                 bool
}

type cmGroup struct {
	Key, Title, Tagline string
	Rows                []cmRow
	Index               int
}

type cmModule struct {
	Key, Label, Tagline, Meta string
	Enabled                   bool
}

type cmView struct {
	kit.Frame
	ChannelName, TitleSize, Summary, CreatorCode, Heading string
	TitleWords                                            []string
	Degraded                                              bool
	Filters                                               []map[string]any
	Groups                                                []cmGroup
	Total                                                 int
	NoneTitle, MatchTitle                                 string
	Modules                                               []cmModule
	ModuleCount                                           int
	Config                                                any
}

type cmBuilder struct {
	r *web.Request
}

func (b cmBuilder) t(key msgKey, pairs ...string) string {
	return middleware.Translate(b.r, "public.commands."+string(key), pairs...)
}

type cmFilter struct {
	id             commandKind
	label, heading string
}

func (b cmBuilder) filters() []cmFilter {
	return []cmFilter{
		{kindAll, b.t("filterAll"), b.t("filterAllHeading")},
		{kindCustom, b.t("filterCustom"), b.t("filterCustomHeading")},
		{kindModule, b.t("filterModule"), b.t("filterModuleHeading")},
		{kindBuiltin, b.t("filterBuiltin"), b.t("filterBuiltinHeading")},
	}
}

func (b cmBuilder) row(spec rowSpec) cmRow {
	joined := strings.Join(spec.aliases, " ")
	return cmRow{
		Trigger: spec.trigger, Aliases: joined, Response: spec.response, Perm: spec.perm, Kind: spec.kind,
		Search:   strings.ToLower(strings.Join([]string{spec.trigger, joined, spec.response, spec.source}, " ")),
		Announce: b.t("copiedAnnounce", "trigger", spec.trigger),
	}
}

func (b cmBuilder) customRow(command directory.Command) cmRow {
	row := b.row(rowSpec{trigger: command.Trigger, aliases: command.Aliases, response: command.Response, perm: command.Perm, kind: kindCustom, source: b.t("filterCustom")})
	row.Cooldown, row.UserCooldown, row.LiveOnly = command.Cooldown, command.UserCooldown, command.LiveOnly
	if command.Cooldown > 0 {
		row.CooldownTitle = b.t("cooldownSeconds", "n", strconv.Itoa(int(command.Cooldown)))
	}
	if command.UserCooldown > 0 {
		n := strconv.Itoa(int(command.UserCooldown))
		row.UserCooldownTitle, row.UserCooldownShort = b.t("userCooldownSeconds", "n", n), b.t("userCooldownShort", "n", n)
	}
	if command.Uses != "" {
		row.Uses = b.t("uses", "count", command.Uses)
	}
	return row
}

func (b cmBuilder) moduleRow(module directory.Module, command directory.ModuleCommand) cmRow {
	kind, source := kindModule, module.Label
	if module.Category == builtinCategory {
		kind, source = kindBuiltin, b.t("filterBuiltin")
	}
	row := b.row(rowSpec{trigger: command.Label, aliases: command.Aliases, response: command.Meta, perm: command.Perm, kind: kind, source: source})
	row.LiveOnly = command.LiveOnly
	if command.Cooldown > 0 {
		row.Cooldown = uint(command.Cooldown)
		row.CooldownTitle = b.t("cooldownSeconds", "n", strconv.Itoa(command.Cooldown))
	}
	return row
}

func sortedModules(modules []directory.Module) []directory.Module {
	sorted := slices.Clone(modules)
	slices.SortStableFunc(sorted, func(a, c directory.Module) int {
		return strings.Compare(strings.ToLower(a.Label), strings.ToLower(c.Label))
	})
	return sorted
}

func (b cmBuilder) moduleRows(module directory.Module) []cmRow {
	rows := make([]cmRow, 0, len(module.Commands))
	for _, command := range module.Commands {
		rows = append(rows, b.moduleRow(module, command))
	}
	return rows
}

func withRows(groups []cmGroup) []cmGroup {
	kept := groups[:0]
	for _, group := range groups {
		if len(group.Rows) > 0 {
			group.Index = len(kept)
			kept = append(kept, group)
		}
	}
	return kept
}

func (b cmBuilder) groups(page commandsDirectory) ([]cmGroup, int) {
	custom := cmGroup{Key: string(kindCustom), Title: b.t("filterCustomHeading")}
	for _, command := range page.Commands {
		custom.Rows = append(custom.Rows, b.customRow(command))
	}
	builtin := cmGroup{Key: string(kindBuiltin), Title: b.t("filterBuiltinHeading")}
	groups := []cmGroup{custom}
	total := len(custom.Rows)
	for _, module := range sortedModules(page.Modules) {
		rows := b.moduleRows(module)
		total += len(rows)
		if module.Category == builtinCategory {
			builtin.Rows = append(builtin.Rows, rows...)
			continue
		}
		groups = append(groups, cmGroup{Key: module.ID, Title: module.Label, Tagline: module.Tagline, Rows: rows})
	}
	slices.SortStableFunc(builtin.Rows, func(a, c cmRow) int { return strings.Compare(a.Trigger, c.Trigger) })
	return withRows(append(groups, builtin)), total
}

func (b cmBuilder) count(key msgKey, n int) string {
	return b.t(key, "count", strconv.Itoa(n))
}

func (b cmBuilder) pluralCount(one, many msgKey, n int) string {
	if n == 1 {
		return b.count(one, n)
	}
	return b.count(many, n)
}

func (b cmBuilder) summary(page commandsDirectory, total int) string {
	things := b.count("summaryThings", total)
	if total == 1 {
		things = b.count("summaryOneThing", 1)
	}
	return b.t("summary",
		"commands", b.pluralCount("summaryOneCommand", "summaryManyCommands", len(page.Commands)),
		"modules", b.pluralCount("summaryOneModule", "summaryManyModules", len(page.Modules)),
		"total", things)
}

func (b cmBuilder) modules(modules []directory.Module) []cmModule {
	sorted := sortedModules(modules)
	slices.SortStableFunc(sorted, func(a, c directory.Module) int {
		return b2i(a.Category == builtinCategory) - b2i(c.Category == builtinCategory)
	})
	out := make([]cmModule, 0, len(sorted))
	for _, module := range sorted {
		n := len(module.Commands)
		item := cmModule{Key: module.ID, Label: module.Label, Tagline: module.Tagline, Enabled: n > 0, Meta: b.t("moduleAuto")}
		if module.Category == builtinCategory {
			item.Key = string(kindBuiltin)
		}
		if n > 0 {
			item.Meta = b.pluralCount("moduleCount", "moduleCountMany", n)
		}
		out = append(out, item)
	}
	return out
}

func b2i(flag bool) int {
	if flag {
		return 1
	}
	return 0
}

func (b cmBuilder) config() map[string]any {
	headings := map[string]string{}
	for _, filter := range b.filters() {
		headings[string(filter.id)] = filter.heading
	}
	return map[string]any{"headings": headings, "noMatches": b.t("noMatches", "query", "{query}")}
}

func kindCount(groups []cmGroup, kind commandKind) int {
	count := 0
	for _, group := range groups {
		for _, row := range group.Rows {
			if row.Kind == kind {
				count++
			}
		}
	}
	return count
}

func (b cmBuilder) filterOptions(groups []cmGroup, total int) []map[string]any {
	filters := b.filters()
	options := make([]map[string]any, 0, len(filters))
	for _, filter := range filters {
		count := total
		if filter.id != kindAll {
			count = kindCount(groups, filter.id)
		}
		options = append(options, map[string]any{"Value": string(filter.id), "Label": filter.label, "Count": count})
	}
	return options
}

func creatorCode(code *string) string {
	if code == nil {
		return ""
	}
	return strings.TrimSpace(*code)
}

func (b cmBuilder) view(page commandsDirectory) cmView {
	groups, total := b.groups(page)
	filters := b.filters()
	options := b.filterOptions(groups, total)
	creator := creatorCode(page.CreatorCode)
	return cmView{
		Frame: kit.Frame{Page: "commands"}, ChannelName: page.ChannelName, TitleWords: strings.Split(page.ChannelName, " "), TitleSize: titleSize(page.ChannelName),
		Summary: b.summary(page, total), CreatorCode: creator, Degraded: page.Degraded, Filters: options, Groups: groups, Total: total,
		Heading: filters[0].heading + " · " + strconv.Itoa(total), NoneTitle: b.t("noCommands"), MatchTitle: b.t("noMatches", "query", ""),
		Modules: b.modules(page.Modules), ModuleCount: len(page.Modules), Config: kit.ConfigJSON(b.config()),
	}
}

func (b cmBuilder) head(channelName string) head.Head {
	ctx := []string{"channel", channelName}
	return kit.PageHead{
		Title: b.t("pageTitle", ctx...), Description: b.t("pageDescription", ctx...),
		URL: commandsSite + b.r.PathValue("channel"),
	}.Head()
}
