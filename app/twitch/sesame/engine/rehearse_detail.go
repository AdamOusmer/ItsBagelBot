// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/internal/domain/automation"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

type detailFunc func(r *rehearsalRun, x *actionExec, d map[string]string)

var paramDetail = map[string]detailFunc{
	"shoutout": targetDetail, "timeout": targetDetail, "ban": targetDetail, "unban": targetDetail,
	"mod": targetDetail, "vip": targetDetail, "raid": targetDetail, "whisper": targetDetail,
	"points_spend": spentDetail, "chat_mode": chatModeDetail, "lights": lightsDetail,
	"poll": listDetail("choices"), "prediction": listDetail("outcomes"),
}

var resultDetail = map[string]detailFunc{
	"text": savedDetail, "math": savedDetail, "var_set": variableDetail, "var_add": variableDetail,
	"http_get": fetchedDetail, "http_post": fetchedDetail,
	"counter_add": counterDetail, "counter_set": counterDetail,
	"points_add": pointsDetail, "points_set": pointsDetail,
	"countdown_start": countdownDetail, "countdown_add": countdownDetail, "cooldown_add": cooldownDetail,
	"countdown_stop": nameDetail, "cooldown_reset": nameDetail, "redemption": redemptionDetail,
}

func (r *rehearsalRun) expandParams(x *actionExec, s step) map[string]string {
	raw, err := codec.Marshal(s.Params)
	if err != nil {
		return map[string]string{}
	}
	var params map[string]any
	if codec.Unmarshal(raw, &params) != nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(params)+2)
	expander := paramExpander{x: x}
	for key, value := range params {
		if text, ok := expander.text(value); ok {
			out[key] = text
		}
	}
	if len(expander.missing) > 0 {
		out["missing"] = strings.Join(expander.missing, ",")
	}
	return out
}

type paramExpander struct {
	x       *actionExec
	missing []string
}

func (p *paramExpander) text(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return p.expand(v), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case bool:
		return strconv.FormatBool(v), true
	case []any:
		return p.list(v), true
	}
	return "", false
}

func (p *paramExpander) list(items []any) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok {
			lines = append(lines, p.expand(text))
		}
	}
	return strings.Join(lines, "\n")
}

func (p *paramExpander) expand(text string) string {
	if !tmpl.HasBrace(text) {
		return text
	}
	p.unresolved(text)
	return p.x.expand(text)
}

func (p *paramExpander) unresolved(text string) {
	x := p.x
	run := commandRun{c: x.context(), command: x.run.Plan.Automation.ID, args: x.run.Args}
	render := textRender{lex: x.lex, chainOf: func(toks []tmpl.Token) autocore.Chain {
		return append(autocore.Chain{x.automationScope(), x.variableScope()}, x.ports.scope.commandChain(x.ctx, run, toks)...)
	}}
	_, toks := render.tokens(x.ctx, text)
	values := render.chainOf(tmpl.WithCondRefs(toks)).Plan(x.ctx, toks, nil)
	for _, tok := range toks {
		if _, conditional := tok.Cond(); tok.Kind != tmpl.KindVar || conditional {
			continue
		}
		if _, ok := values.Get(tok); !ok && !slices.Contains(p.missing, tok.Key()) {
			p.missing = append(p.missing, tok.Key())
		}
	}
}

func (r *rehearsalRun) effectDetail(x *actionExec, s step, rec automationrpc.ActionRecord) map[string]string {
	d := r.expanded[s]
	if d == nil {
		d = make(map[string]string, 2)
	}
	d["type"] = s.Type
	if rec.Detail != "" {
		d["code"] = rec.Detail
	}
	if fill, found := paramDetail[s.Type]; found {
		fill(r, x, d)
	}
	if fill, found := resultDetail[s.Type]; found && rec.Status == automationrpc.StatusOK {
		fill(r, x, d)
	}
	return d
}

func savedDetail(_ *rehearsalRun, x *actionExec, d map[string]string) {
	if name, ok := automation.VariableName(d["save_as"]); ok {
		d["value"] = x.run.Locals[name]
	}
}

