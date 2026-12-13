// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"net/http"
	"regexp"

	"go.laravel.com/web"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/rpc"
)

const appSaveFailed = "save_failed"

type credentialIssue struct {
	field, label, key string
}

var invalidKeyChar = regexp.MustCompile(`[^A-Za-z0-9]`)

func credentialError(value string) string {
	switch {
	case value == "":
		return "spotify.app.keyMissing"
	case invalidKeyChar.MatchString(value):
		return "spotify.app.keyCharacters"
	case len(value) < 16 || len(value) > 128:
		return "spotify.app.keyLength"
	}
	return ""
}

func (issue credentialIssue) response(r *web.Request, err error) *web.Response {
	status := http.StatusBadRequest
	if err != nil {
		status = rpc.ClientStatus(err)
	}
	if issue.field == "" {
		return forms.Refusal(r, status, middleware.Translate(r, issue.key))
	}
	label := middleware.Translate(r, issue.label)
	return forms.Fail(r, status, map[string]any{
		"ok": false, "field": issue.field, "error": middleware.Translate(r, issue.key, "field", label),
	})
}

func runSaveApp(ctx context.Context, store Store, form actionForm) (outcome, error) {
	clientID, clientSecret := importer.TrimJS(form.ClientID), importer.TrimJS(form.ClientSecret)
	if key := credentialError(clientID); key != "" {
		return outcome{credentials: &credentialIssue{"client_id", "spotify.app.clientIdLabel", key}}, nil
	}
	if key := credentialError(clientSecret); key != "" {
		return outcome{credentials: &credentialIssue{"client_secret", "spotify.app.clientSecretLabel", key}}, nil
	}
	result, err := store.SaveApp(ctx, clientID, clientSecret)
	switch {
	case result.Code == appSaveFailed:
		return outcome{credentials: &credentialIssue{key: "spotify.app.saveFailed"}}, err
	case err != nil:
		return outcome{credentials: &credentialIssue{key: "spotify.app.unavailable"}}, err
	}
	return settle(result, clientID), nil
}
