// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/tokens"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/app/db/users/repository"
	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/internal/domain/invalidate"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/monitor"
)

type adminRPC struct {
	botUserID        string
	validateBotGrant grantValidator
	repo             *repository.Users
	gate             *adminauth.Client
	invalidations    *bus.Invalidations
	log              *zap.Logger
}

type adminVerb struct {
	name   string
	min    adminauth.Role
	handle func(context.Context, usersrpc.AdminRequest) usersrpc.AdminReply
}

func (a *adminRPC) verbs() []adminVerb {
	const (
		mod   = adminauth.Moderator
		admin = adminauth.Admin
		owner = adminauth.Owner
	)
	return []adminVerb{
		{usersrpc.AdminVerbGet, mod, a.get},
		{usersrpc.AdminVerbList, mod, a.list},
		{usersrpc.AdminVerbStats, mod, a.stats},
		{usersrpc.AdminVerbEnrollment, mod, a.enrollment},
		{usersrpc.AdminVerbOverview, mod, a.overview},
		{usersrpc.AdminVerbTokenStatus, mod, a.tokenStatus},
		{usersrpc.AdminVerbBan, mod, a.ban},
		{usersrpc.AdminVerbUnban, mod, a.unban},
		{usersrpc.AdminVerbSetStatus, admin, a.setStatus},
		{usersrpc.AdminVerbVoiceUsageSet, admin, a.setVoiceUsage},
		{usersrpc.AdminVerbSetActive, admin, a.setActive},
		{usersrpc.AdminVerbSetCreatorCode, admin, a.setCreatorCode},
		{usersrpc.AdminVerbTestSet, admin, a.setTestAccount},
		{usersrpc.AdminVerbAlphaSet, admin, a.setAlpha},
		{usersrpc.AdminVerbReset, admin, a.reset},
		{usersrpc.AdminVerbTokenSet, admin, a.tokenSet},
		{usersrpc.AdminVerbTokenClear, admin, a.tokenClear},
		{usersrpc.AdminVerbDelete, owner, a.delete},
	}
}

func (a *adminRPC) authorize(ctx context.Context, actorID string, min adminauth.Role) domainrpc.Refusal {
	if _, err := a.gate.Authorize(ctx, actorID, min); err != nil {
		return domainrpc.Refused(domainrpc.CodeForbidden, err.Error())
	}
	return domainrpc.Refusal{}
}

func (a *adminRPC) guarded(v adminVerb) func(context.Context, usersrpc.AdminRequest) usersrpc.AdminReply {
	return func(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
		if r := a.authorize(ctx, req.ActorID, v.min); r.Code != domainrpc.CodeOK {
			return adminError(r)
		}
		return v.handle(ctx, req)
	}
}

const adminUserPageSize = repository.AdminUserPageSize

type AdminConfig struct {
	AuthPrefix         string
	BotUserID          string
	Prefix             string
	InternalGetSubject string
}

func SubscribeAdmin(w Wiring, cfg AdminConfig) error {
	logBotIdentity(w.Log, cfg.BotUserID)
	a := &adminRPC{
		botUserID:        cfg.BotUserID,
		validateBotGrant: twitchGrantValidator(monitor.HTTPClient(twitchValidateTimeout), twitchValidateURL),
		repo:             w.Repo,
		gate:             adminauth.New(w.NC, adminauth.Config{AuthPrefix: cfg.AuthPrefix}),
		invalidations:    w.Repo.Invalidations(),
		log:              w.Log,
	}

	table := a.verbs()
	bound := make([]bus.Verb[usersrpc.AdminRequest, usersrpc.AdminReply], 0, len(table)+1)
	for _, v := range table {
		bound = append(bound, bus.At(v.name, a.guarded(v)))
	}
	bound = append(bound, bus.At(usersrpc.AdminVerbBotTokenSet, a.botTokenSet))
	if err := bus.ServeVerbs(w.Within(adminBudget), cfg.Prefix, bound...); err != nil {
		return err
	}

	return bus.Serve(w.Within(adminBudget), cfg.InternalGetSubject, a.getInternal)
}

