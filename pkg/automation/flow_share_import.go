// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"slices"
	"strconv"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

func fsEmptied(entry FlowImportEntry, status string, issues []Issue) FlowImportEntry {
	entry.Status = status
	entry.Issues = issues
	entry.Setup = nil
	entry.Definition = nil
	entry.Ref = ""
	return entry
}

type fsClaims struct {
	Slots    int
	Names    map[string]bool
	Commands map[string]bool
	Alerts   map[string]bool
}

func fsSlotsFor(count int) int {
	slots := domain.MaxAutomationsPerChannel - count
	if slots < 0 {
		return 0
	}
	return slots
}

func fsClaimsFrom(ctx FlowImportContext) *fsClaims {
	names := map[string]bool{}
	for _, n := range ctx.Names {
		names[strings.ToLower(n)] = true
	}
	commands := map[string]bool{}
	for _, c := range ctx.Commands {
		commands[domain.NormalizeCommandName(c)] = true
	}
	alerts := map[string]bool{}
	for _, a := range ctx.Alerts {
		alerts[a] = true
	}
	return &fsClaims{Slots: fsSlotsFor(ctx.Count), Names: names, Commands: commands, Alerts: alerts}
}

func fsSuffixed(base string, n int) string {
	tail := " (" + strconv.Itoa(n) + ")"
	room := domain.MaxNameLength - len([]rune(tail))
	if room < 0 {
		room = 0
	}
	baseRunes := []rune(base)
	if len(baseRunes) > room {
		baseRunes = baseRunes[:room]
	}
	return strings.TrimSpace(string(baseRunes)) + tail
}

func fsUniqueName(base string, taken map[string]bool) string {
	candidate := base
	for n := 2; taken[strings.ToLower(candidate)]; n++ {
		candidate = fsSuffixed(base, n)
	}
	taken[strings.ToLower(candidate)] = true
	return candidate
}

func fsShadowedNotes(names []string) []SetupNote {
	out := make([]SetupNote, len(names))
	for i, n := range names {
		out[i] = SetupNote{Code: SetupCodeCommandInUse, Path: "trigger.params.name", Detail: n}
	}
	return out
}

func fsLandAutomation(entry FlowImportEntry, claims *fsClaims) FlowImportEntry {
	landing := entry
	landing.Landing = "automation"
	actionsJSON, _ := codec.Marshal(entry.Definition.Actions)
	if tmpl.HasPlain(string(actionsJSON), "count", "uses") {
		return fsEmptied(landing, "invalid", []Issue{{Path: "definition.actions", Code: "uses_token"}})
	}
	if claims.Slots <= 0 {
		return fsEmptied(landing, "over_limit", nil)
	}
	def := *entry.Definition
	leftNames := domain.LeftCommandNames(def)
	for i, n := range leftNames {
		leftNames[i] = domain.NormalizeCommandName(n)
	}
	if fsAnyClaimed(claims.Commands, leftNames) {
		return fsEmptied(landing, "conflict", []Issue{{Path: "left_command", Code: domain.CodeCommandExists}})
	}
	fsClaimAll(claims.Commands, leftNames)
	claims.Slots--
	name := fsUniqueName(entry.Name, claims.Names)
	shadowed := slices.DeleteFunc(domain.TriggerCommandNames(def), func(c string) bool { return !claims.Commands[c] })
	landing.Name = name
	landing.Renamed = name != entry.SourceName
	landing.Setup = append(append([]SetupNote{}, entry.Setup...), fsShadowedNotes(shadowed)...)
	return landing
}

func fsLandCommand(entry FlowImportEntry, command SimpleCommand, claims *fsClaims) FlowImportEntry {
	names := make([]string, 0, 1+len(command.Aliases))
	names = append(names, strings.ToLower(command.Name))
	for _, a := range command.Aliases {
		names = append(names, strings.ToLower(a))
	}
	landing := entry
	landing.Landing = "command"
	landing.Target = command.Name
	landing.Name = "!" + command.Name
	if fsAnyClaimed(claims.Commands, names) {
		return fsEmptied(landing, "conflict", []Issue{{Path: "trigger.params.name", Code: domain.CodeCommandExists}})
	}
	fsClaimAll(claims.Commands, names)
	return landing
}

func fsAnyClaimed(claimed map[string]bool, names []string) bool {
	return slices.ContainsFunc(names, func(n string) bool { return claimed[n] })
}

func fsClaimAll(claimed map[string]bool, names []string) {
	for _, n := range names {
		claimed[n] = true
	}
}

func fsLandAlert(entry FlowImportEntry, alert AlertKey, claims *fsClaims) FlowImportEntry {
	landing := entry
	landing.Landing = "alert"
	landing.Target = string(alert)
	if claims.Alerts[string(alert)] {
		return fsEmptied(landing, "conflict", []Issue{{Path: "trigger", Code: "alert_exists"}})
	}
	claims.Alerts[string(alert)] = true
	return landing
}

