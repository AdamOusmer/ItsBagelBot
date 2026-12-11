//go:build !dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"go.laravel.com/web"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/handlers/settings/importflow"
)

func importLegs() importflow.Legs { return importflow.DefaultLegs() }

func sourceConnected(r *web.Request, source importer.Source) bool {
	return source == importer.SourceNightbot && nightbotToken(r) != ""
}

func (c *importCall) credential(source importer.Source, input importer.SourceInput) (string, bool) {
	if source != importer.SourceNightbot {
		return input.Credential, true
	}
	token := nightbotToken(c.r)
	return token, token != ""
}
