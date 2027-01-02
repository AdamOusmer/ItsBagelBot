//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	domain "ItsBagelBot/internal/domain/automation"
	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	flow "ItsBagelBot/pkg/automation"
)

const (
	setupRewardID = "setup-required"
	setupURL      = "https://example.com/setup-required"
)

var demoStrip = flow.FlowConfig{"device": "AB:CD:EF:12:34:56", "sku": "H6159", "deviceName": "Desk strip"}

func node(id, kind string, config flow.FlowConfig) flow.FlowNode {
	if config == nil {
		config = flow.FlowConfig{}
	}
	return flow.FlowNode{ID: id, Type: kind, Config: config}
}

func edge(id, from, port, to string) flow.FlowEdge {
	return flow.FlowEdge{ID: id, From: from, Port: port, To: to}
}

func demoFlows() []flow.Flow {
	longWait := float64(domain.MaxDelayMS)/1000 - 2
	lights := flow.FlowConfig{"device": demoStrip["device"], "sku": demoStrip["sku"], "deviceName": demoStrip["deviceName"], "mode": "color", "color": "#f5a524"}
	return []flow.Flow{
		{ID: "hug", Name: "!hug command", Enabled: true,
			Nodes: []flow.FlowNode{
				node("a1", "twitch.chat.command", flow.FlowConfig{"trigger": "!hug"}),
				node("a2", "cond.chance", flow.FlowConfig{"percent": 85.0}),
				node("a3", "reply.chat", flow.FlowConfig{"message": "{user} gives {touser} a big warm hug."}),
				node("a4", "reply.chat", flow.FlowConfig{"message": "The hug slipped away, {user}. Try again!"}),
			},
			Edges: []flow.FlowEdge{edge("ae1", "a1", "next", "a2"), edge("ae2", "a2", "yes", "a3"), edge("ae3", "a2", "no", "a4")}},
		{ID: "follow", Name: "Follow alert", Enabled: true,
			Nodes: []flow.FlowNode{
				node("f1", "twitch.follow", nil),
				node("f2", "reply.chat", flow.FlowConfig{"message": "Welcome to the stream, {user}!"}),
				node("f3", "reply.points", flow.FlowConfig{"amount": 100.0}),
			},
			Edges: []flow.FlowEdge{edge("fe1", "f1", "next", "f2"), edge("fe2", "f1", "next", "f3")}},
		{ID: "sub", Name: "Sub alert", Enabled: true,
			Nodes: []flow.FlowNode{
				node("s1", "twitch.sub", flow.FlowConfig{"variant": "resub"}),
				node("s2", "cond.compare", flow.FlowConfig{"left": "{months}", "op": "gte", "right": "12"}),
				node("s3", "reply.chat", flow.FlowConfig{"message": "{user} has been here {months} months. Legend!"}),
				node("s4", "reply.chat", flow.FlowConfig{"message": "Thanks for the sub, {user}!"}),
			},
			Edges: []flow.FlowEdge{edge("se1", "s1", "next", "s2"), edge("se2", "s2", "yes", "s3"), edge("se3", "s2", "no", "s4")}},
		{ID: "raid", Name: "Raid shoutout", Enabled: true,
			Nodes: []flow.FlowNode{
				node("r1", "twitch.raid", flow.FlowConfig{"minViewers": 1.0}),
				node("r2", "cond.compare", flow.FlowConfig{"left": "{viewers}", "op": "gte", "right": "5"}),
				node("r3", "reply.chat", flow.FlowConfig{"message": "Welcome raiders! {user} brought {viewers} friends."}),
			},
			Edges: []flow.FlowEdge{edge("re1", "r1", "next", "r2"), edge("re2", "r2", "yes", "r3")}},
		{ID: "hydrate", Name: "Hydrate reward", Enabled: true,
			Nodes: []flow.FlowNode{
				node("h1", "twitch.reward", flow.FlowConfig{"reward": "hydrate"}),
				node("h2", "reply.chat", flow.FlowConfig{"message": "Sip time, {user}! Water break for everyone."}),
				node("h3", "reply.wait", flow.FlowConfig{"seconds": longWait}),
				node("h4", "reply.chat", flow.FlowConfig{"message": "Did everyone drink? Thanks {user}!"}),
			},
			Edges: []flow.FlowEdge{edge("he1", "h1", "next", "h2"), edge("he2", "h2", "next", "h3"), edge("he3", "h3", "next", "h4")}},
		{ID: "cheer", Name: "Big cheer celebration", Enabled: true,
			Nodes: []flow.FlowNode{
				node("n1", "twitch.cheer", flow.FlowConfig{"minBits": 100.0}),
				node("n2", "cond.compare", flow.FlowConfig{"left": "{bits}", "op": "gte", "right": "1000"}),
				node("n3", "reply.chat", flow.FlowConfig{"message": "HUGE thanks {user} for {bits} bits!"}),
				node("n4", "reply.lights", lights),
				node("n5", "reply.chat", flow.FlowConfig{"message": "Thanks for the bits, {user}!"}),
			},
			Edges: []flow.FlowEdge{edge("e1", "n1", "next", "n2"), edge("e2", "n2", "yes", "n3"), edge("e3", "n2", "yes", "n4"), edge("e4", "n2", "no", "n5")}},
		{ID: "imported", Name: "Imported recipe", Enabled: false,
			Nodes: []flow.FlowNode{
				node("i1", "twitch.reward", flow.FlowConfig{"reward": setupRewardID}),
				node("i2", "reply.chat", flow.FlowConfig{"message": "Thanks {user}!"}),
				node("i3", "reply.http_get", flow.FlowConfig{"url": setupURL, "disabled": true}),
			},
			Edges: []flow.FlowEdge{edge("ie1", "i1", "next", "i2"), edge("ie2", "i2", "next", "i3")}},
	}
}

