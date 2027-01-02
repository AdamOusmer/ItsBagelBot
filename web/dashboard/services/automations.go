// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"

	domain "ItsBagelBot/internal/domain/automation"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	automationsrpc "ItsBagelBot/internal/domain/rpc/automations"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

func automationListKey(userID twitchID) string { return fabric.FamilyAutomations.Key(userID) }

func (s *Services) automationSubject(verb string) string {
	return s.Config.Subjects.Modules + ".automation." + verb
}

func automationReason(r domainrpc.Refusal) string {
	if r.Error != "" {
		return r.Error
	}
	return string(r.Code)
}

func automationRequireOK(r domainrpc.Refusal) error {
	if reason := automationReason(r); reason != "" {
		return errors.New(reason)
	}
	return nil
}

type AutomationInput struct {
	ID               string
	Name             string
	Enabled          bool
	Definition       domain.Definition
	Preview          string
	ExpectedRevision *int64
}

type AutomationWrite struct {
	OK         bool
	Automation domain.Automation
	Error      string
	Code       domainrpc.Code
	Issues     []domain.Issue
	Conflict   bool
}

type AutomationRunResult struct {
	OK    bool
	RunID string
	Error string
	Code  string
}

type AlertUpgradeInput struct {
	Name              string
	Enabled           bool
	Definition        domain.Definition
	Preview           string
	EnableKey         string
	ExpectedModuleRev int
}

type AlertDowngradeInput struct {
	ID                string
	EnableKey         string
	Message           string
	Enabled           bool
	ExpectedRevision  *int64
	ExpectedModuleRev int
}

type AlertDowngradeResult struct {
	OK       bool
	Conflict bool
	Code     domainrpc.Code
	Error    string
}

func (s *Services) loadAutomations(ctx context.Context, userID twitchID) ([]domain.Automation, error) {
	items := []domain.Automation{}
	for page := 1; page > 0; {
		reply, err := rpc.Request[automationrpc.ListReply](ctx, s.RPC, rpc.Call{Subject: s.automationSubject(automationrpc.VerbList), Body: automationrpc.ListRequest{UserID: userID, Page: page}, Timeout: rpc.ReadTimeout})
		if err == nil {
			err = automationRequireOK(reply.Refusal)
		}
		if err != nil {
			return nil, err
		}
		items = append(items, reply.Automations...)
		page = reply.NextPage
	}
	return items, nil
}

func (s *Services) AutomationList(ctx context.Context, userID twitchID) ([]domain.Automation, error) {
	return fabric.ReadKey(ctx, s.Fabric, automationListKey(userID), fabric.PolicyEntity, func(ctx context.Context) ([]domain.Automation, error) {
		return s.loadAutomations(ctx, userID)
	})
}

func (s *Services) AutomationSummaries(ctx context.Context, userID twitchID) ([]domain.Summary, error) {
	return fabric.ReadKey(ctx, s.Fabric, automationListKey(userID)+":summaries", fabric.PolicyEntity, func(ctx context.Context) ([]domain.Summary, error) {
		reply, err := rpc.Request[automationrpc.SummariesReply](ctx, s.RPC, rpc.Call{Subject: s.automationSubject(automationrpc.VerbSummaries), Body: map[string]string{"user_id": userID}, Timeout: rpc.ReadTimeout})
		if err == nil {
			err = automationRequireOK(reply.Refusal)
		}
		if err != nil {
			return nil, err
		}
		return append([]domain.Summary{}, reply.Automations...), nil
	})
}

func (s *Services) AutomationGet(ctx context.Context, userID, id string) (*domain.Automation, error) {
	reply, err := rpc.Reply[automationrpc.GetReply](ctx, s.RPC, rpc.Call{Subject: s.automationSubject(automationrpc.VerbGet), Body: automationrpc.GetRequest{UserID: userID, ID: id}, Timeout: rpc.ReadTimeout})
	if err != nil {
		return nil, err
	}
	if reply.Code == domainrpc.CodeNotFound {
		return nil, nil
	}
	return reply.Automation, automationRequireOK(reply.Refusal)
}

