// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"context"
	"errors"

	"ItsBagelBot/pkg/importer"
)

func Parse(ctx context.Context, data []byte) (importer.ParseResult, error) {
	if !hasSQLiteMagic(data) {
		return importer.ParseResult{}, errors.New(`streamlabsdesktop: not a SQLite 3 database (missing "SQLite format 3" header)`)
	}
	db, err := openDatabase(ctx, data)
	if err != nil {
		return importer.ParseResult{}, err
	}
	defer db.close()
	result, err := parseDatabase(ctx, db)
	if err != nil {
		return importer.ParseResult{}, err
	}
	if ctx.Err() != nil {
		return importer.ParseResult{}, errors.New("streamlabsdesktop: reading database: " + jsError(ctx.Err()))
	}
	return result, nil
}

func parseDatabase(request context.Context, db *database) (importer.ParseResult, error) {
	tables, err := db.readSchema(request)
	if err != nil {
		return importer.ParseResult{}, err
	}
	ctx := &sectionContext{request: request, db: db, tables: tables, diags: []importer.Diagnostic{}, fetchDefs: importer.NewFetchDefs()}

	var manifest importer.Manifest
	manifest.Commands = extractCommands(ctx)
	manifest.Timers = extractTimers(ctx)
	manifest.Quotes = extractQuotes(ctx)
	if ctx.fetchDefs.Len() > 0 {
		manifest.Fetches = ctx.fetchDefs.List()
	}

	diags := append(ctx.diags, missingTableNotes(ctx.tables)...)
	if importer.IsEmptyStats(importer.StatsOf(&manifest)) {
		diags = append(diags, manifestWarn("Chatbot.db contained no importable commands, timers or quotes"))
	}
	return importer.ParseResult{Manifest: manifest, Diagnostics: diags}, nil
}
