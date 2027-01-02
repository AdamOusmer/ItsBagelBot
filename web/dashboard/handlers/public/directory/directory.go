// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package directory

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
)

const (
	categoryModule  = "Module"
	categoryBuiltin = "Built-in"
	disabledValue   = "off"
	configPerm      = "permission"

	spanishMinGrouped = 10000
)

var permLabels = map[catalog.Perm]string{
	catalog.PermEveryone: "Everyone", catalog.PermSub: "Subscribers", catalog.PermVIP: "VIPs",
	catalog.PermMod: "Moderators", catalog.PermLeadMod: "Lead moderators", catalog.PermBroadcaster: "Broadcaster",
}

var (
	nonAlnum   = regexp.MustCompile(`[^a-zA-Z0-9]+`)
	leadingTok = regexp.MustCompile(`^!?\S+`)
)

type Translate func(key string) string

type Command struct {
	Trigger      string   `json:"trigger"`
	Aliases      []string `json:"aliases"`
	Response     string   `json:"response"`
	Perm         string   `json:"perm"`
	Cooldown     uint     `json:"cooldown"`
	UserCooldown uint     `json:"userCooldown"`
	LiveOnly     bool     `json:"liveOnly"`
	Uses         string   `json:"uses"`
}

type Detail struct {
	Label string `json:"label"`
	Meta  string `json:"meta"`
}

type ModuleCommand struct {
	Label    string   `json:"label"`
	Meta     string   `json:"meta"`
	Perm     string   `json:"perm"`
	Aliases  []string `json:"aliases"`
	Cooldown int      `json:"cooldown"`
	LiveOnly bool     `json:"liveOnly"`
}

type Module struct {
	ID       string          `json:"id"`
	Label    string          `json:"label"`
	Category string          `json:"category"`
	Tagline  string          `json:"tagline"`
	Commands []ModuleCommand `json:"commands"`
	Events   []Detail        `json:"events"`
}

type Locale struct {
	Code string
	T    Translate
}

type text struct{ key, fallback string }

func (l Locale) text(s text) string {
	if value := l.T(s.key); value != s.key {
		return value
	}
	return s.fallback
}

func permLabel(locale Locale, perm catalog.Perm) string {
	return locale.text(text{"perm." + string(perm), permLabels[perm]})
}

func parsePerm(raw string, fallback catalog.Perm) catalog.Perm {
	if slices.Contains(catalog.Perms(), catalog.Perm(raw)) {
		return catalog.Perm(raw)
	}
	return fallback
}

func isUngroupedSpanish(tag language.Tag, count int64) bool {
	base, _ := tag.Base()
	if base.String() != "es" {
		return false
	}
	return count > -spanishMinGrouped && count < spanishMinGrouped
}

func formatCount(locale Locale, count int64) string {
	tag := language.Make(locale.Code)
	if isUngroupedSpanish(tag, count) {
		return strconv.FormatInt(count, 10)
	}
	return message.NewPrinter(tag).Sprintf("%d", count)
}

func listable(row projection.CommandView) bool {
	return row.IsActive && row.Name != "" && !catalog.IsBuiltinName(row.Name)
}

func bangAliases(names []string) []string {
	aliases := []string{}
	for _, alias := range names {
		if alias != "" {
			aliases = append(aliases, "!"+alias)
		}
	}
	return aliases
}

func commandOf(row projection.CommandView, locale Locale) Command {
	uses := ""
	if row.Uses != 0 {
		uses = formatCount(locale, row.Uses)
	}
	return Command{
		Trigger: "!" + row.Name, Aliases: bangAliases(row.Aliases), Response: row.Response,
		Perm: permLabel(locale, parsePerm(row.Perm, catalog.PermEveryone)), Cooldown: row.Cooldown, UserCooldown: row.UserCooldown,
		LiveOnly: row.StreamOnlineOnly, Uses: uses,
	}
}

func Commands(rows []projection.CommandView, locale Locale) []Command {
	out := []Command{}
	for _, row := range rows {
		if listable(row) {
			out = append(out, commandOf(row, locale))
		}
	}
	collator := collate.New(language.English)
	slices.SortStableFunc(out, func(a, b Command) int { return collator.CompareString(a.Trigger, b.Trigger) })
	return out
}

