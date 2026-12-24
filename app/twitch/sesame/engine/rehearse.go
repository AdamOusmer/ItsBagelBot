// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/outgress"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"
)

const (
	rehearsalID          = "rehearsal"
	rehearsalBroadcaster = 1
	lightsHoldRestore    = ".hold.1"
	lightsHoldPath       = ".params.hold[1]"
)

type rehearsalWake struct {
	at  time.Time
	seq int
	c   continuation
}

type rehearsalRun struct {
	overrides autocore.Overrides
	scenario  autocore.Scenario
	id        string

	base    time.Time
	now     time.Time
	at      string
	current step
	cond    *automation.PlannedCondition
	lane    []int
	runLane map[*AutomationRun][]int
	waiting []rehearsalWake
	seq     int
	events  []autocore.Event
	chat    *rehearsalChat
	exec    execPorts
	locale  string
	holds   map[string]string
	running map[string]bool

	expanded map[step]map[string]string
	fetched  string
}

func Rehearse(def autocore.Definition, scenario autocore.Scenario, overrides autocore.Overrides, opts autocore.Options) autocore.Result {
	prep := autocore.PrepareRehearsal(def, scenario)
	if !prep.Starts {
		return autocore.Result{Reason: prep.Reason, Events: []autocore.Event{}, Issues: prep.Issues}
	}
	run := newRehearsalRun(prep.Scenario, overrides)
	run.locale = opts.Locale
	return run.play(def, prep.Issues)
}

func newRehearsalRun(s autocore.Scenario, overrides autocore.Overrides) *rehearsalRun {
	base := time.Unix(0, 0).UTC()
	id := rehearsalID
	if command := s.Values["command"]; command != "" {
		id = command
	}
	return &rehearsalRun{
		overrides: overrides, scenario: s, id: id, base: base, now: base,
		runLane: map[*AutomationRun][]int{}, holds: map[string]string{}, running: map[string]bool{}, expanded: map[step]map[string]string{},
		chat: &rehearsalChat{p: &Pipeline{log: zap.NewNop()}},
	}
}

func (r *rehearsalRun) clock() time.Time { return r.now }

func (r *rehearsalRun) play(def autocore.Definition, issues []autocore.Issue) autocore.Result {
	plan := automation.NewPlan(automation.Automation{ID: r.id, UserID: 1, Name: r.id, Enabled: true, Definition: def})
	run := r.newRun(plan)
	r.at = "trigger"
	r.emit(nil, autocore.Event{Kind: autocore.KindTrigger, Status: autocore.StatusOK})
	r.exec = r.ports(run)
	x := newExecWith(r.exec, context.Background(), run, func(*module.Output) {})
	defer releaseActionExec(x)
	if reason := r.gates(x); reason != nil {
		return autocore.Result{Reason: reason, Events: r.events, Issues: issues}
	}
	x.execute()
	r.drain()
	slices.SortStableFunc(r.events, func(a, b autocore.Event) int { return int(a.AtMs - b.AtMs) })
	return autocore.Result{Starts: true, Events: r.events, Issues: issues}
}

func (r *rehearsalRun) newRun(plan *automation.Plan) *AutomationRun {
	s := r.scenario
	viewerID, _ := strconv.ParseUint(s.UserID, 10, 64)
	event, argMap := map[string]string{}, map[string]string{}
	for key, value := range s.Values {
		if name, found := strings.CutPrefix(key, "event."); found {
			event[name] = value
		}
		if name, found := strings.CutPrefix(key, "arg."); found {
			argMap[name] = value
		}
	}
	return &AutomationRun{
		Plan: plan, BroadcasterID: rehearsalBroadcaster, Channel: strconv.Itoa(rehearsalBroadcaster), ID: r.id, Source: "rehearsal", Locale: r.locale,
		Env: r.envelope(), DetachedRole: heldRole(s.Role),
		Viewer: Viewer{ID: viewerID, Login: strings.ToLower(s.User), Name: s.User},
		Args:   s.Args, ArgMap: argMap, Event: event, Locals: map[string]string{}, Tree: new(runTree),
	}
}

func heldRole(raw string) module.Role {
	role, ok := module.ParsePerm(raw)
	if !ok {
		return module.RoleEveryone
	}
	return role
}

