// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/automation"
	autocore "ItsBagelBot/pkg/automation"
)

func (p *execPorts) conditionPerm(_ context.Context, run *AutomationRun, c automation.PermCondition) (bool, error) {
	required, _ := module.ParsePerm(c.Level)
	return runRole(run).Allows(required), nil
}

func runRole(run *AutomationRun) module.Role {
	switch {
	case run.Ctx != nil:
		return run.Ctx.Chatter()
	case run.Env == nil:
		return module.RoleBroadcaster
	default:
		return run.DetachedRole
	}
}

func (p *execPorts) conditionUsers(_ context.Context, run *AutomationRun, c automation.UsersCondition) (bool, error) {
	return autocore.UserPasses(run.Viewer.Login, run.Viewer.ID, &c), nil
}

func (p *execPorts) conditionCategory(ctx context.Context, run *AutomationRun, c automation.CategoryCondition) (bool, error) {
	if p.streamInfo == nil {
		return false, nil
	}
	res, err := p.streamInfo.Lookup(ctx, run.Channel, "")
	if err != nil {
		return false, err
	}
	return autocore.ListPasses(res.GameName, c.Allow, c.Deny), nil
}

func (p *execPorts) conditionLive(ctx context.Context, run *AutomationRun, c automation.LiveCondition) (bool, error) {
	if p.live == nil {
		return false, nil
	}
	live, err := p.live.IsLive(ctx, run.BroadcasterID)
	if err != nil {
		return false, err
	}
	return live == (c.State == "live"), nil
}

func (p *execPorts) conditionFollow(ctx context.Context, run *AutomationRun, c automation.FollowCondition) (bool, error) {
	if run.Viewer.ID == 0 || p.followage == nil {
		return false, nil
	}
	result, err := p.followage.Lookup(ctx, FollowageQuery{
		BroadcasterID: strconv.FormatUint(run.BroadcasterID, 10),
		TargetID:      strconv.FormatUint(run.Viewer.ID, 10),
		Trial:         run.Env != nil && run.Env.Trial(),
	})
	if err != nil {
		return false, err
	}
	return result.Following && p.meetsAgeDays(result.FollowedAt, c.MinDays), nil
}

func (p *execPorts) conditionAccountAge(ctx context.Context, run *AutomationRun, c automation.AccountAgeCondition) (bool, error) {
	if run.Viewer.ID == 0 || p.accountAge == nil {
		return false, nil
	}
	result, err := p.accountAge.Lookup(ctx, strconv.FormatUint(run.Viewer.ID, 10), "")
	if err != nil {
		return false, err
	}
	return result.UserFound && p.meetsAgeDays(result.CreatedAt, c.MinDays), nil
}

func (p *execPorts) meetsAgeDays(at time.Time, days int) bool {
	return !at.IsZero() && p.now().Sub(at) >= time.Duration(days)*24*time.Hour
}
