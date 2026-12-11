// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package notifications

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/web"

	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/laravel/kit"
	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/services"
)

const (
	maxTitleLength = 120
	maxBodyLength  = 2000
	scopeBroadcast = "broadcast"
	scopeDirect    = "direct"
	allUsers       = "all users"
)

var levels = []string{"info", "success", "warning", "critical"}

type actionSpec[P any] struct {
	name   string
	parse  func(*web.Request) (P, *actions.Refusal)
	target func(P) string
	detail func(P) string
	notice func(*web.Request, P) string
	run    func(context.Context, *services.Services, *access.Admin, P) error
}

func execute[P any](r *web.Request, spec actionSpec[P]) *web.Response {
	admin := access.RequireRole(r, access.NotificationsSend)
	if admin == nil {
		return actions.Forbidden(r)
	}
	payload, refusal := spec.parse(r)
	if refusal != nil {
		return actions.Refuse(r, refusal)
	}
	svc := services.From(r.Context())
	entry := actions.Entry{Admin: admin, Action: spec.name, Target: spec.target(payload)}
	if spec.detail != nil {
		entry.Detail = spec.detail(payload)
	}
	return actions.Audited(r, entry,
		func(ctx context.Context) (struct{}, error) { return struct{}{}, spec.run(ctx, svc, admin, payload) },
		func(struct{}) *web.Response { return actions.Ok(r, spec.notice(r, payload), nil) },
	)
}

type sendFields struct {
	scope, targetUserID, targetUsername, title, body, level, expiresRaw string
}

type sendForm struct {
	sendFields
	expiresAt *time.Time
	target    string
}

var expiryLayouts = []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"}

func parseExpiry(raw string) (time.Time, bool) {
	for _, layout := range expiryLayouts {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed.UTC().Truncate(time.Millisecond), true
		}
	}
	return time.Time{}, false
}

func trimmed(values map[string]string, name string) string { return importer.TrimJS(values[name]) }

func readFields(values map[string]string) sendFields {
	level := trimmed(values, "level")
	if _, given := values["level"]; !given {
		level = "info"
	}
	return sendFields{
		scope:          trimmed(values, "scope"),
		targetUserID:   trimmed(values, "target_user_id"),
		targetUsername: trimmed(values, "target_username"),
		title:          kit.UTF16Prefix(trimmed(values, "title"), maxTitleLength),
		body:           kit.UTF16Prefix(trimmed(values, "body"), maxBodyLength),
		level:          level,
		expiresRaw:     trimmed(values, "expires_at"),
	}
}

func missingDirectTarget(f sendFields) bool {
	return f.scope == scopeDirect && f.targetUserID == "" && f.targetUsername == ""
}

func missingText(f sendFields) bool { return f.title == "" || f.body == "" }

func unknownScope(f sendFields) bool { return f.scope != scopeBroadcast && f.scope != scopeDirect }

var sendRules = []struct {
	bad     func(sendFields) bool
	message string
}{
	{unknownScope, "invalid scope"},
	{missingDirectTarget, "target user id or username required"},
	{missingText, "title and body are required"},
	{func(f sendFields) bool { return !slices.Contains(levels, f.level) }, "invalid level"},
}

func audienceOf(fields sendFields) string {
	if fields.scope != scopeDirect {
		return allUsers
	}
	if fields.targetUserID != "" {
		return fields.targetUserID
	}
	return fields.targetUsername
}

func parseSend(r *web.Request) (sendForm, *actions.Refusal) {
	fields := readFields(forms.Values(r))
	for _, rule := range sendRules {
		if rule.bad(fields) {
			return sendForm{}, actions.BadRequest(rule.message)
		}
	}
	form := sendForm{sendFields: fields, target: audienceOf(fields)}
	if fields.expiresRaw == "" {
		return form, nil
	}
	expires, ok := parseExpiry(fields.expiresRaw)
	if !ok {
		return sendForm{}, actions.BadRequest(actions.Text(r, "admin.notifications.invalidExpiry", nil))
	}
	form.expiresAt = &expires
	return form, nil
}

func (f sendForm) request(admin *access.Admin) notificationsrpc.SendRequest {
	request := notificationsrpc.SendRequest{
		Scope: f.scope, Title: f.title, Body: f.body, Level: f.level,
		ExpiresAt: f.expiresAt, ActorID: admin.ID, ActorLogin: admin.Login,
	}
	if f.scope == scopeDirect {
		request.TargetUserID, request.TargetUsername = f.targetUserID, f.targetUsername
	}
	return request
}

func recipientLabel(r *web.Request, f sendForm) string {
	if f.scope == scopeBroadcast {
		return actions.Text(r, "admin.notifications.audienceAll", nil)
	}
	return f.target
}

func send(r *web.Request) *web.Response {
	return execute(r, actionSpec[sendForm]{
		name:   "send_notification",
		parse:  parseSend,
		target: func(f sendForm) string { return f.target },
		detail: func(f sendForm) string { return f.title },
		notice: func(r *web.Request, f sendForm) string {
			return actions.Text(r, "admin.notifications.sentToTarget", map[string]string{"target": recipientLabel(r, f)})
		},
		run: func(ctx context.Context, svc *services.Services, admin *access.Admin, f sendForm) error {
			return svc.NotificationSend(ctx, f.request(admin))
		},
	})
}

func parseDeleteID(r *web.Request) (int64, *actions.Refusal) {
	id, err := strconv.ParseInt(importer.TrimJS(forms.Values(r)["id"]), 10, 64)
	if err != nil || id <= 0 {
		return 0, actions.BadRequest("id required")
	}
	return id, nil
}

func remove(r *web.Request) *web.Response {
	return execute(r, actionSpec[int64]{
		name:   "delete_notification",
		parse:  parseDeleteID,
		target: func(id int64) string { return strconv.FormatInt(id, 10) },
		notice: func(r *web.Request, _ int64) string { return actions.Text(r, "admin.notifications.retracted", nil) },
		run: func(ctx context.Context, svc *services.Services, _ *access.Admin, id int64) error {
			return svc.NotificationDelete(ctx, id)
		},
	})
}