func asJSON(value any) any {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var decoded any
	_ = json.Unmarshal(raw, &decoded)
	return decoded
}

func (rt *runtime) seedRecipes() []object {
	rows := []object{}
	for _, design := range demoFlows() {
		definition, _ := flow.FlowToDefinition(design)
		preview, _ := json.Marshal(flow.PreviewFlow(design))
		rows = append(rows, object{
			"id": design.ID, "user_id": ownerNumber(), "name": design.Name, "enabled": design.Enabled, "revision": 1,
			"definition": asJSON(definition), "preview": string(preview),
			"created_at": time.Now().UTC().Format(time.RFC3339), "updated_at": time.Now().UTC().Format(time.RFC3339),
		})
	}
	return rows
}

func (rt *runtime) flowRoutes() map[string]route {
	prefix := rt.sub.Modules + ".automation."
	return map[string]route{
		prefix + "list":                            rt.listRecipes,
		prefix + "summaries":                       rt.recipeSummaries,
		prefix + "get":                             rt.getRecipe,
		prefix + "upsert":                          rt.upsertRecipe,
		prefix + "set_enabled":                     rt.setRecipeEnabled,
		prefix + "delete":                          rt.deleteRecipe,
		prefix + "upgrade_alert":                   rt.upsertRecipe,
		prefix + "downgrade_alert":                 rt.downgradeRecipe,
		prefix + "validate":                        func(object) any { return object{"issues": []object{}} },
		rt.sub.Automations + ".rehearse":           rehearsal,
		rt.sub.Automations + ".runs":               rt.listRuns,
		drawrpc.GiveawayPrefix + ".live":           func(object) any { return object{"rounds": []object{}} },
		drawrpc.GiveawayPrefix + ".eligible_count": func(object) any { return object{"count": 42} },
	}
}

func (rt *runtime) recipeAt(id string) int {
	return slices.IndexFunc(rt.recipes, func(row object) bool { return row["id"] == id })
}

func recipeView(row object) object {
	view := object{}
	for key, value := range row {
		if key != "preview" {
			view[key] = value
		}
	}
	return view
}

func (rt *runtime) listRecipes(object) any {
	views := make([]object, 0, len(rt.recipes))
	for _, row := range rt.recipes {
		views = append(views, recipeView(row))
	}
	return object{"automations": views}
}

func triggerType(row object) string {
	definition, _ := row["definition"].(map[string]any)
	trigger, _ := definition["trigger"].(map[string]any)
	kind, _ := trigger["type"].(string)
	return kind
}

func (rt *runtime) recipeSummaries(object) any {
	summaries := make([]object, 0, len(rt.recipes))
	for _, row := range rt.recipes {
		summaries = append(summaries, object{
			"id": row["id"], "name": row["name"], "enabled": row["enabled"], "revision": row["revision"],
			"trigger_type": triggerType(row), "preview": row["preview"], "updated_at": row["updated_at"],
		})
	}
	return object{"automations": summaries}
}

func (rt *runtime) getRecipe(body object) any {
	at := rt.recipeAt(text(body, "id"))
	if at < 0 {
		return refusal("not_found", "automation not found")
	}
	return object{"automation": recipeView(rt.recipes[at])}
}

func stale(body object, row object) bool {
	expected, given := body["expected_revision"].(float64)
	return given && int(expected) != intOf(row["revision"])
}

func (rt *runtime) upsertRecipe(body object) any {
	id := text(body, "id")
	if id == "" {
		rt.createdRecipes++
		id = "demo-" + strconv.Itoa(rt.createdRecipes)
		rt.recipes = append(rt.recipes, object{"id": id, "user_id": ownerNumber(), "revision": 0, "created_at": time.Now().UTC().Format(time.RFC3339)})
	}
	at := rt.recipeAt(id)
	if at < 0 {
		return refusal("not_found", "automation not found")
	}
	row := rt.recipes[at]
	if stale(body, row) {
		return object{"conflict": true}
	}
	row["name"], row["enabled"], row["definition"], row["preview"] = text(body, "name"), body["enabled"], body["definition"], text(body, "preview")
	row["revision"], row["updated_at"] = intOf(row["revision"])+1, time.Now().UTC().Format(time.RFC3339)
	return object{"automation": recipeView(row)}
}

