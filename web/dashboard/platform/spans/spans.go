// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spans

import (
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/platform/session"
)

func Middleware() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		span := trace.SpanFromContext(r.Context())
		route := r.Route().URI
		if route == "" {
			route = "unmatched"
		}
		span.SetName(r.Method + " " + route)
		span.SetAttributes(
			attribute.String("route.id", route),
			attribute.String("http.method", r.Method),
			attribute.Bool("enduser.authenticated", session.Current(r) != nil),
			attribute.Bool("stream", strings.Contains(r.Header.Get("Accept"), "text/event-stream")),
		)
		res := next(r)
		if res.Status >= http.StatusInternalServerError {
			if cause := res.Cause(); cause != nil {
				span.RecordError(cause)
			}
			span.SetStatus(codes.Error, http.StatusText(res.Status))
		}
		return res
	})
}
