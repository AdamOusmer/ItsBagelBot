// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"

	"ItsBagelBot/internal/domain/automation"
	autocore "ItsBagelBot/pkg/automation"
)

func (p *Pipeline) automationIntN(n int) int {
	return p.automations.intN(n)
}

func (p *execPorts) conditionChance(_ context.Context, _ *AutomationRun, c automation.ChanceCondition) (bool, error) {
	return p.rand.automationIntN(100) < c.Percent, nil
}

func (p *execPorts) conditionCounter(ctx context.Context, run *AutomationRun, c automation.CounterCondition) (bool, error) {
	if p.loyalty == nil {
		return false, nil
	}
	counter, _, err := p.loyalty.CounterPeek(ctx, CounterTarget{BroadcasterID: run.BroadcasterID, Name: c.Name, ViewerID: run.Viewer.ID})
	if err != nil {
		return false, err
	}
	return autocore.CompareOrdered(c.Op, counter.Value, c.Value), nil
}

func (p *execPorts) conditionPoints(ctx context.Context, run *AutomationRun, c automation.PointsCondition) (bool, error) {
	if p.loyalty == nil || run.Viewer.ID == 0 {
		return false, nil
	}
	balance, err := p.loyalty.BalanceGet(ctx, run.BroadcasterID, run.Viewer.ID)
	if err != nil {
		return false, err
	}
	return autocore.CompareOrdered(c.Op, balance.Points, c.Value), nil
}

func (p *execPorts) conditionArgRegex(_ context.Context, run *AutomationRun, c automation.ArgRegexCondition) (bool, error) {
	return c.Compiled != nil && c.Compiled.MatchString(run.Args), nil
}

func (p *execPorts) conditionCooldown(ctx context.Context, run *AutomationRun, c automation.CooldownCondition) (bool, error) {
	if p.cooldowns == nil {
		return false, nil
	}
	return p.cooldowns.claimCooldownWindows(ctx, run.BroadcasterID, runCooldownSubject(run).windows(c))
}
