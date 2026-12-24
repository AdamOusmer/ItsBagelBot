// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package viewers

import (
	"context"
	"net/http"
	"strings"
	"unicode"

	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/moderation"

	"ItsBagelBot/web/dashboard/platform/loginresolver"
	"ItsBagelBot/web/dashboard/services"
)

const nameRunes = 64

type Viewer struct {
	ID    string
	Login string
	Name  string
}

func Find(ctx context.Context, svc *services.Services, typed string) (Viewer, int) {
	login := validate.NormalizeLogin(typed)
	if !validate.LoginPattern.MatchString(login) {
		return Viewer{}, http.StatusNotFound
	}
	found := svc.Identity().LookupTwitchUser(ctx, login)
	switch found.Kind {
	case loginresolver.Found:
		return Viewer{ID: found.Value.ID, Login: login, Name: found.Value.DisplayName}, http.StatusOK
	case loginresolver.Missing:
		return Viewer{}, http.StatusNotFound
	}
	return Viewer{}, http.StatusBadGateway
}

// The modules service refuses a whole config holding a floor term, so an offensive name keeps its id and loses its text.
func StoredName(name string) string {
	clean := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, name))
	if _, hit := moderation.CheckFloor(clean); hit {
		return ""
	}
	if runes := []rune(clean); len(runes) > nameRunes {
		return string(runes[:nameRunes])
	}
	return clean
}
