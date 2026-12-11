// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"math"
	"slices"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	flow "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/services"
)

const (
	maxEditorPayloadBytes = 4 * domain.MaxDefinitionBytes
	maxText               = 4096
	maxIdentifier         = 64
	maxFlowName           = 200
	maxRefText            = 128
)

type saveRequest struct {
	Flow           flow.Flow
	Ref            *flow.FlowRef
	ExpectedRev    string
	HasExpectedRev bool
	ConfirmUpgrade bool
}

type lowered struct {
	request    saveRequest
	definition domain.Definition
	preview    string
}

func isText(value any, max int) (string, bool) {
	text, ok := value.(string)
	return text, ok && importer.UTF16Len(text) <= max
}

func configOf(value any) (flow.FlowConfig, bool) {
	raw, ok := value.(map[string]any)
	if !ok {
		return nil, false
	}
	for _, entry := range raw {
		switch entry.(type) {
		case string, float64, bool:
		default:
			return nil, false
		}
	}
	return flow.FlowConfig(raw), true
}

func numberOr0(value any) float64 {
	var n float64
	switch v := value.(type) {
	case float64:
		n = v
	case string:
		n, _ = forms.JSNumber(v)
	case bool:
		if v {
			n = 1
		}
	case []any:
		n = singleElementNumber(v)
	}
	if math.IsNaN(n) {
		return 0
	}
	return n
}

func singleElementNumber(list []any) float64 {
	if _, isBool := firstOf(list).(bool); len(list) != 1 || isBool {
		return 0
	}
	return numberOr0(list[0])
}

func firstOf(list []any) any {
	if len(list) == 0 {
		return nil
	}
	return list[0]
}

func nodeOf(value any) (flow.FlowNode, bool) {
	raw, ok := value.(map[string]any)
	if !ok {
		return flow.FlowNode{}, false
	}
	config, ok := configOf(raw["config"])
	id, idOK := isText(raw["id"], maxIdentifier)
	kind, kindOK := isText(raw["type"], maxIdentifier)
	if !allTrue(ok, idOK, kindOK) {
		return flow.FlowNode{}, false
	}
	return flow.FlowNode{ID: id, Type: kind, X: numberOr0(raw["x"]), Y: numberOr0(raw["y"]), Config: config}, true
}

func edgeOf(value any) (flow.FlowEdge, bool) {
	raw, ok := value.(map[string]any)
	if !ok {
		return flow.FlowEdge{}, false
	}
	id, idOK := isText(raw["id"], maxIdentifier)
	from, fromOK := isText(raw["from"], maxIdentifier)
	port, portOK := isText(raw["port"], maxIdentifier)
	to, toOK := isText(raw["to"], maxIdentifier)
	return flow.FlowEdge{ID: id, From: from, Port: port, To: to}, idOK && fromOK && portOK && toOK
}

func listOf[T any](value any, read func(any) (T, bool)) ([]T, bool) {
	items, ok := value.([]any)
	if !ok {
		return nil, false
	}
	out := make([]T, 0, len(items))
	for _, item := range items {
		parsed, ok := read(item)
		if !ok {
			return nil, false
		}
		out = append(out, parsed)
	}
	return out, true
}

func refOf(value any) (ref *flow.FlowRef, ok bool) {
	if value == nil {
		return nil, true
	}
	raw, isMap := value.(map[string]any)
	if !isMap {
		return nil, false
	}
	switch raw["layer"] {
	case "automation":
		id, ok := isText(raw["id"], maxRefText)
		return &flow.FlowRef{Layer: "automation", ID: id}, ok
	case "command":
		name, ok := isText(raw["name"], maxRefText)
		return &flow.FlowRef{Layer: "command", Name: name}, ok
	case "alert":
		return alertRef(raw["alert"])
	}
	return nil, false
}

func alertRef(value any) (*flow.FlowRef, bool) {
	for _, key := range flow.AlertKeys {
		if value == string(key) {
			return &flow.FlowRef{Layer: "alert", Alert: key}, true
		}
	}
	return nil, false
}

func flowOf(value any) (flow.Flow, bool) {
	raw, ok := value.(map[string]any)
	if !ok {
		return flow.Flow{}, false
	}
	name, nameOK := isText(raw["name"], maxFlowName)
	nodes, nodesOK := listOf(raw["nodes"], nodeOf)
	edges, edgesOK := listOf(raw["edges"], edgeOf)
	if !allTrue(nameOK, nodesOK, edgesOK) {
		return flow.Flow{}, false
	}
	built := flow.Flow{ID: flow.NewFlowID, Name: strings.TrimSpace(name), Enabled: raw["enabled"] == true, Nodes: nodes, Edges: edges}
	if queue, ok := isText(raw["queue"], maxIdentifier); ok {
		built.Queue = queue
	}
	return built, true
}

func allTrue(flags ...bool) bool { return !slices.Contains(flags, false) }

func decodeBody(text string) (map[string]any, bool) {
	var body map[string]any
	if len(text) > maxEditorPayloadBytes {
		return nil, false
	}
	return body, codec.Unmarshal([]byte(text), &body) == nil && body != nil
}

func parseSaveRequest(text string) (saveRequest, bool) {
	body, ok := decodeBody(text)
	if !ok {
		return saveRequest{}, false
	}
	built, flowOK := flowOf(body["flow"])
	ref, refOK := refOf(body["ref"])
	_, present := body["ref"]
	if !allTrue(flowOK, refOK, present) {
		return saveRequest{}, false
	}
	expected, hasExpected := body["expectedRevision"].(string)
	return saveRequest{Flow: built, Ref: ref, ExpectedRev: expected, HasExpectedRev: hasExpected, ConfirmUpgrade: body["confirmUpgrade"] == true}, true
}

func invalidReply(issues []domain.Issue) map[string]any {
	return map[string]any{"ok": false, "reason": "invalid", "issues": issues}
}

func previewOf(f flow.Flow) string {
	text, err := codec.MarshalToString(flow.PreviewFlow(f))
	if err != nil || len(text) > domain.MaxPreviewBytes {
		return ""
	}
	return text
}

func lowerSaveRequest(text string) (lowered, map[string]any, bool) {
	tooLong := invalidReply([]domain.Issue{{Path: "", Code: "too_long"}})
	if len(text) > maxEditorPayloadBytes {
		return lowered{}, tooLong, false
	}
	request, ok := parseSaveRequest(text)
	if !ok {
		return lowered{}, invalidReply([]domain.Issue{{Path: "", Code: "invalid_format"}}), false
	}
	definition, issues := flow.FlowToDefinition(request.Flow)
	if len(issues) > 0 {
		return lowered{}, invalidReply(issues), false
	}
	if encoded, _ := codec.Marshal(definition); len(encoded) > domain.MaxDefinitionBytes {
		return lowered{}, tooLong, false
	}
	if issues := domain.Validate(definition); len(issues) > 0 {
		return lowered{}, invalidReply(flow.LocateIssues(request.Flow, issues)), false
	}
	return lowered{request: request, definition: definition, preview: previewOf(request.Flow)}, nil, true
}

func (l lowered) input() services.SaveFlowInput {
	return services.SaveFlowInput{
		Ref: l.request.Ref, Name: l.request.Flow.Name, Enabled: l.request.Flow.Enabled, Definition: l.definition, Preview: l.preview,
		ExpectedRev: l.request.ExpectedRev, HasExpectedRev: l.request.HasExpectedRev, ConfirmUpgrade: l.request.ConfirmUpgrade,
	}
}
