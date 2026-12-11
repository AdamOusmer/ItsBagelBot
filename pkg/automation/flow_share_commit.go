// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

func fsFirstPassDefinition(def Definition) Definition {
	raw := fsToMap(def)
	raw["actions"] = fsMapActions(fsList(raw["actions"]), "actions", func(action map[string]any, path string) map[string]any {
		if fsRunNeedsSetup(action) {
			return fsSetupRunPlaceholder()
		}
		if fsStr(action["type"]) == "run" {
			return map[string]any{"type": "stop", "enabled": false}
		}
		return action
	})
	out, _ := fsToDefinition(raw)
	return out
}

func fsHasRuns(def Definition) bool {
	found := false
	fsMapActions(fsList(fsToMap(def)["actions"]), "actions", func(action map[string]any, path string) map[string]any {
		if fsStr(action["type"]) == "run" && !fsRunNeedsSetup(action) {
			found = true
		}
		return action
	})
	return found
}

func fsLinkedDefinition(def Definition, ids map[string]string) Definition {
	raw := fsToMap(def)
	raw["actions"] = fsMapActions(fsList(raw["actions"]), "actions", func(action map[string]any, path string) map[string]any {
		if fsStr(action["type"]) != "run" {
			return action
		}
		if fsRunNeedsSetup(action) {
			return fsSetupRunPlaceholder()
		}
		params, _ := fsIsObject(action["params"])
		id, ok := ids[fsStr(params["automation_id"])]
		if !ok {
			return nil
		}
		return map[string]any{"type": "run", "params": map[string]any{"automation_id": id}}
	})
	out, _ := fsToDefinition(fsCompactDefinition(raw))
	return out
}

func fsPreviewOf(deps FlowCommitDeps, def Definition, name string) string {
	if deps.Preview == nil {
		return ""
	}
	return deps.Preview(def, name)
}

func fsFinalLanding(def Definition) (landing, target string) {
	layer := ClassifyFlow(def)
	switch layer.Layer {
	case "command":
		return "command", layer.Command.Name
	case "alert":
		return "alert", string(layer.Alert)
	default:
		return "automation", ""
	}
}

func fsOutcomeBase(entry FlowImportEntry, status string) FlowImportResult {
	return FlowImportResult{
		Index: entry.Index, SourceName: entry.SourceName, Name: entry.Name, Renamed: entry.Renamed,
		Status: status, Landing: entry.Landing, Target: entry.Target, Issues: entry.Issues, Setup: entry.Setup,
	}
}

func fsCreateEntry(entry FlowImportEntry, deps FlowCommitDeps) FlowWriteResult {
	def := fsFirstPassDefinition(*entry.Definition)
	preview := fsPreviewOf(deps, def, entry.Name)
	return deps.Write(FlowWrite{Name: entry.Name, Enabled: false, Definition: def, Preview: preview})
}

type fsCreated struct {
	Entry    FlowImportEntry
	ID       string
	Revision int64
}

func fsLinkEntry(item fsCreated, ids map[string]string, deps FlowCommitDeps) FlowImportResult {
	entry, id, revision := item.Entry, item.ID, item.Revision
	def := fsLinkedDefinition(*entry.Definition, ids)
	preview := fsPreviewOf(deps, def, entry.Name)
	write := FlowWrite{ID: id, ExpectedRevision: revision, Name: entry.Name, Enabled: false, Definition: def, Preview: preview}
	linked := deps.Write(write)
	if linked.OK {
		r := fsOutcomeBase(entry, "created")
		r.ID = linked.ID
		r.Landing, r.Target = fsFinalLanding(def)
		return r
	}
	var setup []SetupNote
	for _, n := range entry.Setup {
		if n.Code != SetupCodeRunLinked {
			setup = append(setup, n)
		}
	}
	setup = append(setup, SetupNote{Code: SetupCodeLinkFailed, Path: "actions"})
	r := fsOutcomeBase(entry, "created")
	r.ID = id
	r.Setup = setup
	return r
}

func fsDroppedLinkNotes(entry FlowImportEntry, ids map[string]string) FlowImportEntry {
	var notes []SetupNote
	fsMapDefinitionActions(fsToMap(*entry.Definition), func(action map[string]any, path string) map[string]any {
		if note := fsRunRemovedNote(action, path, ids); note != nil {
			notes = append(notes, *note)
		}
		return action
	})
	if len(notes) == 0 {
		return entry
	}
	dropped := map[string]bool{}
	for _, n := range notes {
		dropped[n.Path] = true
	}
	var kept []SetupNote
	for _, n := range entry.Setup {
		if n.Code != SetupCodeRunLinked || !dropped[n.Path] {
			kept = append(kept, n)
		}
	}
	entry.Setup = append(kept, notes...)
	return entry
}

func fsRunRemovedNote(action map[string]any, path string, ids map[string]string) *SetupNote {
	if fsStr(action["type"]) != "run" || fsRunNeedsSetup(action) {
		return nil
	}
	params, _ := fsIsObject(action["params"])
	if _, ok := ids[fsStr(params["automation_id"])]; ok {
		return nil
	}
	return &SetupNote{Code: SetupCodeRunRemoved, Path: path}
}

type fsCommitState struct {
	Results map[int]FlowImportResult
	Created []fsCreated
	IDs     map[string]string
}

func CommitFlowImport(entries []FlowImportEntry, deps FlowCommitDeps) []FlowImportResult {
	state := &fsCommitState{Results: map[int]FlowImportResult{}, IDs: map[string]string{}}
	for _, entry := range entries {
		if entry.Status != "ready" {
			state.Results[entry.Index] = fsOutcomeBase(entry, entry.Status)
			continue
		}
		fsCommitReadyEntry(entry, deps, state)
	}
	for _, item := range state.Created {
		entry := fsDroppedLinkNotes(item.Entry, state.IDs)
		state.Results[entry.Index] = fsFinalizeCreated(entry, item, state.IDs, deps)
	}
	out := make([]FlowImportResult, len(entries))
	for i, entry := range entries {
		out[i] = state.Results[entry.Index]
	}
	return out
}

func fsCommitReadyEntry(entry FlowImportEntry, deps FlowCommitDeps, state *fsCommitState) {
	written := fsCreateEntry(entry, deps)
	switch {
	case !written.OK:
		r := fsOutcomeBase(entry, "failed")
		r.Issues = written.Issues
		state.Results[entry.Index] = r
	case entry.Landing == "automation" && written.ID != "":
		state.IDs[entry.Ref] = written.ID
		state.Created = append(state.Created, fsCreated{Entry: entry, ID: written.ID, Revision: written.Revision})
	default:
		state.Results[entry.Index] = fsOutcomeBase(entry, "created")
	}
}

func fsFinalizeCreated(entry FlowImportEntry, item fsCreated, ids map[string]string, deps FlowCommitDeps) FlowImportResult {
	if fsHasRuns(*entry.Definition) {
		return fsLinkEntry(fsCreated{Entry: entry, ID: item.ID, Revision: item.Revision}, ids, deps)
	}
	final := fsOutcomeBase(entry, "created")
	final.ID = item.ID
	return final
}
