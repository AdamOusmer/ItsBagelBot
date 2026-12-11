// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package secrets

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

const credentialSequenceTimeout = time.Minute

type secretForm struct {
	Service string `json:"service"`
	Confirm string `json:"confirm"`
	DBUser  string `json:"db_user"`
	DBPass  string `json:"db_pass"`
}

func (f secretForm) user() string { return importer.TrimJS(f.DBUser) }

type verb struct {
	audit  string
	phrase func(service services.SecretService, form secretForm) string
	run    func(ctx context.Context, svc *services.Services, service services.SecretService, form secretForm) (string, error)
}

type attempt struct {
	audit   string
	service string
}

var rotateVerb = verb{
	audit:  "db_credential_rotate",
	phrase: func(service services.SecretService, _ secretForm) string { return "rotate " + string(service) },
	run: func(ctx context.Context, svc *services.Services, service services.SecretService, _ secretForm) (string, error) {
		return svc.RotateCredential(ctx, service)
	},
}

var setVerb = verb{
	audit:  "db_credential_set",
	phrase: func(service services.SecretService, _ secretForm) string { return "set " + string(service) },
	run: func(ctx context.Context, svc *services.Services, service services.SecretService, form secretForm) (string, error) {
		return svc.SetCredential(ctx, service, services.DBCredential{User: form.user(), Pass: form.DBPass})
	},
}

var revokeVerb = verb{
	audit:  "db_credential_revoke",
	phrase: func(_ services.SecretService, form secretForm) string { return "revoke " + form.user() },
	run: func(ctx context.Context, svc *services.Services, service services.SecretService, form secretForm) (string, error) {
		return svc.RevokeCredential(ctx, service, form.user())
	},
}

var table = map[string]engagement.Action{
	"rotate": perform(rotateVerb),
	"set":    perform(setVerb),
	"revoke": perform(revokeVerb),
}

func action(r *web.Request) *web.Response { return engagement.Dispatch(r, table) }

func perform(v verb) engagement.Action {
	return engagement.Action{Key: access.SecretsManage, Run: func(r *web.Request, admin *access.Admin) *web.Response {
		form, err := r.Bind[secretForm]()
		if err != nil {
			return web.Fail(err)
		}
		return execute(r, admin, v, form)
	}}
}

func execute(r *web.Request, admin *access.Admin, v verb, form secretForm) *web.Response {
	service, known := services.ParseSecretService(form.Service)
	if !known {
		return failed(r, admin, attempt{audit: v.audit}, nil)
	}
	phrase := v.phrase(service, form)
	if importer.TrimJS(form.Confirm) != phrase {
		return actions.Fail(r, http.StatusBadRequest, actions.Text(r, "admin.secrets.typeToConfirm", map[string]string{"phrase": phrase}))
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), credentialSequenceTimeout)
	defer cancel()
	user, err := v.run(ctx, services.From(r.Context()), service, form)
	if err != nil {
		return failed(r, admin, attempt{audit: v.audit, service: string(service)}, err)
	}
	actions.Record(r, admin, services.AuditLine{Action: v.audit, Target: string(service) + ":" + user, OK: true})
	notice := actions.Text(r, "admin.secrets."+v.audit, map[string]string{"service": string(service), "dbUser": user})
	return actions.Ok(r, notice, nil)
}

func failed(r *web.Request, admin *access.Admin, tried attempt, cause error) *web.Response {
	if cause != nil {
		services.From(r.Context()).Log.Warn("secrets action failed", zap.String("action", tried.audit), zap.Error(cause))
	}
	message := actions.Text(r, "admin.secrets.actionFailed", nil)
	actions.Record(r, admin, services.AuditLine{Action: tried.audit, Target: tried.service, Error: message})
	return actions.Fail(r, http.StatusBadRequest, message)
}