var storeRules = []domainrpc.Rule{
	domainrpc.Is(repository.ErrUserNotFound, domainrpc.CodeNotFound),
	domainrpc.Is(repository.ErrNoContactEmail, domainrpc.CodeNotFound),
	botGrantManaged,
	entNotFound,
}

func refusal(err error) domainrpc.Refusal { return bus.Classify(err, storeRules...) }

func adminError(r domainrpc.Refusal) usersrpc.AdminReply { return usersrpc.AdminReply{Refusal: r} }

type mutation struct {
	logMsg string
	scope  invalidate.Scope
	write  func(context.Context, uint64) error
	reply  func(context.Context, uint64) usersrpc.AdminReply
	fields []zap.Field
}

func (a *adminRPC) mutate(ctx context.Context, req usersrpc.AdminRequest, m mutation) usersrpc.AdminReply {
	u, err := a.findUser(ctx, req)
	if err != nil {
		return adminError(refusal(err))
	}
	if err := m.write(ctx, u.ID); err != nil {
		return adminError(refusal(err))
	}
	if m.scope != "" {
		a.invalidations.Publish(m.scope, u.ID)
	}
	a.log.Info(m.logMsg, append([]zap.Field{zap.Uint64("user", u.ID)}, m.fields...)...)
	return m.reply(ctx, u.ID)
}

func (a *adminRPC) getByID(ctx context.Context, id uint64) usersrpc.AdminReply {
	return a.get(ctx, idRequest(id))
}

func (a *adminRPC) tokenStatusByID(ctx context.Context, id uint64) usersrpc.AdminReply {
	return a.tokenStatus(ctx, idRequest(id))
}

func idRequest(id uint64) usersrpc.AdminRequest {
	return usersrpc.AdminRequest{UserID: fmt.Sprint(id)}
}

func (a *adminRPC) get(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.getUser(ctx, req, true)
}

func (a *adminRPC) getInternal(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.getUser(ctx, req, false)
}

func (a *adminRPC) getUser(ctx context.Context, req usersrpc.AdminRequest, withVoice bool) usersrpc.AdminReply {
	u, err := a.findUser(ctx, req)
	if err != nil {
		return adminError(refusal(err))
	}
	view := viewOf(u)
	if !withVoice {
		return usersrpc.AdminReply{User: &view}
	}
	allowance, err := a.repo.VoiceAllowance(ctx, u.ID, time.Now())
	if err != nil {
		return adminError(refusal(err))
	}
	view.VoiceAllowance = &allowance
	return usersrpc.AdminReply{User: &view}
}

func adminListLimit(limit int) int {
	if limit <= 0 || limit > 100 {
		return 20
	}
	return limit
}

func adminUserQuery(req usersrpc.AdminRequest) repository.AdminUserQuery {
	return repository.AdminUserQuery{
		Search:   req.Search,
		State:    req.State,
		Order:    req.Order,
		Limit:    adminListLimit(req.Limit),
		OnlyLive: req.OnlyLive,
		LiveIDs:  req.LiveIDs,
	}
}

func (a *adminRPC) list(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	if req.Page > 0 {
		return a.listPage(ctx, req)
	}
	rows, err := a.repo.ListUsers(ctx, adminUserQuery(req))
	if err != nil {
		return adminError(refusal(err))
	}
	return usersrpc.AdminReply{Users: userViewsOf(rows)}
}

func (a *adminRPC) listPage(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	query := adminUserQuery(req)
	total, err := a.repo.CountAdminUsers(ctx, query)
	if err != nil {
		return adminError(refusal(err))
	}
	size := min(query.Limit, adminUserPageSize)
	pages := max(1, (total+size-1)/size)
	page := domainrpc.ClampPage(req.Page, size, adminUserPageSize, pages)
	query.Limit = page.FetchLimit()
	query.Offset = page.Offset()
	rows, err := a.repo.ListUsers(ctx, query)
	if err != nil {
		return adminError(refusal(err))
	}
	rows, hasMore := domainrpc.PageRows(page, rows)
	return usersrpc.AdminReply{
		Users:    userViewsOf(rows),
		Page:     page.Number,
		PageSize: page.Size,
		MaxPages: pages,
		HasMore:  hasMore,
		Total:    total,
	}
}