func fsLandEntry(entry FlowImportEntry, claims *fsClaims) FlowImportEntry {
	if entry.Status != "ready" {
		return entry
	}
	layer := ClassifyFlow(*entry.Definition)
	switch layer.Layer {
	case "command":
		return fsLandCommand(entry, layer.Command, claims)
	case "alert":
		return fsLandAlert(entry, layer.Alert, claims)
	default:
		return fsLandAutomation(entry, claims)
	}
}

func fsRunNeedsSetup(action map[string]any) bool {
	if fsStr(action["type"]) != "run" {
		return false
	}
	enabled, ok := action["enabled"].(bool)
	if !ok || enabled {
		return false
	}
	params, _ := fsIsObject(action["params"])
	return fsStr(params["automation_id"]) == setupRunTarget
}

func fsDeadRunCode(action map[string]any, landedByRef map[string]*FlowImportEntry) string {
	params, _ := fsIsObject(action["params"])
	target := landedByRef[fsStr(params["automation_id"])]
	if target == nil || target.Status != "ready" {
		return "run_removed"
	}
	if target.Landing == "automation" {
		return ""
	}
	return "run_target_simple"
}

func fsRunVerdict(action map[string]any, path string, landed map[string]*FlowImportEntry, noted map[string]bool) (*SetupNote, bool) {
	if fsRunNeedsSetup(action) {
		if noted[path] {
			return nil, true
		}
		return &SetupNote{Code: SetupCodeRunTarget, Path: path}, true
	}
	if fsStr(action["type"]) != "run" {
		return nil, true
	}
	code := fsDeadRunCode(action, landed)
	if code == "" {
		return nil, true
	}
	return &SetupNote{Code: SetupCode(code), Path: path}, false
}

func fsDropDeadRuns(entry FlowImportEntry, landedByRef map[string]*FlowImportEntry) (FlowImportEntry, bool) {
	if entry.Status != "ready" {
		return entry, false
	}
	var notes []SetupNote
	noted := map[string]bool{}
	for _, n := range entry.Setup {
		noted[n.Path] = noted[n.Path] || n.Code == SetupCodeRunTarget
	}
	raw := fsMapDefinitionActions(fsToMap(*entry.Definition), func(action map[string]any, path string) map[string]any {
		note, keep := fsRunVerdict(action, path, landedByRef, noted)
		if note != nil {
			notes = append(notes, *note)
		}
		if !keep {
			return nil
		}
		return action
	})
	if len(notes) == 0 {
		return entry, false
	}
	def, _ := fsToDefinition(fsCompactDefinition(raw))
	entry.Definition = &def
	entry.Setup = append(append([]SetupNote{}, entry.Setup...), notes...)
	return entry, true
}

func fsLandedIndex(candidates, landed []FlowImportEntry) map[string]*FlowImportEntry {
	out := map[string]*FlowImportEntry{}
	for i, c := range candidates {
		if c.Ref != "" {
			l := landed[i]
			out[c.Ref] = &l
		}
	}
	return out
}

func fsNoteLinks(entry FlowImportEntry, landedByRef map[string]*FlowImportEntry) FlowImportEntry {
	if entry.Status != "ready" {
		return entry
	}
	var notes []SetupNote
	fsMapDefinitionActions(fsToMap(*entry.Definition), func(action map[string]any, path string) map[string]any {
		if fsStr(action["type"]) == "run" && !fsRunNeedsSetup(action) {
			params, _ := fsIsObject(action["params"])
			detail := ""
			if target := landedByRef[fsStr(params["automation_id"])]; target != nil {
				detail = target.Name
			}
			notes = append(notes, SetupNote{Code: SetupCodeRunLinked, Path: path, Detail: detail})
		}
		return action
	})
	entry.Setup = append(append([]SetupNote{}, entry.Setup...), notes...)
	return entry
}

func fsOwnedNamesAcross(entries []FlowImportEntry, countdown bool) map[string]bool {
	owned := map[string]bool{}
	for _, entry := range entries {
		if entry.Status != "ready" {
			continue
		}
		var names []string
		if countdown {
			names = domain.OwnedCountdownNames(*entry.Definition)
		} else {
			names = domain.OwnedCooldownNames(*entry.Definition)
		}
		for _, n := range names {
			owned[strings.ToLower(n)] = true
		}
	}
	return owned
}

type fsTimerOwners struct {
	Cooldowns  map[string]bool
	Countdowns map[string]bool
}

var fsTimerOwnerGroups = map[string]string{
	"cooldown_add":   "cooldowns",
	"countdown_add":  "countdowns",
	"countdown_stop": "countdowns",
	"cooldown_reset": "cooldowns",
}

