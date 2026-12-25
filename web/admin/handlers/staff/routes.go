// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package staff

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/internal/adminauth"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/actions"
	"ItsBagelBot/web/admin/services"
)

const historyUnavailable = "staff_history_unavailable"

var (
	numericID  = regexp.MustCompile(`^[0-9]+$`)
	staffRoles = []adminauth.Role{adminauth.Moderator, adminauth.Admin, adminauth.Owner}
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/staff", show)
	r.Post("/staff", act)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/staff/history", history)
}

func show(r *web.Request) *web.Response {
	admin := access.RequireAdmin(r)
	if admin == nil || !access.Allows(admin.Role, access.StaffManage) {
		return web.Redirect("/").WithStatus(http.StatusFound)
	}
	svc := services.From(r.Context())
	return inertia.Render("Admin/Staff", inertia.Props{
		"roster": inertia.Defer(func(ctx context.Context) (services.Roster, error) {
			return svc.LoadRoster(ctx), nil
		}, "roster"),
		"me": map[string]any{"id": admin.ID, "role": admin.Role},
	})
}

func act(r *web.Request) *web.Response {
	switch name := forms.ActionName(r); name {
	case "upsert":
		return upsert(r)
	case "remove":
		return remove(r)
	default:
		return forms.UnknownAction(name)
	}
}

func upsert(r *web.Request) *web.Response {
	admin := access.RequireRole(r, access.StaffManage)
	if admin == nil {
		return actions.Forbidden(r)
	}
	form := forms.Values(r)
	target := services.StaffTarget{
		UserID:      strings.TrimSpace(form["user_id"]),
		Login:       strings.TrimSpace(form["login"]),
		DisplayName: strings.TrimSpace(form["display_name"]),
		Role:        adminauth.Role(strings.TrimSpace(form["role"])),
		Restore:     form["restore"] == "true",
	}
	if target.DisplayName == "" {
		target.DisplayName = target.Login
	}
	if refusal := upsertRefusal(r, admin, target); refusal != nil {
		return refusal
	}
	entry := actions.Entry{Admin: admin, Action: "staff_upsert", Target: target.UserID, Detail: target.Login + ":" + string(target.Role)}
	run := func(ctx context.Context) ([]usersrpc.AdminAcctView, error) {
		svc := services.From(ctx)
		before := svc.LoadRoster(ctx)
		staff, err := svc.StaffUpsert(ctx, admin.ID, target)
		if err == nil && losesViewAs(before, target) {
			svc.Revocations.RevokeAll(ctx, target.UserID, session.TTL)
		}
		return staff, err
	}
	return actions.Audited(r, entry, run, func(staff []usersrpc.AdminAcctView) *web.Response {
		notice := actions.Text(r, "admin.staff.granted", map[string]string{"login": target.Login, "role": string(target.Role)})
		return actions.Ok(r, notice, map[string]any{"staff": staff})
	})
}

func losesViewAs(before services.Roster, target services.StaffTarget) bool {
	return !access.Allows(target.Role, access.UsersImpersonate) && couldViewAs(before, target.UserID)
}

func couldViewAs(before services.Roster, userID string) bool {
	return before.Degraded || slices.ContainsFunc(before.Staff, func(member usersrpc.AdminAcctView) bool {
		return strconv.FormatUint(member.ID, 10) == userID && canViewAs(member)
	})
}

func canViewAs(member usersrpc.AdminAcctView) bool {
	return member.Active && access.Allows(adminauth.Role(member.Role), access.UsersImpersonate)
}

func upsertRefusal(r *web.Request, admin *access.Admin, target services.StaffTarget) *web.Response {
	switch {
	case !numericID.MatchString(target.UserID):
		return actions.Fail(r, http.StatusBadRequest, actions.Error(r, "numeric user id required"))
	case target.Login == "":
		return actions.Fail(r, http.StatusBadRequest, actions.Error(r, "login required"))
	case !slices.Contains(staffRoles, target.Role):
		return actions.Fail(r, http.StatusBadRequest, actions.Error(r, "invalid role"))
	case !access.CanManage(admin.Role, target.Role):
		return actions.Fail(r, http.StatusForbidden, actions.Text(r, "admin.action.cannotGrantRole", map[string]string{"role": string(target.Role)}))
	}
	return nil
}

func removeRefusal(r *web.Request, admin *access.Admin, userID string, targetRole adminauth.Role) *web.Response {
	switch {
	case !numericID.MatchString(userID):
		return actions.Fail(r, http.StatusBadRequest, actions.Error(r, "numeric user id required"))
	case targetRole != "" && !access.CanManage(admin.Role, targetRole):
		return actions.Fail(r, http.StatusForbidden, actions.Error(r, "cannot remove this member"))
	}
	return nil
}

func remove(r *web.Request) *web.Response {
	admin := access.RequireRole(r, access.StaffManage)
	if admin == nil {
		return actions.Forbidden(r)
	}
	form := forms.Values(r)
	userID := strings.TrimSpace(form["user_id"])
	targetRole := adminauth.Role(strings.TrimSpace(form["target_role"]))
	if refusal := removeRefusal(r, admin, userID, targetRole); refusal != nil {
		return refusal
	}
	entry := actions.Entry{Admin: admin, Action: "staff_remove", Target: userID, Detail: string(targetRole)}
	run := func(ctx context.Context) ([]usersrpc.AdminAcctView, error) {
		svc := services.From(ctx)
		before := svc.LoadRoster(ctx)
		staff, err := svc.StaffRemove(ctx, services.UserRef{ActorID: admin.ID, UserID: userID})
		if err == nil && couldViewAs(before, userID) {
			svc.Revocations.RevokeAll(ctx, userID, session.TTL)
		}
		return staff, err
	}
	return actions.Audited(r, entry, run, func(staff []usersrpc.AdminAcctView) *web.Response {
		return actions.Ok(r, actions.Text(r, "admin.staff.removed", nil), map[string]any{"staff": staff})
	})
}

func history(r *web.Request) *web.Response {
	if access.RequireRole(r, access.StaffManage) == nil {
		return web.Abort(http.StatusForbidden)
	}
	query := r.URL.Query()
	actor := strings.TrimSpace(query.Get("actor_id"))
	if !numericID.MatchString(actor) {
		return web.Abort(http.StatusBadRequest)
	}
	page := services.ParsePage(query.Get("page"), services.AuditMaxPages)
	audit, err := services.From(r.Context()).AuditPage(r.Context(), services.AuditQuery{Page: page, Actor: actor})
	if err != nil {
		audit = services.AuditPage{
			Entries: []usersrpc.AuditView{}, Page: page, PageSize: services.AuditPageSize,
			MaxPages: services.AuditMaxPages, Error: historyUnavailable,
		}
	}
	return web.JSON(withoutCredentialErrors(audit))
}

func withoutCredentialErrors(page services.AuditPage) services.AuditPage {
	entries := slices.Clone(page.Entries)
	for i := range entries {
		if strings.HasPrefix(entries[i].Action, "db_credential_") {
			entries[i].Err = ""
		}
	}
	page.Entries = entries
	return page
}
