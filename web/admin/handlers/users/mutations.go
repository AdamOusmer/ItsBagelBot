// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package users

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/account"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/platform/session"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/actions"
	"ItsBagelBot/web/admin/services"
)

const (
	creatorCodeMaxLength = 64
	maxGrantSpan         = 5 * 365 * 24 * time.Hour
	isoMillis            = "2006-01-02T15:04:05.000Z"
	resultKey            = "admin.users.actionResults."
)

var (
	datePattern  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	usagePattern = regexp.MustCompile(`^(?:[0-9]{1,2}|100)$`)

	grantEmailNotice = map[services.GrantEmailOutcome]string{
		"sent":     "admin.users.grantEmail.sent",
		"no_email": "admin.users.grantEmail.noAddress",
		"failed":   "admin.users.grantEmail.failed",
	}
)

type runner func(context.Context, *services.Services, services.UserRef) (*user, error)

type syncMode int

const (
	unenrollFirst syncMode = iota
	enrollAfter
)

var errTermsPending = errors.New("the owner has not accepted the terms yet")

func requireOnboarded(ctx context.Context, svc *services.Services, ref services.UserRef) error {
	subject, err := svc.UserLookup(ctx, ref.ActorID, ref.UserID, true)
	if err != nil {
		return err
	}
	if !subject.Onboarded {
		return errTermsPending
	}
	return nil
}

func needsEnrollment(subject *user) bool {
	if subject == nil || !subject.Onboarded {
		return false
	}
	return subject.IsActive && !subject.Banned
}

func withEnrollment(mode syncMode, run runner) runner {
	return func(ctx context.Context, svc *services.Services, ref services.UserRef) (*user, error) {
		if mode == unenrollFirst {
			if err := svc.PublishUserEventSub(ctx, ref.UserID, false); err != nil {
				return nil, err
			}
			return run(ctx, svc, ref)
		}
		subject, err := run(ctx, svc, ref)
		if err != nil || !needsEnrollment(subject) {
			return subject, err
		}
		return subject, svc.PublishUserEventSub(ctx, ref.UserID, true)
	}
}

func parseNone(map[string]string) (struct{}, *actions.Refusal) { return struct{}{}, nil }

type fixedSpec struct {
	audit  string
	notice string
	run    runner
}

func fixed(spec fixedSpec) mutation[struct{}] {
	return mutation[struct{}]{
		audit: spec.audit,
		parse: parseNone,
		run: func(ctx context.Context, svc *services.Services, ref services.UserRef, _ struct{}) (*user, error) {
			return spec.run(ctx, svc, ref)
		},
		notice: func(r *web.Request, _ *user, _ struct{}) string { return actions.Text(r, spec.notice, nil) },
	}
}

func parseActive(form map[string]string) (bool, *actions.Refusal) {
	return strings.TrimSpace(form["active"]) == "true", nil
}

type flagSpec struct {
	audit  string
	notice string
	run    func(context.Context, *services.Services, services.UserRef, bool) (*user, error)
	on     func(*user) bool
}

func flag(spec flagSpec) mutation[bool] {
	return mutation[bool]{
		audit: spec.audit,
		parse: parseActive,
		run:   spec.run,
		notice: func(r *web.Request, subject *user, _ bool) string {
			state := "off"
			if subject != nil && spec.on(subject) {
				state = "on"
			}
			return actions.Text(r, spec.notice, map[string]string{"active": state})
		},
	}
}

func activate(ctx context.Context, svc *services.Services, ref services.UserRef) (*user, error) {
	if err := requireOnboarded(ctx, svc, ref); err != nil {
		return nil, err
	}
	return svc.UserSetActive(ctx, ref, true)
}

func deactivate(ctx context.Context, svc *services.Services, ref services.UserRef) (*user, error) {
	return svc.UserSetActive(ctx, ref, false)
}

var activeMutation = mutation[bool]{
	audit:  "set_active",
	parse:  parseActive,
	detail: strconv.FormatBool,
	run: func(ctx context.Context, svc *services.Services, ref services.UserRef, active bool) (*user, error) {
		if active {
			return withEnrollment(enrollAfter, activate)(ctx, svc, ref)
		}
		return withEnrollment(unenrollFirst, deactivate)(ctx, svc, ref)
	},
	notice: func(r *web.Request, subject *user, _ bool) string {
		state := "false"
		if subject != nil && subject.IsActive {
			state = "true"
		}
		return actions.Text(r, resultKey+"active", map[string]string{"active": state})
	},
}

