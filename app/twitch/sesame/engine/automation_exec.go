// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/outgress"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
)

const outcomeDeferred = "deferred"

var ErrActionUnsupported = errors.New("action unsupported")

type statusError struct{ status, detail string }

func (e statusError) Error() string { return e.detail }

func (e statusError) Is(target error) bool {
	return target == ErrActionUnsupported && e.status == automationrpc.StatusUnsupported
}

func failure(detail string) error { return statusError{automationrpc.StatusFailed, detail} }

func limited(detail string) error { return statusError{automationrpc.StatusLimited, detail} }

func skipped(detail string) error { return statusError{automationrpc.StatusSkipped, detail} }

func unsupported(detail string) error { return statusError{automationrpc.StatusUnsupported, detail} }

func succeeded(detail string) error { return statusError{automationrpc.StatusOK, detail} }

func classify(err error) (status, detail string) {
	if err == nil {
		return automationrpc.StatusOK, ""
	}
	if se, ok := err.(statusError); ok {
		return se.status, se.detail
	}
	return classifyWrapped(err)
}

func classifyWrapped(err error) (status, detail string) {
	var se statusError
	if errors.As(err, &se) {
		return se.status, se.detail
	}
	return automationrpc.StatusFailed, err.Error()
}

type signal int

const (
	signalNone signal = iota
	signalStop
	signalDelay
	signalRetry
)

// iter is the loop iteration path the frame resumes under; it scopes effect dedup.
type resume struct {
	steps []automation.Step
	loop  *loopCursor
	iter  string
}

type step = *automation.Step

type runBudget struct {
	delayMS int
	segment int
	handled int
}

type actionExec struct {
	ports   execPorts
	ctx     context.Context
	run     *AutomationRun
	emit    module.Emit
	bid     string
	budget  runBudget
	flushes int
	pending []module.Output
	signal  signal
	delayMS int
	rest    []resume
	tctx    *module.Context
	vars    runVars
	buf     []byte
	iter    string
	site    string
	rolls   int
	started time.Time
}

func (p *Pipeline) newActionExec(ctx context.Context, run *AutomationRun, emit module.Emit) *actionExec {
	return newExecWith(p.ports(), ctx, run, emit)
}

func newExecWith(ports execPorts, ctx context.Context, run *AutomationRun, emit module.Emit) *actionExec {
	x := getActionExec()
	x.ports, x.ctx, x.run, x.emit = ports, ctx, run, emit
	x.iter, x.started = run.Iter, x.ports.now()
	x.bid = run.Channel
	if x.bid == "" {
		x.bid = strconv.FormatUint(run.BroadcasterID, 10)
	}
	return x
}

func (x *actionExec) execute() {
	run := x.run
	if run.Plan.StepCount > 0 {
		run.Record.Actions = make([]automationrpc.ActionRecord, 0, run.Plan.StepCount)
	}
	if run.Tree == nil {
		run.Tree = new(runTree)
	}
	x.execList(run.Plan.Steps)
	x.conclude()
}

func (x *actionExec) runLists(lists []resume) {
	for k, r := range lists {
		x.resumeFrame(r)
		switch x.signal {
		case signalDelay:
			x.rest = append(x.rest, lists[k+1:]...)
			return
		case signalStop:
			return
		}
	}
}

func (x *actionExec) resumeFrame(r resume) {
	x.iter = r.iter
	if r.loop != nil {
		x.iterate(*r.loop)
		return
	}
	x.execList(r.steps)
}

func (x *actionExec) execList(list []automation.Step) {
	for i := range list {
		x.step(&list[i])
		x.yieldIfSlow()
		if x.signal == signalNone {
			continue
		}
		x.pauseList(list, i)
		return
	}
}

func (x *actionExec) pauseList(list []automation.Step, index int) {
	if x.signal == signalRetry {
		x.signal = signalDelay
		x.rest = append(x.rest, resume{steps: list[index:], iter: x.iter})
		return
	}
	if x.signal == signalDelay && index+1 < len(list) {
		x.rest = append(x.rest, resume{steps: list[index+1:], iter: x.iter})
	}
}

// Fetches and store calls block the event lane; past the budget the remaining steps move to a continuation.
func (x *actionExec) yieldIfSlow() {
	budget := x.ports.segment
	if budget == 0 {
		budget = maxSyncSegment
	}
	if x.signal == signalNone && x.ports.now().Sub(x.started) > budget {
		x.signal, x.delayMS = signalDelay, 1
	}
}