func asConfig(raw []byte) map[string]string {
	out := map[string]string{}
	var parsed map[string]any
	if json.Unmarshal(raw, &parsed) != nil {
		return out
	}
	for key, value := range parsed {
		switch typed := value.(type) {
		case nil:
			out[key] = ""
		case string:
			out[key] = typed
		case float64:
			out[key] = strconv.FormatFloat(typed, 'f', -1, 64)
		default:
			out[key] = fmt.Sprint(typed)
		}
	}
	return out
}

func activeReply(config map[string]string, enableKey string) bool {
	return enableKey == "" || config[enableKey] != disabledValue
}

func activeModule(byName map[string]projection.ModuleView, id string, fallback bool) bool {
	if row, ok := byName[id]; ok {
		return row.IsEnabled
	}
	return fallback
}

func triggerBase(trigger string) string {
	words := []string{}
	for _, word := range strings.Fields(trigger) {
		if !strings.HasPrefix(word, "<") && !strings.HasPrefix(word, "[") {
			words = append(words, word)
		}
	}
	return strings.ToLower(strings.Join(words, " "))
}

type context struct {
	def         catalog.ModuleDef
	config      map[string]string
	locale      Locale
	disabled    catalog.TriggerSet
	triggers    map[string][]string
	headEnabled map[string]bool
}

type display struct {
	label   string
	aliases []string
}

func summarySlug(trigger string) string {
	slug := nonAlnum.ReplaceAllString(strings.TrimPrefix(trigger, "!"), "_")
	slug = strings.TrimPrefix(slug, "_")
	return strings.TrimSuffix(slug, "_")
}

func (c *context) key(parts ...string) string {
	return strings.Join(append([]string{"modules", "catalog", c.def.ID}, parts...), ".")
}

func (c *context) off(trigger string) bool {
	_, disabled := c.disabled[trigger]
	return disabled
}

func (c *context) commandPerm(command catalog.CommandInfo) string {
	fallback := command.Perm
	if fallback == "" {
		fallback = catalog.PermEveryone
	}
	perm := fallback
	if command.PermKey != "" {
		perm = parsePerm(c.config[command.PermKey], fallback)
	}
	return permLabel(c.locale, perm)
}

func (c *context) ownedDisplay(command catalog.CommandInfo, owned []string) *display {
	active := []string{}
	for _, name := range owned {
		if !c.off(name) {
			active = append(active, name)
		}
	}
	c.headEnabled[owned[0]] = len(active) > 0
	if len(active) == 0 {
		return nil
	}
	label := command.Trigger
	if active[0] != owned[0] {
		label = leadingTok.ReplaceAllLiteralString(command.Trigger, "!"+active[0])
	}
	aliases := []string{}
	for _, alias := range active[1:] {
		aliases = append(aliases, "!"+alias)
	}
	return &display{label: label, aliases: aliases}
}

func (c *context) triggerDisplay(command catalog.CommandInfo) *display {
	if owned := c.triggers[command.Trigger]; len(owned) > 0 {
		return c.ownedDisplay(command, owned)
	}
	if enabled, known := c.headEnabled[catalog.NormalizeTrigger(command.Trigger)]; known && !enabled {
		return nil
	}
	return &display{label: command.Trigger, aliases: []string{}}
}

func (c *context) commandRow(command catalog.CommandInfo) (ModuleCommand, bool) {
	if !activeReply(c.config, command.EnableKey) {
		return ModuleCommand{}, false
	}
	shown := c.triggerDisplay(command)
	if shown == nil {
		return ModuleCommand{}, false
	}
	meta := c.locale.text(text{c.key("commands", summarySlug(command.Trigger)), command.Summary})
	return ModuleCommand{Label: shown.label, Meta: meta, Perm: c.commandPerm(command), Aliases: shown.aliases}, true
}

type replyField string

const (
	fieldLabel   replyField = "label"
	fieldTagline replyField = "tagline"
	fieldEvent   replyField = "event"
)

func (c *context) replyPart(reply catalog.Reply, field replyField) string {
	fallback := reply.Label
	switch field {
	case fieldTagline:
		fallback = reply.Tagline
	case fieldEvent:
		fallback = reply.Event
	}
	return c.locale.text(text{c.key("replies", reply.Key, string(field)), fallback})
}

func (c *context) replyHidden(reply catalog.Reply) bool {
	return reply.Command == "" || c.off(catalog.NormalizeTrigger(reply.Command)) || !activeReply(c.config, reply.EnableKey)
}

