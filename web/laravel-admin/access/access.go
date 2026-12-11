// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package access

import (
	"cmp"
	"encoding/json"

	"go.laravel.com/web"

	"ItsBagelBot/internal/adminauth"

	"ItsBagelBot/web/laravel/platform/session"

	"ItsBagelBot/web/laravel-admin/resources"
	"ItsBagelBot/web/laravel-admin/services"
)

type Key string

const (
	UsersRead         Key = "users.read"
	UsersBan          Key = "users.ban"
	UsersGrant        Key = "users.grant"
	UsersTest         Key = "users.test"
	UsersAlpha        Key = "users.alpha"
	UsersToken        Key = "users.token"
	UsersDelete       Key = "users.delete"
	UsersImpersonate  Key = "users.impersonate"
	UsersRestart      Key = "users.restart"
	ShardsScale       Key = "shards.scale"
	TrialsManage      Key = "trials.manage"
	LanesMutate       Key = "lanes.mutate"
	NotificationsSend Key = "notifications.send"
	GiveawaysManage   Key = "giveaways.manage"
	CampaignsManage   Key = "campaigns.manage"
	CampaignsApprove  Key = "campaigns.approve"
	CountersManage    Key = "counters.manage"
	StaffManage       Key = "staff.manage"
	AuditRead         Key = "audit.read"
	AnalyticsRead     Key = "analytics.read"
	SecretsManage     Key = "secrets.manage"
	DeploysManage     Key = "deploys.manage"
	BotToken          Key = "bot.token"
)

type Admin struct {
	ID, Login, DisplayName string
	Role                   adminauth.Role
}

func (a *Admin) Identity() services.Identity {
	return services.Identity{UserID: a.ID, Login: a.Login, DisplayName: a.DisplayName}
}

var roleFor = loadRoles(resources.AccessRoles)

func loadRoles(raw []byte) map[Key]adminauth.Role {
	table := map[Key]adminauth.Role{}
	if err := json.Unmarshal(raw, &table); err != nil {
		panic(err)
	}
	return table
}

func Allows(role adminauth.Role, key Key) bool {
	minimum, known := roleFor[key]
	return known && adminauth.Rank(role) >= adminauth.Rank(minimum)
}

func isManager(role adminauth.Role) bool {
	return role == adminauth.Admin || role == adminauth.Owner
}

func CanManage(actor, target adminauth.Role) bool {
	if !isManager(actor) {
		return false
	}
	if target == adminauth.Owner {
		return actor == adminauth.Owner
	}
	return adminauth.Rank(actor) >= adminauth.Rank(target)
}

func RequireAdmin(r *web.Request) *Admin {
	admin, err := Lookup(r)
	if err != nil {
		return nil
	}
	return admin
}

func Lookup(r *web.Request) (*Admin, error) {
	current := session.Current(r)
	if current == nil {
		return nil, nil
	}
	who := services.Identity{UserID: current.UserID, Login: current.Login, DisplayName: current.DisplayName}
	reply, err := services.From(r.Context()).AdminCheck(r.Context(), who)
	if err != nil || !reply.Admin {
		return nil, err
	}
	return &Admin{
		ID:          current.UserID,
		Login:       cmp.Or(reply.Login, current.Login),
		DisplayName: cmp.Or(reply.DisplayName, current.DisplayName),
		Role:        cmp.Or(adminauth.Role(reply.Role), adminauth.Admin),
	}, nil
}

func RequireRole(r *web.Request, key Key) *Admin {
	admin := RequireAdmin(r)
	if admin == nil || !Allows(admin.Role, key) {
		return nil
	}
	return admin
}