func (x *actionExec) step(s step) {
	if !s.Internal && x.run.Tree.visits.Add(1) > automation.MaxStepVisitsPerRun {
		x.recordLimited(s, "max_steps")
		x.signal = signalStop
		return
	}
	x.run.Record.Actions = append(x.run.Record.Actions, automationrpc.ActionRecord{Index: s.Index, Type: s.Type, Status: automationrpc.StatusOK})
	slot := len(x.run.Record.Actions) - 1
	if x.ports.obs != nil {
		x.ports.obs.enter(x, s)
	}
	x.site, x.rolls = s.EffectKey, 0
	err := x.dispatch(s)
	if x.signal == signalRetry {
		x.run.Record.Actions = x.run.Record.Actions[:slot]
		return
	}
	status, detail := classify(err)
	x.run.Record.Actions[slot].Status, x.run.Record.Actions[slot].Detail = status, detail
	if x.ports.obs != nil {
		x.ports.obs.done(x, s, x.run.Record.Actions[slot])
	}
}

func (x *actionExec) dispatch(s step) error {
	if !s.Enabled {
		return skipped("disabled")
	}
	handler, known := actionTable[s.Type]
	if !known {
		return failure("unknown_type")
	}
	if s.Internal || automation.IsBranching(s.Type) {
		return handler(x, s)
	}
	if x.run.Tree.executed.Add(1) > automation.MaxActions {
		return limited("max_actions")
	}
	return handler(x, s)
}

func (x *actionExec) outcome() string {
	good, bad := tallyRecords(x.run.Record.Actions)
	switch {
	case bad <= x.budget.handled:
		return automationrpc.OutcomeOK
	case good == 0:
		return automationrpc.OutcomeFailed
	default:
		return automationrpc.OutcomePartial
	}
}

func (x *actionExec) conclude() {
	x.flush()
	if x.signal != signalDelay || len(x.rest) == 0 {
		x.run.Record.Outcome = x.outcome()
		return
	}
	x.startContinuation(detachRun(x.run))
	x.run.Record.Outcome = outcomeDeferred
}

func (x *actionExec) recordLimited(s step, detail string) {
	rec := automationrpc.ActionRecord{Index: s.Index, Type: s.Type, Status: automationrpc.StatusLimited, Detail: detail}
	x.run.Record.Actions = append(x.run.Record.Actions, rec)
	if x.ports.obs != nil {
		x.ports.obs.done(x, s, rec)
	}
}

func (x *actionExec) out(typ string) module.Output {
	return module.Output{Type: typ, BroadcasterID: x.bid}
}

func (x *actionExec) queue(o module.Output) error {
	o, ok := x.ports.chat.prepareCommand(o)
	if !ok {
		return skipped("empty")
	}
	x.pending = append(x.pending, o)
	if o.Type == outgress.TypeChat {
		return nil
	}
	if o.ActionSlot != "" {
		x.run.Record.Actions[len(x.run.Record.Actions)-1].Slot = o.ActionSlot
		return statusError{automationrpc.StatusSent, rewardQueued}
	}
	return statusError{status: automationrpc.StatusSent}
}

func (x *actionExec) queueText(o module.Output) error {
	if o.Type != outgress.TypeChat {
		return x.queue(o)
	}
	start := len(x.pending)
	x.pending = x.ports.chat.appendChatLines(x.pending, o)
	if len(x.pending) == start {
		return skipped("empty")
	}
	return nil
}

func (x *actionExec) flush() {
	// emit must not retain items: the buffer is reused after the call.
	items := x.pending
	switch len(items) {
	case 0:
	case 1:
		x.emit(&items[0])
	default:
		x.emitBatch(items)
	}
	clear(items)
	x.pending = items[:0]
}

func (x *actionExec) emitBatch(items []module.Output) {
	x.flushes++
	batch := GetOutput()
	batch.Type = outgress.TypeBatch
	batch.BroadcasterID = x.bid
	batch.BatchID = x.run.replayKey() + ":" + strconv.Itoa(x.budget.segment) + ":" + strconv.Itoa(x.flushes)
	batch.Items = items
	x.emit(batch)
	PutOutput(batch)
}

func (x *actionExec) identity() string { return x.run.identity() }
