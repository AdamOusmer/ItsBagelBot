// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package forms

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const (
	FlashKey     = "form"
	ResultHeader = "X-Action-Result"
)

type Result struct {
	Action string         `json:"action"`
	Status int            `json:"status"`
	Data   map[string]any `json:"data"`
}

type Actions map[string]web.Handler

func (actions Actions) Handle(r *web.Request) *web.Response {
	name := ActionName(r)
	if run, ok := actions[name]; ok {
		return run(r)
	}
	return UnknownAction(name)
}

func ActionName(r *web.Request) string {
	for key := range r.URL.Query() {
		if name, ok := strings.CutPrefix(key, "/"); ok && name != "" {
			return name
		}
	}
	return "default"
}

func Ok(r *web.Request, data map[string]any) *web.Response {
	return answer(r, http.StatusOK, data)
}

func Fail(r *web.Request, status int, data map[string]any) *web.Response {
	return answer(r, status, data)
}

func UnknownAction(name string) *web.Response {
	return web.Text("No action with name '" + name + "' found").WithStatus(http.StatusNotFound)
}

func answer(r *web.Request, status int, data map[string]any) *web.Response {
	if data == nil {
		data = map[string]any{}
	}
	if r.ExpectsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(data).WithStatus(status).WithHeader(ResultHeader, resultType(status))
	}
	inertia.Flash(r, FlashKey, Result{Action: ActionName(r), Status: status, Data: data})
	return web.Back()
}

func resultType(status int) string {
	if status >= http.StatusBadRequest {
		return "failure"
	}
	return "success"
}

func Refusal(r *web.Request, status int, message string) *web.Response {
	return Fail(r, status, map[string]any{"ok": false, "error": message})
}
