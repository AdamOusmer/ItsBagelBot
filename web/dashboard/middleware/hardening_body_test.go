// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/tests"
)

func TestHardenAnnotatesEveryScriptTagOfHTMLPages(t *testing.T) {
	client := tests.New(t)
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "/billing", nil)).WithContext(client.Context())
	const body = "<script></script><script src=x></script><script\nasync></script><scripture>"
	const attr = ` data-cfasync="false"`
	want := "<script" + attr + "></script><script" + attr + " src=x></script><script" + attr + "\nasync></script><scripture>"
	res := middleware.Harden().Handle(request, func(*web.Request) *web.Response {
		return web.HTML(body)
	})
	if string(res.Body) != want {
		t.Fatalf("annotated HTML = %q, want %q", res.Body, want)
	}
	if res.Header.Get("Content-Security-Policy") == "" {
		t.Fatal("expected a Content-Security-Policy header on the HTML page")
	}
}