func (a *adminRPC) overview(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	list := a.list(ctx, req)
	if list.Error != "" {
		return list
	}
	stats := a.stats(ctx, req)
	if stats.Error != "" {
		return stats
	}
	list.Stats = stats.Stats
	return list
}

func (a *adminRPC) stats(ctx context.Context, _ usersrpc.AdminRequest) usersrpc.AdminReply {
	counts, err := a.repo.UserStats(ctx)
	if err != nil {
		return adminError(refusal(err))
	}
	stats := usersrpc.AdminStats{
		TotalUsers:   counts.Total,
		ActiveUsers:  counts.Active,
		PremiumUsers: counts.Paid + counts.Vip,
		VIPUsers:     counts.Vip,
		PaidUsers:    counts.Paid - counts.Granted,
		GrantedUsers: counts.Granted,
		DirectoryCounts: usersrpc.AdminDirectoryCounts{
			Paid:     counts.DirectoryPaid,
			VIP:      counts.DirectoryVIP,
			Free:     counts.DirectoryFree,
			Inactive: counts.DirectoryInactive,
			Banned:   counts.DirectoryBanned,
		},
	}
	return usersrpc.AdminReply{Stats: &stats}
}

const (
	enrollmentDefaultDays = 30
	enrollmentMaxDays     = 90
)

func (a *adminRPC) enrollment(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	days := req.Days
	if days <= 0 {
		days = enrollmentDefaultDays
	}
	series, err := a.repo.EnrollmentSeries(ctx, max(1, min(days, enrollmentMaxDays)))
	if err != nil {
		return adminError(refusal(err))
	}
	stats := a.stats(ctx, req)
	if stats.Error != "" {
		return stats
	}
	view := usersrpc.AdminEnrollmentView{Days: enrollmentDaysOf(series), Stats: *stats.Stats}
	return usersrpc.AdminReply{Enrollment: &view}
}

func enrollmentDaysOf(series []repository.EnrollmentDay) []usersrpc.AdminEnrollmentDay {
	days := make([]usersrpc.AdminEnrollmentDay, 0, len(series))
	for _, d := range series {
		days = append(days, usersrpc.AdminEnrollmentDay{Date: d.Date, Count: d.Count})
	}
	return days
}

func (a *adminRPC) setStatus(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	log := monitor.TxnLogger(ctx, a.log)
	u, err := a.findOrProvision(ctx, req)
	if err != nil {
		return adminError(refusal(err))
	}

	status := user.Status(req.Status)
	if err := user.StatusValidator(status); err != nil {
		return adminError(domainrpc.Refused(domainrpc.CodeInvalid, "status must be free, paid or vip"))
	}
	expiresAt, err := parseExpiresAt(req.ExpiresAt)
	if err != nil {
		return adminError(refusal(err))
	}
	if err := a.repo.SetAdminStatus(ctx, u.ID, status, expiresAt); err != nil {
		return adminError(refusal(err))
	}

	log.Info("admin status change",
		zap.Uint64("user", u.ID), zap.String("status", req.Status))
	return a.get(ctx, idRequest(u.ID))
}

func parseExpiresAt(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, fmt.Errorf("expires_at must be an RFC3339 timestamp")
	}
	return &parsed, nil
}

func (a *adminRPC) findOrProvision(ctx context.Context, req usersrpc.AdminRequest) (*ent.User, error) {
	u, err := a.findUser(ctx, req)
	if errors.Is(err, repository.ErrUserNotFound) && req.UserID != "" {
		return a.provision(ctx, req.UserID)
	}
	return u, err
}

