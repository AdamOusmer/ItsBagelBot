// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	flow "ItsBagelBot/pkg/automation"

	"ItsBagelBot/web/dashboard/services"
)

var userFailureCodes = map[string]bool{"missing_scope": true, "duplicate_title": true, "not_affiliate": true, "reward_failed": true}

func (a actor) flowDenial() map[string]any {
	if _, message := a.writeDenial(); message != "" {
		return map[string]any{"ok": false, "reason": "denied", "error": message}
	}
	return nil
}

func (a actor) failedReply(result services.FlowResult) map[string]any {
	reply := map[string]any{"ok": false, "reason": "failed"}
	if userFailureCodes[result.Error] {
		reply["error"] = a.tr(result.Error)
	}
	return reply
}

func (a actor) refusalReply(result services.FlowResult) map[string]any {
	if result.Reason == "failed" {
		return a.failedReply(result)
	}
	return map[string]any{"ok": false, "reason": result.Reason}
}

func (a actor) saveReply(result services.FlowResult) map[string]any {
	if result.OK() {
		return okSaveReply(result)
	}
	switch result.Reason {
	case "invalid", "conflict":
		return map[string]any{"ok": false, "reason": result.Reason, "issues": issuesOrEmpty(result)}
	case "needs_upgrade":
		return map[string]any{"ok": false, "reason": "needs_upgrade", "upgrade": result.Upgrade}
	case "denied":
		return map[string]any{"ok": false, "reason": "denied", "error": result.Error}
	case "failed":
		return a.failedReply(result)
	}
	return map[string]any{"ok": false, "reason": "not_found"}
}

func issuesOrEmpty(result services.FlowResult) any {
	if result.Issues == nil {
		return []any{}
	}
	return result.Issues
}

func okSaveReply(result services.FlowResult) map[string]any {
	stored := result.Flow
	reply := map[string]any{
		"ok": true, "id": flow.FlowRouteID(stored.Ref), "name": stored.Name, "enabled": stored.Enabled,
		"revision": stored.Revision, "warnings": warningsOf(result),
	}
	if result.Upgrade != nil {
		reply["upgrade"] = result.Upgrade
	}
	if reward, managed := services.ManagedRewardOf(stored.Definition); managed {
		reply["rewardId"] = reward.RewardID
	}
	return reply
}

func warningsOf(result services.FlowResult) []string {
	if result.Warnings == nil {
		return []string{}
	}
	return result.Warnings
}

func (a actor) toggleReply(result services.FlowResult) map[string]any {
	if result.OK() {
		return map[string]any{"ok": true, "enabled": result.Enabled, "revision": result.Revision, "warnings": warningsOf(result)}
	}
	return a.refusalReply(result)
}

func (a actor) deleteReply(result services.FlowResult) map[string]any {
	if result.OK() {
		return map[string]any{"ok": true}
	}
	return a.refusalReply(result)
}