func (s *Services) AutomationRuns(ctx context.Context, userID, automationID string, limit int) ([]automationrpc.RunRecord, error) {
	if limit == 0 {
		limit = domain.RunsKept
	}
	body := automationrpc.RunsRequest{BroadcasterID: userID, AutomationID: automationID, Limit: limit}
	reply, err := rpc.Request[automationrpc.RunsReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Automations + ".runs", Body: body, Timeout: rpc.ReadTimeout})
	if err != nil {
		return nil, err
	}
	return emptyIfNil(reply.Runs), automationRequireOK(reply.Refusal)
}

func automationWriteOf(reply automationrpc.UpsertReply) AutomationWrite {
	refused := automationReason(reply.Refusal) != "" || reply.Conflict
	unsaved := len(reply.Issues) > 0 || reply.Automation == nil
	if !refused && !unsaved {
		return AutomationWrite{OK: true, Automation: *reply.Automation, Issues: []domain.Issue{}}
	}
	codeConflict := reply.Code == domainrpc.CodeConflict && len(reply.Issues) == 0
	conflict := reply.Conflict || codeConflict
	return AutomationWrite{Error: reply.Error, Code: reply.Code, Issues: emptyIfNil(reply.Issues), Conflict: conflict}
}

func (s *Services) AutomationUpsert(ctx context.Context, userID twitchID, in AutomationInput) (AutomationWrite, error) {
	definition, err := codec.Marshal(in.Definition)
	if err != nil {
		return AutomationWrite{}, err
	}
	body := automationrpc.UpsertRequest{UserID: userID, ID: in.ID, Name: in.Name, Enabled: in.Enabled, Definition: definition, Preview: in.Preview, ExpectedRevision: in.ExpectedRevision}
	return s.automationWriteCall(ctx, automationrpc.VerbUpsert, body, []string{automationListKey(userID)})
}

func (s *Services) automationWriteCall(ctx context.Context, verb string, body any, invalidated []string) (AutomationWrite, error) {
	reply, err := rpc.Request[automationrpc.UpsertReply](ctx, s.RPC, rpc.Call{Subject: s.automationSubject(verb), Body: body, Timeout: rpc.WriteTimeout})
	if err != nil {
		return AutomationWrite{}, err
	}
	s.Fabric.Invalidate(invalidated...)
	return automationWriteOf(reply), nil
}

type AutomationToggle struct {
	ID               string
	Enabled          bool
	ExpectedRevision *int64
}

func (s *Services) AutomationSetEnabled(ctx context.Context, userID string, toggle AutomationToggle) (AutomationWrite, error) {
	body := automationrpc.SetEnabledRequest{UserID: userID, ID: toggle.ID, Enabled: toggle.Enabled, ExpectedRevision: toggle.ExpectedRevision}
	return s.automationWriteCall(ctx, automationrpc.VerbSetEnabled, body, []string{automationListKey(userID)})
}

func (s *Services) AutomationUpgradeAlert(ctx context.Context, userID string, in AlertUpgradeInput) (AutomationWrite, error) {
	definition, err := codec.Marshal(in.Definition)
	if err != nil {
		return AutomationWrite{}, err
	}
	body := automationrpc.UpgradeAlertRequest{UserID: userID, Name: in.Name, Enabled: in.Enabled, Definition: definition, Preview: in.Preview, EnableKey: in.EnableKey, ExpectedModuleRev: &in.ExpectedModuleRev}
	return s.automationWriteCall(ctx, automationrpc.VerbUpgrade, body, []string{automationListKey(userID), fabric.FamilyModules.Key(userID)})
}