func (rt *runtime) setRecipeEnabled(body object) any {
	at := rt.recipeAt(text(body, "id"))
	if at < 0 {
		return refusal("not_found", "automation not found")
	}
	row := rt.recipes[at]
	if stale(body, row) {
		return object{"conflict": true}
	}
	row["enabled"], row["revision"] = body["enabled"], intOf(row["revision"])+1
	return object{"automation": recipeView(row)}
}

func (rt *runtime) downgradeRecipe(body object) any {
	at := rt.recipeAt(text(body, "id"))
	if at < 0 {
		return refusal("not_found", "automation not found")
	}
	if stale(body, rt.recipes[at]) {
		return object{"conflict": true}
	}
	rt.recipes = slices.Delete(rt.recipes, at, at+1)
	return object{}
}

func rehearsal(object) any {
	return flow.Result{
		Starts: true,
		Events: []flow.Event{{
			Key: "trigger", Path: "trigger", Lane: []int{}, Iteration: []int{}, Kind: flow.KindTrigger, Status: flow.StatusOK,
		}},
		Issues: []flow.Issue{},
	}
}

func (rt *runtime) deleteRecipe(body object) any {
	return object{"deleted": rt.removeRecipe(text(body, "id"), nil)}
}

func (rt *runtime) removeRecipe(id string, revision *int) bool {
	at := rt.recipeAt(id)
	if at < 0 {
		return false
	}
	if revision != nil && intOf(rt.recipes[at]["revision"]) != *revision {
		return false
	}
	rt.recipes = slices.Delete(rt.recipes, at, at+1)
	return true
}

var demoRuns = []object{
	{
		"run_id": "demo-run-3", "automation_id": "cheer", "name": "Big cheer celebration", "trigger": "event", "source": "eventsub",
		"at": "2026-11-04T18:10:00Z", "duration_ms": 120, "outcome": "ok",
		"actions": []object{{"index": 0, "type": "if", "status": "ok"}, {"index": 0, "type": "chat", "status": "ok"}},
	},
	{
		"run_id": "demo-run-2", "automation_id": "hydrate", "name": "Hydrate reward", "trigger": "reward", "source": "eventsub",
		"at": "2026-11-04T18:02:00Z", "duration_ms": 412, "outcome": "partial",
		"actions": []object{{"index": 0, "type": "chat", "status": "ok"}, {"index": 1, "type": "delay", "status": "ok"}, {"index": 2, "type": "chat", "status": "failed", "detail": "text_error"}},
	},
	{
		"run_id": "demo-run-1", "automation_id": "hug", "name": "!hug command", "trigger": "command", "source": "chat",
		"at": "2026-11-04T17:40:00Z", "duration_ms": 0, "outcome": "skipped", "reason": "condition:0:cooldown", "actions": []object{},
	},
}

func (rt *runtime) listRuns(body object) any {
	wanted := strings.TrimSpace(text(body, "automation_id"))
	runs := []object{}
	for _, run := range demoRuns {
		if wanted == "" || run["automation_id"] == wanted {
			runs = append(runs, run)
		}
	}
	return object{"runs": runs}
}

func (rt *runtime) moveCommand(body object) any {
	cmd, _ := body["command"].(object)
	change, _ := body["change"].(object)
	fromCommand := change["from_command"] == true
	row := rt.command(text(cmd, "name"))
	if fromCommand != (row != nil) || staleCommand(cmd, row) {
		return object{"rejected": "conflict"}
	}
	result := object{"applied": true}
	switch {
	case text(change, "alert") != "":
		result["module"] = rt.moveAlert(change)
	case fromCommand:
		saved, _ := rt.upsertRecipe(change).(object)
		result["automation"] = saved["automation"]
	default:
		revision := intOf(change["revision"])
		if !rt.removeRecipe(text(change, "automation_id"), &revision) {
			return object{"rejected": "conflict"}
		}
	}
	if fromCommand {
		rt.deleteCommand(cmd)
	} else {
		result["command"] = rt.writeCommand(cmd, "", "0")
	}
	return result
}

func (rt *runtime) moveAlert(change object) object {
	key := text(change, "alert")
	patch := object{key: "off"}
	if change["from_command"] == true {
		patch[strings.TrimSuffix(key, "Enabled")+"Message"] = change["message"]
		if change["enabled"] == true {
			patch[key] = "on"
		}
	}
	return rt.writeModule(object{"name": "alerts", "is_enabled": true, "configs": patch}, true)
}
