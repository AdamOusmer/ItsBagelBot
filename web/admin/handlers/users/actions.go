// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package users

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/impersonation"
	"ItsBagelBot/web/console/platform/rpc"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/actions"
	"ItsBagelBot/web/admin/services"
)

const lookupMaxLength = 128

type handler func(*web.Request) *web.Response

type target struct {
	r     *web.Request
	admin *access.Admin
	ref   services.UserRef
	form  map[string]string
}

func (t target) svc() *services.Services { return services.From(t.r.Context()) }

type user = usersrpc.AdminUserView

type mutation[P any] struct {
	audit  string
	parse  func(map[string]string) (P, *actions.Refusal)
	detail func(P) string
	run    func(context.Context, *services.Services, services.UserRef, P) (*user, error)
	notice func(*web.Request, *user, P) string
}

func (m mutation[P]) detailOf(input P) string {
	if m.detail == nil {
		return ""
	}
	return m.detail(input)
}

func withTarget(key access.Key, run func(target) *web.Response) handler {
	return func(r *web.Request) *web.Response {
		admin := access.RequireRole(r, key)
		if admin == nil {
			return actions.Forbidden(r)
		}
		form := forms.Values(r)
		userID := strings.TrimSpace(form["user_id"])
		if userID == "" {
			return actions.Fail(r, http.StatusBadRequest, actions.Error(r, "user_id required"))
		}
		return run(target{r: r, admin: admin, ref: services.UserRef{ActorID: admin.ID, UserID: userID}, form: form})
	}
}

func userReply(r *web.Request, notice string, subject *user) *web.Response {
	if subject == nil {
		return actions.Ok(r, notice, nil)
	}
	return actions.Ok(r, notice, map[string]any{"lookup": map[string]any{"user": subject}})
}

func userAction[P any](key access.Key, m mutation[P]) handler {
	return withTarget(key, func(t target) *web.Response {
		input, refusal := m.parse(t.form)
		if refusal != nil {
			return actions.Refuse(t.r, refusal)
		}
		entry := actions.Entry{Admin: t.admin, Action: m.audit, Target: t.ref.UserID, Detail: m.detailOf(input)}
		run := func(ctx context.Context) (*user, error) { return m.run(ctx, t.svc(), t.ref, input) }
		return actions.Audited(t.r, entry, run, func(subject *user) *web.Response {
			return userReply(t.r, m.notice(t.r, subject, input), subject)
		})
	})
}

func act(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	run, known := actionTable[name]
	if !known {
		return forms.UnknownAction(name)
	}
	return run(r)
}

func lookupRefusal(query string) *actions.Refusal {
	switch {
	case query == "":
		return actions.BadRequest("query required")
	case importer.UTF16Len(query) > lookupMaxLength:
		return actions.BadRequest("query too long")
	}
	return nil
}

func lookup(r *web.Request) *web.Response {
	admin := access.RequireRole(r, access.UsersRead)
	if admin == nil {
		return actions.Forbidden(r)
	}
	query := strings.TrimSpace(forms.Values(r)["q"])
	if refusal := lookupRefusal(query); refusal != nil {
		return actions.Refuse(r, refusal)
	}
	probe, err := services.From(r.Context()).ProbeUser(r.Context(), admin.ID, query)
	if err == nil {
		return forms.Ok(r, map[string]any{"lookup": probe})
	}
	if actions.IsForbidden(err) {
		return actions.Fail(r, http.StatusForbidden, err.Error())
	}
	return forms.Ok(r, map[string]any{"lookup": map[string]any{"error": err.Error(), "q": query}})
}

func restart(t target) *web.Response {
	svc := t.svc()
	entry := actions.Entry{Admin: t.admin, Action: "restart", Target: t.ref.UserID}
	run := func(ctx context.Context) (struct{}, error) {
		if err := requireOnboarded(ctx, svc, t.ref); err != nil {
			return struct{}{}, err
		}
		return struct{}{}, svc.RestartUserEventSub(ctx, t.ref.UserID)
	}
	return actions.Audited(t.r, entry, run, func(struct{}) *web.Response {
		extra := map[string]any{"subState": svc.ChannelSubState(t.r.Context(), t.ref.UserID, false)}
		return actions.Ok(t.r, actions.Text(t.r, "admin.users.actionResults.restartQueued", nil), extra)
	})
}

func viewAsURL(t target, origin string, subject user) (string, error) {
	svc := t.svc()
	token, err := impersonation.Sign(impersonation.Claims{
		Sub: strconv.FormatUint(subject.ID, 10), Login: subject.Username, DisplayName: subject.Username,
		ByID: t.admin.ID, ByLogin: t.admin.Login,
	}, svc.Config.ImpersonationPrivateKey, time.Now())
	if err != nil {
		return "", err
	}
	return origin + "/auth/impersonate?t=" + token, nil
}

func mayViewAs(t target, subject user) bool {
	return strconv.FormatUint(subject.ID, 10) != t.svc().Config.Bot.UserID || access.Allows(t.admin.Role, access.BotToken)
}

func impersonate(t target) *web.Response {
	svc := t.svc()
	origin := svc.Config.DashboardPublicOrigin
	entry := actions.Entry{Admin: t.admin, Action: "impersonate", Target: t.ref.UserID}
	run := func(ctx context.Context) (string, error) {
		subject, err := svc.UserLookup(ctx, t.admin.ID, t.ref.UserID, false)
		if err != nil {
			return "", err
		}
		if !mayViewAs(t, subject) {
			return "", &rpc.Error{Code: rpc.CodeForbidden, Message: "forbidden: owner role or higher required"}
		}
		return viewAsURL(t, origin, subject)
	}
	return actions.Audited(t.r, entry, run, func(url string) *web.Response {
		return actions.Ok(t.r, actions.Text(t.r, "admin.users.actionResults.viewAs", nil), map[string]any{"viewAsUrl": url})
	})
}

func setVoiceUsage(t target) *web.Response {
	change, refusal := parseVoiceUsage(t.form)
	if refusal != nil {
		return actions.Refuse(t.r, refusal)
	}
	subject, err := t.svc().UserSetVoiceUsage(t.r.Context(), t.ref, change)
	if err == nil {
		key := "admin.users.voice.setDone"
		if change.Reset {
			key = "admin.users.voice.resetDone"
		}
		return userReply(t.r, actions.Text(t.r, key, nil), subject)
	}
	if actions.IsForbidden(err) {
		return actions.Fail(t.r, http.StatusForbidden, err.Error())
	}
	return actions.Notice(t.r, actions.Error(t.r, err.Error()))
}