func (s *Services) AutomationDowngradeAlert(ctx context.Context, userID string, in AlertDowngradeInput) (AlertDowngradeResult, error) {
	body := automationrpc.DowngradeAlertRequest{UserID: userID, ID: in.ID, EnableKey: in.EnableKey, Message: in.Message, Enabled: in.Enabled, ExpectedRevision: in.ExpectedRevision, ExpectedModuleRev: &in.ExpectedModuleRev}
	reply, err := rpc.Request[automationrpc.DowngradeAlertReply](ctx, s.RPC, rpc.Call{Subject: s.automationSubject(automationrpc.VerbDowngrade), Body: body, Timeout: rpc.WriteTimeout})
	if err != nil {
		return AlertDowngradeResult{}, err
	}
	s.Fabric.Invalidate(automationListKey(userID), fabric.FamilyModules.Key(userID))
	if automationReason(reply.Refusal) != "" || reply.Conflict {
		return AlertDowngradeResult{Conflict: reply.Conflict, Code: reply.Code, Error: reply.Error}, nil
	}
	return AlertDowngradeResult{OK: true}, nil
}

func (s *Services) AutomationDelete(ctx context.Context, userID, id string) (bool, error) {
	reply, err := rpc.Request[automationrpc.DeleteReply](ctx, s.RPC, rpc.Call{Subject: s.automationSubject(automationrpc.VerbDelete), Body: automationrpc.DeleteRequest{UserID: userID, ID: id}, Timeout: rpc.WriteTimeout})
	if err != nil {
		return false, err
	}
	s.Fabric.Invalidate(automationListKey(userID))
	return automationReason(reply.Refusal) == "" && reply.Deleted, nil
}

func (s *Services) AutomationValidate(ctx context.Context, userID, name string, definition domain.Definition) ([]domain.Issue, error) {
	raw, err := codec.Marshal(definition)
	if err != nil {
		return nil, err
	}
	reply, err := rpc.Request[automationrpc.ValidateReply](ctx, s.RPC, rpc.Call{Subject: s.automationSubject(automationrpc.VerbValidate), Body: automationrpc.ValidateRequest{UserID: userID, Name: name, Definition: raw}, Timeout: rpc.WriteTimeout})
	if err != nil {
		return nil, err
	}
	return emptyIfNil(reply.Issues), automationRequireOK(reply.Refusal)
}

func (s *Services) AutomationRunNow(ctx context.Context, userID, name string) (AutomationRunResult, error) {
	body := automationsrpc.RunRequest{BroadcasterID: userID, Name: name, Source: automationsrpc.SourceDashboard, RequestID: uuid.NewString()}
	reply, err := rpc.Request[automationsrpc.RunReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Automations + ".run", Body: body, Timeout: rpc.WriteTimeout})
	if err != nil {
		return AutomationRunResult{}, err
	}
	if reply.Accepted {
		return AutomationRunResult{OK: true, RunID: reply.RunID}, nil
	}
	return AutomationRunResult{Error: reply.Error, Code: string(reply.Code)}, nil
}

func (s *Services) AutomationRehearse(ctx context.Context, req automationsrpc.RehearseRequest) (automationsrpc.RehearseReply, error) {
	return rpc.Request[automationsrpc.RehearseReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Automations + ".rehearse", Body: req, Timeout: rpc.ReadTimeout})
}

func (s *Services) AutomationTimeLeftNames(ctx context.Context, userID string) (map[string]bool, error) {
	rows, err := s.AutomationList(ctx, userID)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, row := range rows {
		for _, name := range domain.LeftCommandNames(row.Definition) {
			names[domain.NormalizeCommandName(name)] = true
		}
	}
	return names, nil
}

func AutomationOthers(rows []domain.Automation, exceptID string) []map[string]string {
	others := []map[string]string{}
	for _, row := range rows {
		if row.ID != exceptID {
			others = append(others, map[string]string{"id": row.ID, "name": row.Name})
		}
	}
	return slices.Clip(others)
}