type statusGrant struct {
	status    string
	expiresAt string
	detail    string
	notify    bool
	email     services.GrantEmailOutcome
}

func paidGrantEnd(raw string, now time.Time) (time.Time, *actions.Refusal) {
	if !datePattern.MatchString(raw) {
		return time.Time{}, actions.SoftNotice("paid grant needs an end date")
	}
	day, err := time.Parse(time.DateOnly, raw)
	end := day.Add(24*time.Hour - time.Millisecond)
	if err != nil || !end.After(now) {
		return time.Time{}, actions.SoftNotice("end date must be in the future")
	}
	if end.After(now.Add(maxGrantSpan)) {
		return time.Time{}, actions.SoftNotice("end date is too far out (max 5 years)")
	}
	return end, nil
}

func parsePaidGrant(form map[string]string, now time.Time) (*statusGrant, *actions.Refusal) {
	raw := strings.TrimSpace(form["expires_at"])
	end, refusal := paidGrantEnd(raw, now)
	if refusal != nil {
		return nil, refusal
	}
	detail := "status=paid start=" + now.UTC().Format(time.DateOnly) + " end=" + raw
	notify := form["notify_email"] == "on"
	if notify {
		detail += " email=requested"
	}
	return &statusGrant{status: string(account.Paid), expiresAt: end.Format(isoMillis), detail: detail, notify: notify}, nil
}

func parseStatus(form map[string]string) (*statusGrant, *actions.Refusal) {
	status := strings.TrimSpace(form["status"])
	if _, known := account.ParseStatus(status); !known {
		return nil, actions.BadRequest("invalid status")
	}
	if status != string(account.Paid) {
		return &statusGrant{status: status, detail: "status=" + status}, nil
	}
	return parsePaidGrant(form, time.Now().UTC())
}

func grantEmail(ctx context.Context, svc *services.Services, ref services.UserRef, subject *user) services.GrantEmailOutcome {
	if subject == nil || subject.SubscriptionExpiresAt == nil {
		return ""
	}
	outcome, err := svc.PremiumGrantEmail(ctx, ref, *subject.SubscriptionExpiresAt)
	if err != nil {
		return "failed"
	}
	return outcome
}

func applyStatus(ctx context.Context, svc *services.Services, ref services.UserRef, grant *statusGrant) (*user, error) {
	subject, err := svc.UserSetStatus(ctx, ref, grant.status, grant.expiresAt)
	if err == nil && grant.notify {
		grant.email = grantEmail(ctx, svc, ref, subject)
	}
	return subject, err
}

func statusNotice(r *web.Request, subject *user, grant *statusGrant) string {
	if subject == nil {
		return actions.Text(r, resultKey+"statusSet", map[string]string{"status": grant.status})
	}
	until := ""
	if subject.SubscriptionExpiresAt != nil {
		until = " until " + subject.SubscriptionExpiresAt.Format(time.DateOnly)
	}
	notice := actions.Text(r, resultKey+"statusSetUntil", map[string]string{"status": subject.Status, "until": until})
	key, known := grantEmailNotice[grant.email]
	if !known {
		return notice
	}
	return notice + " · " + actions.Text(r, key, nil)
}

var statusMutation = mutation[*statusGrant]{
	audit:  "set_status",
	parse:  parseStatus,
	detail: func(grant *statusGrant) string { return grant.detail },
	run:    applyStatus,
	notice: statusNotice,
}

type creatorCode struct{ code, detail string }

func parseCreatorCode(form map[string]string) (creatorCode, *actions.Refusal) {
	code := strings.TrimSpace(form["creator_code"])
	if importer.UTF16Len(code) > creatorCodeMaxLength {
		return creatorCode{}, actions.SoftNotice(fmt.Sprintf("creator code must be %d characters or fewer", creatorCodeMaxLength))
	}
	detail := "creator_code=cleared"
	if code != "" {
		detail = "creator_code=" + code
	}
	return creatorCode{code: code, detail: detail}, nil
}

func hasCreatorCode(subject *user) bool {
	if subject == nil || subject.CreatorCode == nil {
		return false
	}
	return *subject.CreatorCode != ""
}