func (a *adminRPC) setActive(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.mutate(ctx, req, mutation{
		logMsg: "admin set active",
		write:  func(ctx context.Context, id uint64) error { return a.repo.SetActiveNow(ctx, id, req.Active) },
		reply:  a.getByID,
		fields: []zap.Field{zap.Bool("active", req.Active)},
	})
}

func (a *adminRPC) setCreatorCode(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	log := monitor.TxnLogger(ctx, a.log)
	u, err := a.findUser(ctx, req)
	if err != nil {
		return adminError(refusal(err))
	}

	if err := a.repo.SetCreatorCode(ctx, u.ID, req.CreatorCode); err != nil {
		return adminError(refusal(err))
	}

	log.Info("admin set creator code", zap.Uint64("user", u.ID), zap.Bool("cleared", req.CreatorCode == ""))
	return a.get(ctx, usersrpc.AdminRequest{UserID: fmt.Sprint(u.ID)})
}

type auditedChange struct {
	logMsg  string
	enabled bool
	write   func(ctx context.Context, userID, actorID uint64) error
}

func (a *adminRPC) audited(ctx context.Context, req usersrpc.AdminRequest, change auditedChange) usersrpc.AdminReply {
	u, err := a.findUser(ctx, req)
	if err != nil {
		return adminError(refusal(err))
	}
	actorID, err := bus.UserID(req.ActorID)
	if err != nil {
		return adminError(refusal(err))
	}
	if err := change.write(ctx, u.ID, actorID); err != nil {
		return adminError(refusal(err))
	}
	monitor.TxnLogger(ctx, a.log).Info(change.logMsg, zap.Uint64("user", u.ID), zap.Bool("enabled", change.enabled))
	return a.get(ctx, idRequest(u.ID))
}

func (a *adminRPC) setTestAccount(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.audited(ctx, req, auditedChange{
		logMsg:  "admin test-account marker change",
		enabled: req.TestAccount,
		write: func(ctx context.Context, userID, actorID uint64) error {
			if err := a.repo.SetTestAccount(ctx, userID, req.TestAccount, actorID); err != nil {
				return err
			}
			a.invalidations.Publish(invalidate.ScopeStatus, userID)
			return nil
		},
	})
}

func (a *adminRPC) setAlpha(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.audited(ctx, req, auditedChange{
		logMsg:  "admin alpha change",
		enabled: req.Alpha,
		write: func(ctx context.Context, userID, actorID uint64) error {
			return a.repo.SetAlpha(ctx, userID, req.Alpha, actorID)
		},
	})
}

func (a *adminRPC) ban(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.mutate(ctx, req, mutation{
		logMsg: "admin ban",
		write:  func(ctx context.Context, id uint64) error { return a.repo.SetBanned(ctx, id, true) },
		reply:  a.getByID,
	})
}

func (a *adminRPC) unban(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.mutate(ctx, req, mutation{
		logMsg: "admin unban",
		write:  func(ctx context.Context, id uint64) error { return a.repo.SetBanned(ctx, id, false) },
		reply:  a.getByID,
	})
}

func (a *adminRPC) reset(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.mutate(ctx, req, mutation{
		logMsg: "admin state reset",
		scope:  invalidate.ScopeStatus,
		write:  func(ctx context.Context, id uint64) error { return a.repo.ResetTokens(ctx, id) },
		reply:  a.getByID,
	})
}

func (a *adminRPC) tokenSet(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.storeToken(ctx, req, repository.TokenWrite{})
}

