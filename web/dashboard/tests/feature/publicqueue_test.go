// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestQueueBoardCanonicalRedirectKeepsTheRequestedPath(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	cases := []struct{ url, location string }{
		{"https://queue.itsbagelbot.com/@SomeChannel", "/somechannel"},
		{"https://queue.itsbagelbot.com/SomeChannel", "/somechannel"},
		{"https://queue.itsbagelbot.com/queue/SomeChannel?lang=fr", "/queue/somechannel?lang=fr"},
		{"https://queue.itsbagelbot.com/sr/SomeChannel", "/sr/somechannel"},
	}
	for _, c := range cases {
		client.Get(c.url).AssertStatus(http.StatusPermanentRedirect).AssertRedirect(c.location)
	}
}

func TestBoardDataRefusalsCarryNoEdgePolicy(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	cases := []struct{ name, url string }{
		{"queue data off the queue host", "https://dashboard.itsbagelbot.com/queue/somechannel/data"},
		{"sr data off the queue host", "https://dashboard.itsbagelbot.com/sr/somechannel/data"},
		{"queue data malformed login", "https://queue.itsbagelbot.com/queue/not-a-login/data"},
		{"sr data malformed login", "https://queue.itsbagelbot.com/sr/not-a-login/data"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := client.Get(c.url).AssertStatus(http.StatusNotFound)
			if got := res.Header.Get("CDN-Cache-Control"); got != "" {
				t.Fatalf("CDN-Cache-Control = %q, want none", got)
			}
		})
	}
}