var creatorMutation = mutation[creatorCode]{
	audit:  "set_creator_code",
	parse:  parseCreatorCode,
	detail: func(input creatorCode) string { return input.detail },
	run: func(ctx context.Context, svc *services.Services, ref services.UserRef, input creatorCode) (*user, error) {
		return svc.UserSetCreatorCode(ctx, ref, input.code)
	},
	notice: func(r *web.Request, subject *user, _ creatorCode) string {
		if hasCreatorCode(subject) {
			return actions.Text(r, resultKey+"creatorCodeSet", map[string]string{"code": *subject.CreatorCode})
		}
		return actions.Text(r, resultKey+"creatorCodeCleared", nil)
	},
}

func parseVoiceUsage(form map[string]string) (services.VoiceUsageChange, *actions.Refusal) {
	reset, hasReset := form["reset"]
	_, hasUsed := form["used_percent"]
	percent := strings.TrimSpace(form["used_percent"])
	if reset == "true" && !hasUsed {
		return services.VoiceUsageChange{Reset: true}, nil
	}
	if !hasReset && usagePattern.MatchString(percent) {
		value, _ := strconv.Atoi(percent)
		return services.VoiceUsageChange{UsedPercent: value}, nil
	}
	return services.VoiceUsageChange{}, actions.BadRequest("choose reset or a whole usage percentage from 0 to 100")
}

var actionTable = map[string]handler{
	"lookup":        lookup,
	"setVoiceUsage": withTarget(access.UsersGrant, setVoiceUsage),
	"setStatus":     userAction(access.UsersGrant, statusMutation),
	"reset": userAction(access.UsersGrant, fixed(fixedSpec{
		audit: "reset", notice: resultKey + "userReset",
		run: func(ctx context.Context, svc *services.Services, ref services.UserRef) (*user, error) {
			return svc.UserReset(ctx, ref)
		},
	})),
	"clearToken": userAction(access.UsersToken, fixed(fixedSpec{
		audit: "clear_token", notice: resultKey + "tokenCleared",
		run: func(ctx context.Context, svc *services.Services, ref services.UserRef) (*user, error) {
			return nil, svc.TokenClear(ctx, ref)
		},
	})),
	"setActive": userAction(access.UsersGrant, activeMutation),
	"setTestAccount": userAction(access.UsersTest, flag(flagSpec{
		audit: "set_test_account", notice: resultKey + "testAccount",
		run: func(ctx context.Context, svc *services.Services, ref services.UserRef, on bool) (*user, error) {
			return svc.UserSetTestAccount(ctx, ref, on)
		},
		on: func(subject *user) bool { return subject.TestAccount },
	})),
	"setAlpha": userAction(access.UsersAlpha, flag(flagSpec{
		audit: "set_alpha", notice: resultKey + "alpha",
		run: func(ctx context.Context, svc *services.Services, ref services.UserRef, on bool) (*user, error) {
			return svc.UserSetAlpha(ctx, ref, on)
		},
		on: func(subject *user) bool { return subject.Alpha },
	})),
	"setCreatorCode": userAction(access.UsersGrant, creatorMutation),
	"ban": userAction(access.UsersBan, fixed(fixedSpec{
		audit: "ban", notice: resultKey + "userBanned",
		run: withEnrollment(unenrollFirst, func(ctx context.Context, svc *services.Services, ref services.UserRef) (*user, error) {
			return svc.UserBan(ctx, ref)
		}),
	})),
	"unban": userAction(access.UsersBan, fixed(fixedSpec{
		audit: "unban", notice: resultKey + "userUnbanned",
		run: withEnrollment(enrollAfter, func(ctx context.Context, svc *services.Services, ref services.UserRef) (*user, error) {
			return svc.UserUnban(ctx, ref)
		}),
	})),
	"restart":     withTarget(access.UsersRestart, restart),
	"impersonate": withTarget(access.UsersImpersonate, impersonate),
	"delete": userAction(access.UsersDelete, fixed(fixedSpec{
		audit: "delete", notice: resultKey + "userDeleted",
		run: func(ctx context.Context, svc *services.Services, ref services.UserRef) (*user, error) {
			if err := svc.UserDelete(ctx, ref); err != nil {
				return nil, err
			}
			svc.Revocations.RevokeAll(ctx, ref.UserID, session.TTL)
			return nil, nil
		},
	})),
}