func (r *rehearsalRun) envelope() *lane.Envelope {
	env := &lane.Envelope{}
	for field := range strings.FieldsSeq(r.scenario.Args) {
		if login := strings.TrimPrefix(field, "@"); login != field && login != "" {
			env.Mentions = append(env.Mentions, lane.Mention{UserID: strconv.FormatUint(rehearsalLoginID(login), 10), UserLogin: login})
		}
	}
	if r.scenario.RewardID != "" {
		env.Event = codec.RawMessage(`{"id":"rehearsal-redemption","reward":{"id":` + strconv.Quote(r.scenario.RewardID) + `}}`)
	}
	return env
}

func (r *rehearsalRun) ports(run *AutomationRun) execPorts {
	channel := autocore.VariableOwner{BroadcasterID: run.BroadcasterID, Scope: automation.VariableScopeChannel}
	viewer := autocore.VariableOwner{BroadcasterID: run.BroadcasterID, ViewerID: run.Viewer.ID, Scope: automation.VariableScopeViewer}
	timers, loyalty := newRehearsalTimers(r, r.scenario.State), newRehearsalLoyalty(r.scenario.State, run.Viewer.ID)
	r.chat.p.loyalty = loyalty
	return execPorts{
		obs: r, chat: r.chat, runs: r, scope: rehearsalScope{p: r.chat.p}, rand: rehearsalRand{run: r},
		cooldowns: timers, speech: rehearsalSpeech{},

		gossip: rehearsalGossip{run: r}, loyalty: loyalty, live: rehearsalLive(r.scenario.Live),
		followage: rehearsalFollowage{run: r}, accountAge: rehearsalAccountAge{run: r}, streamInfo: rehearsalStreamInfo{run: r},
		accounts: rehearsalAccounts{}, runtime: rehearsalRuntime{}, source: newRehearsalSource(run.Plan),
		longCooldowns: timers, countdowns: timers,
		variables: newRehearsalVariables(r.scenario.State, channel, viewer),
		log:       zap.NewNop(), clock: r.clock,
	}
}

func (r *rehearsalRun) gates(x *actionExec) *autocore.Reason {
	for i := range x.run.Plan.Conditions {
		cond := &x.run.Plan.Conditions[i]
		r.at, r.cond = conditionPath(cond.Reason), cond
		if pass, err := x.condition(cond); err != nil || !pass {
			return &autocore.Reason{Reason: "condition_failed", Values: map[string]string{"path": r.at}}
		}
	}
	return nil
}

func conditionPath(reason string) string {
	parts := strings.Split(reason, ":")
	if len(parts) < 2 {
		return "conditions"
	}
	return "conditions[" + parts[1] + "]"
}

func (r *rehearsalRun) drain() {
	for len(r.waiting) > 0 {
		slices.SortStableFunc(r.waiting, func(a, b rehearsalWake) int {
			if c := a.at.Compare(b.at); c != 0 {
				return c
			}
			return a.seq - b.seq
		})
		next := r.waiting[0]
		r.waiting = r.waiting[1:]
		r.now = next.at
		r.lane = r.runLane[next.c.run]
		r.resume(next.c)
	}
}

func (r *rehearsalRun) resume(c continuation) {
	x := newExecWith(r.exec, context.Background(), c.run, func(*module.Output) {})
	defer releaseActionExec(x)
	x.budget = c.budget
	x.runLists(c.rest)
	x.conclude()
}

func (r *rehearsalRun) runAutomation(_ context.Context, child *AutomationRun, _ module.Emit) {
	if r.overrides[r.at] == "failure" {
		child.Record.Outcome = automationrpc.OutcomeFailed
	}
}

func (r *rehearsalRun) automationsLockedFor(context.Context, uint64) bool { return false }

func (r *rehearsalRun) detach(_ context.Context, c continuation) {
	r.seq++
	r.runLane[c.run] = slices.Clone(r.lane)
	r.waiting = append(r.waiting, rehearsalWake{at: r.now.Add(c.wait), seq: r.seq, c: c})
}

func (r *rehearsalRun) emit(x *actionExec, e autocore.Event) {
	if e.Path == "" {
		e.Path = r.at
	}
	e.AtMs = r.now.Sub(r.base).Milliseconds()
	e.Lane, e.Iteration = slices.Clone(r.lane), []int{}
	if e.Lane == nil {
		e.Lane = []int{}
	}
	if x != nil {
		e.Iteration = iterationOf(x.iter)
	}
	e.Key = e.Path + ":" + joinInts(e.Lane) + ":" + joinInts(e.Iteration) + ":" + strconv.Itoa(len(r.events))
	r.events = append(r.events, e)
}