func fsUnownedTimerNote(action map[string]any, path string, owners fsTimerOwners) *SetupNote {
	group, ok := fsTimerOwnerGroups[fsStr(action["type"])]
	if !ok {
		return nil
	}
	params, _ := fsIsObject(action["params"])
	name := fsStr(params["name"])
	if name == "" {
		return nil
	}
	owned := owners.Cooldowns
	if group == "countdowns" {
		owned = owners.Countdowns
	}
	if owned[strings.ToLower(name)] {
		return nil
	}
	return &SetupNote{Code: SetupCodeTimerUnowned, Path: path, Detail: name}
}

func fsNoteUnownedTimers(entry FlowImportEntry, owners fsTimerOwners) FlowImportEntry {
	if entry.Status != "ready" {
		return entry
	}
	var notes []SetupNote
	fsMapDefinitionActions(fsToMap(*entry.Definition), func(action map[string]any, path string) map[string]any {
		if note := fsUnownedTimerNote(action, path, owners); note != nil {
			notes = append(notes, *note)
		}
		return action
	})
	if len(notes) == 0 {
		return entry
	}
	entry.Setup = append(append([]SetupNote{}, entry.Setup...), notes...)
	return entry
}

func fsSettleLandings(candidates []FlowImportEntry, ctx FlowImportContext) []FlowImportEntry {
	current := candidates
	for {
		claims := fsClaimsFrom(ctx)
		landed := make([]FlowImportEntry, len(current))
		for i, e := range current {
			landed[i] = fsLandEntry(e, claims)
		}
		byRef := fsLandedIndex(current, landed)
		next := make([]FlowImportEntry, len(current))
		changed := false
		for i, e := range current {
			updated, didChange := fsDropDeadRuns(e, byRef)
			next[i] = updated
			changed = changed || didChange
		}
		if !changed {
			return fsFinishLandings(landed, byRef)
		}
		current = next
	}
}

func fsFinishLandings(landed []FlowImportEntry, byRef map[string]*FlowImportEntry) []FlowImportEntry {
	linked := make([]FlowImportEntry, len(landed))
	for i, e := range landed {
		linked[i] = fsNoteLinks(e, byRef)
	}
	owners := fsTimerOwners{Cooldowns: fsOwnedNamesAcross(linked, false), Countdowns: fsOwnedNamesAcross(linked, true)}
	result := make([]FlowImportEntry, len(linked))
	for i, e := range linked {
		result[i] = fsNoteUnownedTimers(e, owners)
	}
	return result
}

func fsSelected(selected []int, index int) bool {
	if selected == nil {
		return true
	}
	for _, s := range selected {
		if s == index {
			return true
		}
	}
	return false
}

func PlanFlowImport(text string, ctx FlowImportContext, selected []int) FlowImportPlan {
	value, issues := fsParseJSON(text)
	if len(issues) > 0 {
		return FlowImportPlan{OK: false, Issues: issues}
	}
	if issues := fsFileLevelIssues(value); len(issues) > 0 {
		return FlowImportPlan{OK: false, Issues: issues}
	}
	obj, _ := fsIsObject(value)
	flowsRaw, _ := obj["flows"].([]any)
	seenRefs := map[string]bool{}
	rawEntries := make([]FlowImportEntry, len(flowsRaw))
	for i, raw := range flowsRaw {
		rawEntries[i] = fsParseEntry(raw, i, seenRefs)
	}
	candidates := make([]FlowImportEntry, len(rawEntries))
	for i, entry := range fsNeutralEntries(rawEntries) {
		if entry.Status == "ready" && !fsSelected(selected, entry.Index) {
			candidates[i] = fsEmptied(entry, "skipped", nil)
		} else {
			candidates[i] = entry
		}
	}
	return FlowImportPlan{OK: true, Entries: fsSettleLandings(candidates, ctx), Slots: fsSlotsFor(ctx.Count)}
}

func fsSplitSetup(notes []SetupNote) (setup, review []SetupNote) {
	for _, n := range notes {
		if NeedsSetup(n) {
			setup = append(setup, n)
		} else {
			review = append(review, n)
		}
	}
	return
}

func FlowImportView(entry FlowImportEntry) FlowImportEntryView {
	setup, review := fsSplitSetup(entry.Setup)
	return FlowImportEntryView{
		Index: entry.Index, SourceName: entry.SourceName, Name: entry.Name, Renamed: entry.Renamed,
		Status: entry.Status, Landing: entry.Landing, Target: entry.Target,
		Issues: entry.Issues, Setup: setup, Review: review,
	}
}

func FlowResultView(result FlowImportResult) FlowImportResultView {
	setup, review := fsSplitSetup(result.Setup)
	result.Setup = setup
	return FlowImportResultView{FlowImportResult: result, Review: review}
}