func variableDetail(_ *rehearsalRun, x *actionExec, d map[string]string) {
	name, ok := automation.VariableName(d["name"])
	if !ok || x.ports.variables == nil {
		return
	}
	owner, err := x.variableOwner(d["scope"])
	if err != nil {
		return
	}
	if values, err := x.ports.variables.VariablesGet(x.ctx, owner, []string{name}); err == nil {
		d["value"] = values[name]
	}
}

func fetchedDetail(r *rehearsalRun, _ *actionExec, d map[string]string) {
	d["response"] = r.fetched
}

func counterDetail(_ *rehearsalRun, x *actionExec, d map[string]string) {
	loyalty, ok := x.ports.loyalty.(*rehearsalLoyalty)
	if !ok {
		return
	}
	name := strings.ToLower(strings.TrimSpace(d["name"]))
	d["name"] = name
	d["value"] = strconv.FormatInt(loyalty.counters[name], 10)
}

func targetName(x *actionExec, d map[string]string, selfWhenEmpty bool) (actionTarget, string, bool) {
	t, err := x.target(automation.TargetAction{Who: d["who"], Login: d["login"], UserID: d["user_id"]}, selfWhenEmpty)
	if err != nil {
		return t, "", false
	}
	if t.login != "" {
		return t, t.login, true
	}
	return t, strconv.FormatUint(t.id, 10), true
}

func targetDetail(_ *rehearsalRun, x *actionExec, d map[string]string) {
	if _, name, ok := targetName(x, d, false); ok {
		d["login"] = name
	}
}

func pointsDetail(_ *rehearsalRun, x *actionExec, d map[string]string) {
	t, name, ok := targetName(x, d, true)
	loyalty, held := x.ports.loyalty.(*rehearsalLoyalty)
	if !ok {
		return
	}
	d["login"], d["target"] = name, name
	if held && t.id == x.run.Viewer.ID {
		d["value"] = strconv.FormatInt(loyalty.points[t.id], 10)
	}
}

func spentDetail(_ *rehearsalRun, x *actionExec, d map[string]string) {
	if x.run.points != "" {
		d["value"] = x.run.points
	}
}

func chatModeDetail(_ *rehearsalRun, x *actionExec, d map[string]string) {
	value := 0
	if d["on"] == "true" {
		value, _ = strconv.Atoi(d["value"])
		value = chatModeDuration(chatModeNames[d["mode"]], value)
	}
	d["value"] = strconv.Itoa(value)
}

func lightsDetail(_ *rehearsalRun, _ *actionExec, d map[string]string) {
	devices := map[string]bool{strings.TrimSpace(d["device"]): true}
	for ref := range strings.SplitSeq(d["extra_lights"], "\n") {
		if device, _, found := strings.Cut(ref, "/"); found {
			devices[strings.TrimSpace(device)] = true
		}
	}
	d["count"] = strconv.Itoa(len(devices))
}

func listDetail(field string) detailFunc {
	return func(_ *rehearsalRun, _ *actionExec, d map[string]string) {
		items := []string{}
		for item := range strings.SplitSeq(d[field], "\n") {
			if item = strings.TrimSpace(item); item != "" {
				items = append(items, item)
			}
		}
		d[field] = strings.Join(items, "\n")
	}
}

func timerLeft(r *rehearsalRun, until time.Time) string {
	left := until.Sub(r.now)
	return strconv.FormatInt(int64((left+time.Second-1)/time.Second), 10)
}

func countdownDetail(r *rehearsalRun, x *actionExec, d map[string]string) {
	if t, ok := x.ports.countdowns.(*rehearsalTimers); ok {
		name := strings.ToLower(d["name"])
		d["name"], d["left"] = name, timerLeft(r, t.countdowns[name])
	}
}

func cooldownDetail(r *rehearsalRun, x *actionExec, d map[string]string) {
	if t, ok := x.ports.longCooldowns.(*rehearsalTimers); ok {
		name := strings.ToLower(d["name"])
		d["name"], d["left"] = name, timerLeft(r, t.live[automation.LongCooldownNamedKey(rehearsalBroadcaster, name)])
	}
}

func nameDetail(_ *rehearsalRun, _ *actionExec, d map[string]string) {
	d["value"] = strings.ToLower(d["name"])
}

func redemptionDetail(_ *rehearsalRun, _ *actionExec, d map[string]string) {
	d["value"] = d["status"]
}
