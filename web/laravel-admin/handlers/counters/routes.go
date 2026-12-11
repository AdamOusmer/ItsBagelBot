// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/laravel/kit"
	"ItsBagelBot/web/laravel/platform/forms"
	"ItsBagelBot/web/laravel/platform/rpc"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

const nameMax = 64

var counterDigits = regexp.MustCompile(`^[0-9]{1,19}$`)

type bundle struct {
	Counters []services.BotCounter `json:"counters"`
	Degraded bool                  `json:"degraded"`
}

type operation string

const (
	opCreate operation = "create"
	opSet    operation = "set"
	opDelete operation = "delete"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/counters", showCounters)
	r.Post("/counters", counterAction)
}

func showCounters(r *web.Request) *web.Response {
	return engagement.Page(r, access.CountersManage, func(*access.Admin) *web.Response {
		return inertia.Render("Admin/Counters", inertia.Props{
			"bundle": inertia.Defer(func(ctx context.Context) (bundle, error) {
				counters, err := services.From(ctx).BotCounterList(ctx)
				if err != nil {
					return bundle{Counters: []services.BotCounter{}, Degraded: true}, nil
				}
				return bundle{Counters: counters}, nil
			}),
		})
	})
}

func counterAction(r *web.Request) *web.Response {
	return engagement.Dispatch(r, map[string]engagement.Action{
		string(opCreate): {Key: access.CountersManage, Run: opCreate.handle, Refuse: refuseCounter},
		string(opSet):    {Key: access.CountersManage, Run: opSet.handle, Refuse: refuseCounter},
		string(opDelete): {Key: access.CountersManage, Run: opDelete.handle, Refuse: refuseCounter},
	})
}

func refuseCounter(r *web.Request) *web.Response {
	return forms.Fail(r, http.StatusForbidden, map[string]any{"ok": false, "error": actions.Error(r, "forbidden")})
}

func counterName(raw string) (string, bool) {
	name := kit.UTF16Prefix(strings.ToLower(strings.TrimPrefix(importer.TrimJS(raw), "!")), nameMax)
	return name, name != "" && !strings.Contains(name, ":")
}

func counterValue(raw string) (string, bool) {
	digits := importer.TrimJS(raw)
	if !counterDigits.MatchString(digits) {
		return "", false
	}
	value, err := strconv.ParseInt(digits, 10, 64)
	return strconv.FormatInt(value, 10), err == nil
}

type outcome struct {
	detail  string
	counter *services.BotCounter
}

func (o operation) run(ctx context.Context, form map[string]string) (*outcome, error) {
	name, nameOK := counterName(form["name"])
	if !nameOK {
		return nil, nil
	}
	svc := services.From(ctx)
	switch o {
	case opCreate:
		created, err := svc.BotCounterCreate(ctx, name)
		return &outcome{detail: name, counter: &created}, err
	case opDelete:
		return &outcome{detail: name}, svc.BotCounterDelete(ctx, name)
	}
	value, valueOK := counterValue(form["value"])
	if !valueOK {
		return nil, nil
	}
	return &outcome{detail: name + "=" + value}, svc.BotCounterSet(ctx, services.BotCounterWrite{Name: name, Value: value})
}

func (o operation) record(r *web.Request, admin *access.Admin, detail string, failure error) {
	line := services.AuditLine{Action: "bot_counter_" + string(o), Target: "bot", Detail: detail, OK: failure == nil}
	if failure != nil {
		line.Error = failure.Error()
	}
	actions.Record(r, admin, line)
}

func (o operation) handle(r *web.Request, admin *access.Admin) *web.Response {
	form := forms.Values(r)
	result, err := o.run(r.Context(), form)
	if err != nil {
		o.record(r, admin, form["name"], err)
		return forms.Fail(r, rpc.ClientStatus(err), map[string]any{"ok": false, "error": err.Error()})
	}
	if result == nil {
		return forms.Fail(r, 400, map[string]any{"ok": false, "error": actions.Text(r, "admin.counters.invalid", nil)})
	}
	o.record(r, admin, result.detail, nil)
	data := map[string]any{"ok": true}
	if result.counter != nil {
		data["counter"] = result.counter
	}
	return forms.Ok(r, data)
}
