// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"net/url"
	"strings"
	"testing"

	"ItsBagelBot/web/laravel-admin/services"
)

func TestParseDirectoryQuery(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  services.DirectoryQuery
	}{
		{"defaults", "", services.DirectoryQuery{Page: 1, Order: services.OrderNewest}},
		{"all fields", "page=3&q=%20bagel%20&state=vip&order=oldest&live=1",
			services.DirectoryQuery{Page: 3, Search: "bagel", State: "vip", Order: services.OrderOldest, Live: true}},
		{"unknown state and order", "state=gold&order=sideways&live=yes", services.DirectoryQuery{Page: 1, Order: services.OrderNewest}},
		{"bad pages clamp to one", "page=-4", services.DirectoryQuery{Page: 1, Order: services.OrderNewest}},
		{"fractional page truncates", "page=2.9", services.DirectoryQuery{Page: 2, Order: services.OrderNewest}},
	}
	for _, c := range cases {
		values, _ := url.ParseQuery(c.query)
		if got := services.ParseDirectoryQuery(values); got != c.want {
			t.Errorf("%s: got %+v want %+v", c.name, got, c.want)
		}
	}
}

func TestParseDirectoryQueryCapsSearch(t *testing.T) {
	values := url.Values{"q": {strings.Repeat("a", 300)}}
	if got := len(services.ParseDirectoryQuery(values).Search); got != 200 {
		t.Fatalf("search length %d", got)
	}
}

func TestParsePage(t *testing.T) {
	cases := []struct {
		raw  string
		max  int
		want int
	}{
		{"", 25, 1}, {"abc", 25, 1}, {"0", 25, 1}, {"7", 25, 7}, {"99", 25, 25}, {"Infinity", 25, 1}, {"NaN", 25, 1},
	}
	for _, c := range cases {
		if got := services.ParsePage(c.raw, c.max); got != c.want {
			t.Errorf("ParsePage(%q, %d) = %d, want %d", c.raw, c.max, got, c.want)
		}
	}
}