func iterationOf(iter string) []int {
	out := []int{}
	for part := range strings.SplitSeq(iter, "@") {
		if n, err := strconv.Atoi(part); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func joinInts(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ".")
}

func (r *rehearsalRun) enter(x *actionExec, s step) {
	if s.Internal {
		return
	}
	r.current, r.cond, r.at = s, s.Condition, definitionPath(s, r.id)
	r.chat.lines = r.chat.lines[:0]
	if !s.Enabled {
		return
	}
	switch s.Type {
	case "parallel":
		r.emit(x, autocore.Event{Kind: autocore.KindParallel, Status: autocore.StatusOK, Detail: map[string]string{"branches": strconv.Itoa(len(s.Branches))}})
	case "lights":
		r.noteHold(s)
	}
	if !controlSteps[s.Type] {
		r.expanded[s] = r.expandParams(x, s)
	}
}

func (r *rehearsalRun) noteHold(s step) {
	if p, ok := s.Params.(automation.LightsAction); ok && len(s.Branches) > 0 {
		r.holds[s.EffectKey+lightsHoldRestore] = p.DeviceName
	}
}

func (r *rehearsalRun) looped(x *actionExec, total int) {
	r.emit(x, autocore.Event{Kind: autocore.KindLoop, Status: autocore.StatusOK, Port: "body", Detail: map[string]string{"times": strconv.Itoa(total)}})
}

func (r *rehearsalRun) checked(x *actionExec, cond *automation.PlannedCondition, pass bool) bool {
	detail := map[string]string{"type": cond.Type}
	if awaitsSetup(cond) {
		pass, detail["code"] = false, "setup_required"
	}
	port := autocore.StatusNo
	if pass {
		port = autocore.StatusYes
	}
	r.emit(x, autocore.Event{Kind: autocore.KindCheck, Status: port, Port: port, Detail: detail})
	return pass
}

func awaitsSetup(cond *automation.PlannedCondition) bool {
	p, ok := cond.Params.(automation.UsersCondition)
	if !ok {
		return false
	}
	return slices.ContainsFunc(slices.Concat(p.Deny, p.Allow), func(login string) bool {
		return strings.EqualFold(login, autocore.SetupLogin)
	})
}

func (r *rehearsalRun) picked(x *actionExec, _ step, branch int) {
	number := strconv.Itoa(branch + 1)
	r.emit(x, autocore.Event{Kind: autocore.KindEffect, Status: autocore.StatusOK, Port: "p" + number, Detail: map[string]string{"path": number, "random": "1"}})
}

func (r *rehearsalRun) path(_ *actionExec, s step, branch int, entering bool) {
	switch {
	case s.Type == "lights":
		return
	case entering:
		r.lane = append(slices.Clone(r.lane), branch)
		return
	}
	r.lane = r.lane[:len(r.lane)-1]
}

func (r *rehearsalRun) done(x *actionExec, s step, rec automationrpc.ActionRecord) {
	if s.Internal {
		r.restoreEvent(x, s, rec)
		return
	}
	r.at = definitionPath(s, r.id)
	if rec.Detail == "max_actions" {
		x.signal = signalStop
	}
	if e, ok := r.stepEvent(x, s, rec); ok {
		r.emit(x, e)
	}
}

func (r *rehearsalRun) restoreEvent(x *actionExec, s step, rec automationrpc.ActionRecord) {
	p, ok := s.Params.(automation.LightsRestoreAction)
	if !ok {
		return
	}
	devices := map[string]bool{strings.TrimSpace(x.expand(p.Device)): true}
	for _, ref := range p.ExtraLights {
		if device, _, found := strings.Cut(ref, "/"); found {
			devices[strings.TrimSpace(device)] = true
		}
	}
	detail := map[string]string{"count": strconv.Itoa(len(devices))}
	if name := r.holds[s.EffectKey]; name != "" {
		detail["device_name"] = name
	}
	path := strings.TrimSuffix(definitionPath(s, r.id), lightsHoldPath)
	r.emit(x, autocore.Event{Path: path, Kind: autocore.KindLightsRestore, Status: resultStatus(rec.Status), Detail: detail})
}

func (r *rehearsalRun) stepEvent(x *actionExec, s step, rec automationrpc.ActionRecord) (autocore.Event, bool) {
	if code, skipped := skipCode(s, rec); skipped {
		return autocore.Event{Kind: autocore.KindSkip, Status: skipStatus(rec), Detail: map[string]string{"code": code}}, true
	}
	if handler, found := stepEvents[s.Type]; found {
		return handler(r, x, s, rec)
	}
	return r.effectEvent(x, s, rec), true
}

var runBudgets = map[string]bool{"max_steps": true, "max_actions": true}

func skipCode(s step, rec automationrpc.ActionRecord) (string, bool) {
	switch {
	case rec.Status == automationrpc.StatusLimited && runBudgets[rec.Detail]:
		return rec.Detail, true
	case !s.Enabled:
		return "disabled", true
	}
	return "", false
}

func skipStatus(rec automationrpc.ActionRecord) string {
	if rec.Status == automationrpc.StatusLimited {
		return autocore.StatusFailed
	}
	return autocore.StatusSkipped
}

type stepEventFunc func(r *rehearsalRun, x *actionExec, s step, rec automationrpc.ActionRecord) (autocore.Event, bool)

var stepEvents map[string]stepEventFunc

func init() {
	none := func(*rehearsalRun, *actionExec, step, automationrpc.ActionRecord) (autocore.Event, bool) {
		return autocore.Event{}, false
	}
	say := func(r *rehearsalRun, _ *actionExec, s step, rec automationrpc.ActionRecord) (autocore.Event, bool) {
		return r.sayEvent(s, rec), true
	}
	stepEvents = map[string]stepEventFunc{
		"if": none, "parallel": none, "random_pick": (*rehearsalRun).pickFailure, "loop": (*rehearsalRun).loopEnd,
		"delay": (*rehearsalRun).waitEvent, "stop": (*rehearsalRun).stopEvent,
		"chat": say, "announce": say, "reply": say, "pin": say,
		"poll": (*rehearsalRun).contestStart, "prediction": (*rehearsalRun).contestStart,
		"poll_end": contestEnd("poll"), "prediction_end": contestEnd("prediction"),
		"reward_update": (*rehearsalRun).rewardEvent,
	}
}

func (r *rehearsalRun) contestStart(x *actionExec, s step, rec automationrpc.ActionRecord) (autocore.Event, bool) {
	e := r.effectEvent(x, s, rec)
	if e.Status == autocore.StatusOK {
		r.running[s.Type] = true
	}
	return e, true
}

func contestEnd(contest string) stepEventFunc {
	return func(r *rehearsalRun, x *actionExec, s step, rec automationrpc.ActionRecord) (autocore.Event, bool) {
		e := r.effectEvent(x, s, rec)
		if !r.running[contest] {
			e.Status, e.Detail["code"] = autocore.StatusSkipped, "nothing_running"
			return e, true
		}
		r.running[contest] = e.Detail["status"] == "lock"
		return e, true
	}
}

func (r *rehearsalRun) rewardEvent(x *actionExec, s step, rec automationrpc.ActionRecord) (autocore.Event, bool) {
	e := r.effectEvent(x, s, rec)
	if p, ok := s.Params.(automation.RewardUpdateAction); ok && !p.HasChange() {
		e.Status, e.Detail["code"] = autocore.StatusFailed, "nothing_to_change"
	}
	return e, true
}

func (r *rehearsalRun) pickFailure(x *actionExec, _ step, rec automationrpc.ActionRecord) (autocore.Event, bool) {
	if rec.Status == automationrpc.StatusOK {
		return autocore.Event{}, false
	}
	return r.effectEvent(x, nil, rec), true
}

func (r *rehearsalRun) loopEnd(x *actionExec, _ step, rec automationrpc.ActionRecord) (autocore.Event, bool) {
	if rec.Status != automationrpc.StatusOK {
		return autocore.Event{Kind: autocore.KindLoop, Status: autocore.StatusFailed, Detail: map[string]string{"code": rec.Detail}}, true
	}
	if x.signal != signalNone {
		return autocore.Event{}, false
	}
	return autocore.Event{Kind: autocore.KindLoop, Status: autocore.StatusOK, Port: "done"}, true
}

func (r *rehearsalRun) waitEvent(_ *actionExec, s step, rec automationrpc.ActionRecord) (autocore.Event, bool) {
	if rec.Status != automationrpc.StatusOK {
		return autocore.Event{Kind: autocore.KindWait, Status: resultStatus(rec.Status), Detail: map[string]string{"code": rec.Detail}}, true
	}
	p, _ := s.Params.(automation.DelayAction)
	return autocore.Event{Kind: autocore.KindWait, Status: autocore.StatusOK, Detail: map[string]string{"ms": strconv.Itoa(p.Ms)}}, true
}

func (r *rehearsalRun) stopEvent(*actionExec, step, automationrpc.ActionRecord) (autocore.Event, bool) {
	return autocore.Event{Kind: autocore.KindSkip, Status: autocore.StatusSkipped, Detail: map[string]string{"code": "stopped"}}, true
}

var apiPorts = map[string][2]string{
	"http_get": {"ok", "failure"}, "http_post": {"ok", "failure"}, "points_spend": {"enough", "notEnough"},
}

func (r *rehearsalRun) effectEvent(x *actionExec, s step, rec automationrpc.ActionRecord) autocore.Event {
	e := autocore.Event{Kind: autocore.KindEffect, Status: resultStatus(rec.Status)}
	if rec.Detail != "" {
		e.Detail = map[string]string{"code": rec.Detail}
	}
	if s != nil {
		e.Detail = r.effectDetail(x, s, rec)
		if ports, found := apiPorts[s.Type]; found {
			e.Port = ports[1]
			if rec.Status == automationrpc.StatusOK {
				e.Port = ports[0]
			}
		}
	}
	return e
}

var controlSteps = map[string]bool{"if": true, "parallel": true, "random_pick": true, "loop": true, "delay": true, "stop": true}

func (r *rehearsalRun) sayEvent(s step, rec automationrpc.ActionRecord) autocore.Event {
	e := autocore.Event{Kind: autocore.KindSay, Status: resultStatus(rec.Status)}
	if missing := r.expanded[s]["missing"]; missing != "" {
		e.Detail = map[string]string{"missing": missing}
	}
	for _, o := range r.chat.lines {
		e.Lines = append(e.Lines, o.Text)
		e.LineStyles = append(e.LineStyles, lineStyle(o))
	}
	if len(e.Lines) == 0 && e.Status == autocore.StatusOK {
		e.Status = autocore.StatusSkipped
		if e.Detail == nil {
			e.Detail = map[string]string{}
		}
		e.Detail["code"] = "empty"
	}
	return e
}

func lineStyle(o module.Output) autocore.LineStyle {
	switch o.Type {
	case outgress.TypeAnnounce:
		color := o.Color
		if color == "" {
			color = "primary"
		}
		return autocore.LineStyle{Mode: "announce", Color: color}
	case outgress.TypePin:
		return autocore.LineStyle{Mode: "pin"}
	case outgress.TypeShoutout:
		return autocore.LineStyle{Mode: "shoutout", Target: o.To}
	}
	return autocore.LineStyle{Mode: "chat"}
}

func resultStatus(status string) string {
	switch status {
	case automationrpc.StatusOK, automationrpc.StatusSent:
		return autocore.StatusOK
	case automationrpc.StatusSkipped:
		return autocore.StatusSkipped
	}
	return autocore.StatusFailed
}

func definitionPath(s step, id string) string {
	rest := strings.TrimPrefix(s.EffectKey, "auto:"+id+":")
	var b strings.Builder
	for i, part := range strings.Split(rest, ".") {
		switch {
		case isDigits(part) && i == 0:
			b.WriteString("actions[" + part + "]")
		case isDigits(part):
			b.WriteString("[" + part + "]")
		default:
			b.WriteString(labelPath(part))
		}
	}
	return b.String()
}

func labelPath(label string) string {
	switch {
	case label == "body":
		return ".params.actions"
	case len(label) > 1 && label[0] == 'b' && isDigits(label[1:]):
		return ".params.branches[" + label[1:] + "].actions"
	}
	return ".params." + label
}

func isDigits(text string) bool {
	return text != "" && strings.Trim(text, "0123456789") == ""
}
