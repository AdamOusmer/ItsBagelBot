// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"

	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/lifecycle"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"

	"go.uber.org/zap"
)

type runAdmission struct {
	AccountCreatedAt int64 `json:"account_created_at,omitempty"`
	Generation       int64 `json:"generation,omitempty"`
}

func admissionOf(s channelruntime.Snapshot) runAdmission {
	return runAdmission{AccountCreatedAt: s.AccountCreatedAt, Generation: s.State.AdmissionGeneration}
}

func (a runAdmission) holds(current channelruntime.Snapshot) bool {
	return a == runAdmission{} || a == admissionOf(current)
}

func (p *Pipeline) pinAdmission(ctx context.Context, run *AutomationRun) {
	if run.Admission != (runAdmission{}) {
		return
	}
	current, _, err := p.runtimeAdmission(ctx, run.BroadcasterID)
	if err != nil {
		p.log.Warn("automations: paused run not tied to the channel state", zap.String("run_id", run.ID), zap.Error(err))
		return
	}
	if current.State.RuntimeState != lifecycle.Dormant {
		run.Admission = admissionOf(current)
	}
}

func (p *Pipeline) premiumLapsed(ctx context.Context, run *AutomationRun) bool {
	if !p.automationsLockedFor(ctx, run.BroadcasterID) {
		return false
	}
	run.Record.Outcome, run.Record.Reason = automationrpc.OutcomeLimited, "premium_required"
	return true
}

func (p *Pipeline) admissionLost(ctx context.Context, run *AutomationRun) bool {
	current, allowed, err := p.runtimeAdmission(ctx, run.BroadcasterID)
	switch {
	case err != nil:
		p.log.Warn("automations: channel state unavailable, run stopped", zap.String("run_id", run.ID), zap.Error(err))
		run.Record.Outcome, run.Record.Reason = automationrpc.OutcomeFailed, "store_error"
	case allowed && run.Admission.holds(current):
		return false
	default:
		run.Record.Outcome, run.Record.Reason = automationrpc.OutcomeFailed, queueReasonCanceled
	}
	return true
}

func (p *Pipeline) recipeGone(ctx context.Context, run *AutomationRun) bool {
	if p.automations.Source == nil {
		return false
	}
	index, err := p.automations.Source.AutomationIndex(ctx, run.BroadcasterID)
	if err != nil {
		p.log.Warn("automations: recipe unavailable, queued run goes on", zap.String("run_id", run.ID), zap.Error(err))
		return false
	}
	if index.Plan(run.Plan.Automation.ID) != nil {
		return false
	}
	run.Record.Outcome, run.Record.Reason = automationrpc.OutcomeLimited, durableReasonChanged
	return true
}

func (p *Pipeline) queuedRunStopped(ctx context.Context, run *AutomationRun) bool {
	return p.premiumLapsed(ctx, run) || p.recipeGone(ctx, run) || p.admissionLost(ctx, run)
}

func (p *Pipeline) continuationStopped(ctx context.Context, c continuation) bool {
	if p.premiumLapsed(ctx, c.run) {
		return true
	}
	return !c.startsWithInternalStep() && p.admissionLost(ctx, c.run)
}
