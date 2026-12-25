// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package actions

import (
	"context"
	"maps"
	"net/http"

	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/middleware"
	"ItsBagelBot/web/admin/services"
)

var fixedActionKeys = map[string]string{
	"forbidden":                 "admin.action.forbidden",
	"numeric user id required":  "admin.action.numericUserIdRequired",
	"login required":            "admin.action.loginRequired",
	"invalid role":              "admin.action.invalidRole",
	"cannot remove this member": "admin.action.cannotRemoveMember",
	"user_id required":          "admin.action.userIdRequired",
	"choose reset or a whole usage percentage from 0 to 100": "admin.users.voice.invalidChange",
	"user has no Premium voice allowance":                    "admin.users.voice.noAllowance",
	"query required":                                         "admin.action.queryRequired",
	"query too long":                                         "admin.action.queryTooLong",
	"id required":                                            "admin.action.idRequired",
	"title required":                                         "admin.giveaway.titleRequired",
	"internal reason required":                               "admin.giveaway.reasonRequired",
	"winner count must be a positive whole number":           "admin.giveaway.winnerCountPositive",
	"prize duration must be a whole number from 1 to 12":     "admin.giveaway.prizeMonthsRange",
	"campaign name required":                                 "admin.campaigns.nameRequired",
	"campaign content invalid":                               "admin.campaigns.contentInvalid",
	"campaign id required":                                   "admin.campaigns.idRequired",
	"giveaway id required":                                   "admin.giveaway.idRequired",
	"snapshot version and operation key required":            "admin.giveaway.operationRequired",
	"pool digest required":                                   "admin.giveaway.poolDigestRequired",
	"award id required":                                      "admin.giveaway.awardIdRequired",
	"invalid scope":                                          "admin.notifications.invalidScope",
	"target user id or username required":                    "admin.notifications.targetRequired",
	"title and body are required":                            "admin.notifications.titleBodyRequired",
	"invalid level":                                          "admin.notifications.invalidLevel",
	"paid grant needs an end date":                           "admin.action.paidGrantNeedsEnd",
	"end date must be in the future":                         "admin.action.endDateNotFuture",
	"end date is too far out (max 5 years)":                  "admin.action.endDateTooFar",
	"invalid status":                                         "admin.action.invalidStatus",
	"campaign revision required":                             "admin.action.campaignRevisionRequired",
	"invalid kind":                                           "admin.action.invalidKind",
	"invalid pr number":                                      "admin.action.invalidPrNumber",
	"invalid changelog":                                      "admin.action.invalidChangelog",
	"run_id required":                                        "admin.action.runIdRequired",
	"invalid stage":                                          "admin.action.invalidStage",
	"the owner has not accepted the terms yet":               "admin.action.termsNotAccepted",
}

func Text(r *web.Request, key string, params map[string]string) string {
	return services.From(r.Context()).Catalog.Translate(middleware.RequestLocale(r), key, params)
}

func Error(r *web.Request, message string) string {
	if key, known := fixedActionKeys[message]; known {
		return Text(r, key, nil)
	}
	return message
}

func IsForbidden(err error) bool {
	return rpc.CodeOf(err) == rpc.CodeForbidden
}

func Ok(r *web.Request, notice string, extra map[string]any) *web.Response {
	data := map[string]any{"action": map[string]any{"ok": true, "notice": notice}}
	maps.Copy(data, extra)
	return forms.Ok(r, data)
}

func Notice(r *web.Request, notice string) *web.Response {
	return forms.Ok(r, map[string]any{"action": map[string]any{"ok": false, "notice": notice}})
}

func Fail(r *web.Request, status int, message string) *web.Response {
	return forms.Fail(r, status, map[string]any{"error": message})
}

func Forbidden(r *web.Request) *web.Response {
	return Fail(r, http.StatusForbidden, Error(r, "forbidden"))
}

type Refusal struct {
	Message string
	Soft    bool
}

func BadRequest(message string) *Refusal { return &Refusal{Message: message} }

func SoftNotice(message string) *Refusal { return &Refusal{Message: message, Soft: true} }

func Refuse(r *web.Request, refusal *Refusal) *web.Response {
	message := Error(r, refusal.Message)
	if refusal.Soft {
		return Notice(r, message)
	}
	return Fail(r, http.StatusBadRequest, message)
}

func Record(r *web.Request, admin *access.Admin, line services.AuditLine) {
	ctx := context.WithoutCancel(r.Context())
	svc := services.From(ctx)
	go func() { _ = svc.AuditAppend(ctx, admin.Identity(), line) }()
}

type Entry struct {
	Admin                  *access.Admin
	Action, Target, Detail string
}

func Audited[T any](r *web.Request, entry Entry, run func(context.Context) (T, error), shape func(T) *web.Response) *web.Response {
	line := services.AuditLine{Action: entry.Action, Target: entry.Target, Detail: entry.Detail}
	result, err := run(context.WithoutCancel(r.Context()))
	if err != nil {
		line.Error = err.Error()
		Record(r, entry.Admin, line)
		if IsForbidden(err) {
			return Fail(r, http.StatusForbidden, err.Error())
		}
		return Notice(r, Error(r, err.Error()))
	}
	line.OK = true
	Record(r, entry.Admin, line)
	return shape(result)
}
