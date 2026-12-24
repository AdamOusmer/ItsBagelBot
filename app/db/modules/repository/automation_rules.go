// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/modules/ent"
	entautomation "ItsBagelBot/app/db/modules/ent/automation"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/pkg/entutil"
)

func checkAutomationRules(ctx context.Context, client *ent.AutomationClient, draft automationDraft) error {
	query := client.Query().Where(entautomation.UserID(draft.userID))
	if draft.in.ID == "" {
		// Two concurrent imports would each count a stale total and both insert past the cap, so the count holds the row locks.
		query.Where(entutil.ForUpdate)
	}
	rows, err := query.All(ctx)
	if err != nil {
		return err
	}
	stored, err := automationViews(rows)
	if err != nil {
		return err
	}
	issues := automation.ChannelIssues(automation.Automation{ID: draft.in.ID, Name: draft.in.Name, Definition: draft.def}, stored)
	if len(issues) == 0 {
		return nil
	}
	return &AutomationRefusal{Code: refusalCode(issues), Issues: issues}
}

func refusalCode(issues []automation.Issue) rpc.Code {
	if automation.IsNamingConflict(issues) {
		return rpc.CodeConflict
	}
	return rpc.CodeInvalid
}

func knownAutomationIDs(ctx context.Context, client *ent.AutomationClient, userID uint64) (map[string]bool, error) {
	ids, err := client.Query().Where(entautomation.UserID(userID)).IDs(ctx)
	if err != nil {
		return nil, err
	}
	known := make(map[string]bool, len(ids))
	for _, id := range ids {
		known[id] = true
	}
	return known, nil
}
