// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package routes

import (
	"net/url"

	"go.laravel.com/config"
	lmiddleware "go.laravel.com/middleware"

	"ItsBagelBot/web/dashboard/kit"
)

func TrustHosts(cfg *config.Config) lmiddleware.TrustHosts {
	hosts := []string{}
	for _, origin := range kit.SeoOrigin {
		if parsed, err := url.Parse(origin); err == nil {
			hosts = append(hosts, parsed.Hostname())
		}
	}
	if app, err := url.Parse(cfg.App.URL); err == nil && app.Hostname() != "" {
		hosts = append(hosts, app.Hostname(), "*."+app.Hostname())
	}
	return lmiddleware.TrustHosts{Hosts: hosts}
}