func (a *adminRPC) storeToken(ctx context.Context, req usersrpc.AdminRequest, write repository.TokenWrite) usersrpc.AdminReply {
	u, err := a.findOrProvision(ctx, req)
	if err != nil {
		return adminError(refusal(err))
	}

	write.UserID, write.Type, write.Platform = u.ID, tokens.TypeUserToken, tokens.PlatformTwitch
	write.AccessToken, write.RefreshToken = []byte(req.AccessToken), []byte(req.RefreshToken)
	if err := a.repo.UpsertToken(ctx, write); err != nil {
		return adminError(refusal(err))
	}

	log := monitor.TxnLogger(ctx, a.log)
	a.invalidations.Publish(invalidate.ScopeStatus, u.ID)
	log.Info("admin token set", zap.Uint64("user", u.ID))
	return a.tokenStatus(ctx, idRequest(u.ID))
}

func (a *adminRPC) tokenStatus(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	u, err := a.findUser(ctx, req)
	if err != nil {
		return adminError(refusal(err))
	}

	present, err := a.repo.HasToken(ctx, u.ID, tokens.TypeUserToken, tokens.PlatformTwitch)
	if err != nil {
		return adminError(refusal(err))
	}

	return usersrpc.AdminReply{Token: &usersrpc.AdminTokenView{Present: present}}
}

func (a *adminRPC) tokenClear(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	return a.mutate(ctx, req, mutation{
		logMsg: "admin token cleared",
		scope:  invalidate.ScopeStatus,
		write: func(ctx context.Context, id uint64) error {
			return a.repo.ClearToken(ctx, id, tokens.TypeUserToken, tokens.PlatformTwitch)
		},
		reply: a.tokenStatusByID,
	})
}

func (a *adminRPC) delete(ctx context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
	u, err := a.findUser(ctx, req)
	if err != nil {
		return adminError(refusal(err))
	}

	if err := a.repo.Delete(ctx, u.ID); err != nil {
		return adminError(refusal(err))
	}

	monitor.TxnLogger(ctx, a.log).Info("admin user delete", zap.Uint64("user", u.ID))
	return usersrpc.AdminReply{}
}

func (a *adminRPC) provision(ctx context.Context, userID string) (*ent.User, error) {
	id, err := bus.UserID(userID)
	if err != nil {
		return nil, err
	}

	email := fmt.Sprintf("%d@unknown.invalid", id)
	if err := a.repo.Register(ctx, repository.Registration{ID: id, Username: fmt.Sprintf("unknown-%d", id), DisplayName: "", Email: email}); err != nil {
		return nil, err
	}

	a.log.Info("admin provisioned user", zap.Uint64("user", id))
	return a.findUser(ctx, usersrpc.AdminRequest{UserID: userID})
}

func (a *adminRPC) findUser(ctx context.Context, req usersrpc.AdminRequest) (*ent.User, error) {
	switch {
	case req.UserID != "":
		uid, err := bus.UserID(req.UserID)
		if err != nil {
			return nil, err
		}
		return a.repo.FindUser(ctx, uid)
	case req.Username != "":
		return a.repo.FindUserByUsername(ctx, req.Username)
	default:
		return nil, fmt.Errorf("user_id or username required")
	}
}

func viewOf(u *ent.User) usersrpc.AdminUserView {
	return usersrpc.AdminUserView{
		Lifecycle:                 u.Lifecycle,
		ID:                        u.ID,
		Username:                  u.Username,
		IsActive:                  u.IsActive,
		Status:                    string(u.Status),
		Banned:                    u.Banned,
		CreatorCode:               u.CreatorCode,
		SubscriptionExpiresAt:     u.SubscriptionExpiresAt,
		SubscriptionSource:        u.SubscriptionSource,
		SubscriptionRef:           u.SubscriptionRef,
		SubscriptionCancelPending: u.SubscriptionCancelPending,
		TestAccount:               u.TestAccount,
		Alpha:                     u.Alpha,
		Onboarded:                 u.Onboarded,
		CreatedAt:                 u.CreatedAt,
		UpdatedAt:                 u.UpdatedAt,
	}
}

func userViewsOf(rows []*ent.User) []usersrpc.AdminUserView {
	views := make([]usersrpc.AdminUserView, 0, len(rows))
	for _, u := range rows {
		views = append(views, viewOf(u))
	}
	return views
}