func (c *context) replyRow(reply catalog.Reply, seen map[string]bool) (ModuleCommand, bool) {
	if c.replyHidden(reply) {
		return ModuleCommand{}, false
	}
	base := "!" + reply.Command
	label := c.replyPart(reply, fieldLabel)
	trigger := base
	if strings.HasPrefix(strings.ToLower(label), strings.ToLower(base)) {
		trigger = label
	}
	if seen[triggerBase(base)] || seen[triggerBase(trigger)] {
		return ModuleCommand{}, false
	}
	seen[triggerBase(base)] = true
	seen[triggerBase(trigger)] = true
	return ModuleCommand{Label: trigger, Meta: c.replyPart(reply, fieldTagline), Perm: permLabel(c.locale, catalog.PermEveryone), Aliases: []string{}}, true
}

func (c *context) commandRows(seen map[string]bool) []ModuleCommand {
	rows := []ModuleCommand{}
	for _, command := range c.def.Commands {
		if row, ok := c.commandRow(command); ok {
			rows = append(rows, row)
		}
		seen[triggerBase(command.Trigger)] = true
	}
	return rows
}

func (c *context) replyRows(seen map[string]bool) []ModuleCommand {
	rows := []ModuleCommand{}
	for _, reply := range c.def.Replies {
		if row, ok := c.replyRow(reply, seen); ok {
			rows = append(rows, row)
		}
	}
	return rows
}

func catalogCommands(def catalog.ModuleDef, config map[string]string, locale Locale) []ModuleCommand {
	c := &context{
		def: def, config: config, locale: locale, disabled: catalog.ParseDisabledTriggers(config[catalog.DisabledTriggersKey]),
		triggers: map[string][]string{}, headEnabled: map[string]bool{},
	}
	for _, row := range def.CommandTriggerMap() {
		c.triggers[row.Trigger] = row.Names
	}
	seen := map[string]bool{}
	return append(c.commandRows(seen), c.replyRows(seen)...)
}

func catalogEntry(def catalog.ModuleDef, byName map[string]projection.ModuleView, locale Locale) []Module {
	if !activeModule(byName, def.ID, def.DefaultEnabled) {
		return nil
	}
	config := asConfig(byName[def.ID].Configs)
	c := &context{def: def, locale: locale}
	events := []Detail{}
	for _, reply := range def.Replies {
		if activeReply(config, reply.EnableKey) && reply.Command == "" {
			events = append(events, Detail{Label: c.replyPart(reply, fieldLabel), Meta: c.replyPart(reply, fieldEvent)})
		}
	}
	return []Module{{
		ID: def.ID, Label: locale.text(text{c.key("label"), def.Label}), Category: categoryModule,
		Tagline: locale.text(text{c.key("tagline"), def.Tagline}), Commands: catalogCommands(def, config, locale), Events: events,
	}}
}

func builtinEntry(def catalog.BuiltinCommand, byName map[string]projection.ModuleView, locale Locale) []Module {
	if !activeModule(byName, def.ID, def.DefaultActive) {
		return nil
	}
	config := asConfig(byName[def.ID].Configs)
	summary := locale.text(text{"builtinDirectory." + def.ID + ".summary", def.Summary})
	return []Module{{
		ID: def.ID, Label: locale.text(text{"builtinDirectory." + def.ID + ".label", def.Label}), Category: categoryBuiltin, Tagline: summary,
		Commands: []ModuleCommand{{
			Label: "!" + def.ID, Meta: summary, Perm: permLabel(locale, parsePerm(config[configPerm], def.DefaultPerm)),
			Aliases: bangAliases(def.Aliases), Cooldown: def.DefaultCooldown, LiveOnly: def.LiveOnly,
		}},
		Events: []Detail{},
	}}
}

func Modules(rows []projection.ModuleView, locale Locale) []Module {
	byName := make(map[string]projection.ModuleView, len(rows))
	for _, row := range rows {
		byName[row.Name] = row
	}
	out := []Module{}
	for _, def := range catalog.Modules() {
		if !def.Hidden && def.Toggleable() {
			out = append(out, catalogEntry(def, byName, locale)...)
		}
	}
	for _, def := range catalog.BuiltinCommands() {
		out = append(out, builtinEntry(def, byName, locale)...)
	}
	collator := collate.New(language.English)
	slices.SortStableFunc(out, func(a, b Module) int {
		return cmp.Or(collator.CompareString(a.Category, b.Category), collator.CompareString(a.Label, b.Label))
	})
	return out
}
