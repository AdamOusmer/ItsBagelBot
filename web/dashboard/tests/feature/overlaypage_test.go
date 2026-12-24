// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestOverlayPreviewIsServedFramableFromTheDashboard(t *testing.T) {
	cases := []struct {
		path, contentType, frameOptions string
		status                          int
	}{
		{"/o?preview=songqueue", "text/html; charset=utf-8", "", http.StatusOK},
		{"/powered?preview=1", "text/html; charset=utf-8", "", http.StatusOK},
		{"/powered/base/page.js", "text/javascript; charset=utf-8", "DENY", http.StatusOK},
		{"/powered/kinds/songs/styles/halo.css", "text/css; charset=utf-8", "DENY", http.StatusOK},
		{"/powered/assets/bastion-bridge.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/bastion-bridge-still.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/bastion-treasure.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/bastion-treasure-still.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/bastion-housing.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/bastion-housing-still.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/bastion-stables.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/bastion-stables-still.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/pets/corgi-own.webp", "image/webp", "DENY", http.StatusOK},
		{"/powered/assets/pets/corgi.pet", "application/octet-stream", "DENY", http.StatusOK},
		{"/powered/assets/pets/show.min.js", "text/javascript; charset=utf-8", "DENY", http.StatusOK},
		{"/powered/assets/standard.svg", "image/svg+xml", "DENY", http.StatusOK},
		{"/powered/assets/premium-256.gif", "image/gif", "DENY", http.StatusOK},
		{"/powered/shell.html", "", "", http.StatusNotFound},
	}
	client := tests.New(t).WithoutRedirects()
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			res := client.Get(tc.path).AssertStatus(tc.status)
			if tc.status != http.StatusOK {
				return
			}
			got := [2]string{res.Header.Get("Content-Type"), res.Header.Get("X-Frame-Options")}
			if want := [2]string{tc.contentType, tc.frameOptions}; got != want {
				t.Fatalf("content type and frame options = %q, want %q", got, want)
			}
		})
	}
}

func TestOverlayPreviewPageRunsOnlyItsOwnFiles(t *testing.T) {
	got := tests.New(t).Get("/powered?preview=1").AssertOK().Header.Get("Content-Security-Policy")
	want := "default-src 'none'; script-src 'self'; style-src 'self'; " +
		"img-src 'self' https://cdn.itsbagelbot.com https://i.scdn.co; font-src 'self'; " +
		"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"
	if got != want {
		t.Fatalf("Content-Security-Policy = %q, want %q", got, want)
	}
}
