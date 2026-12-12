// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gate

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/web"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	notAllowed  = "Not allowed."
	PremiumOnly = "Premium only while in beta."
)

func delegating(s *session.Session) bool {
	return s != nil && s.DelegateOf != ""
}

func DelegateCanOpen(def catalog.ModuleDef, s *session.Session) bool {
	if !delegating(s) || def.Href == "" {
		return true
	}
	return kit.DelegatesTo(def, s.Sections)
}

func GateSection(s *session.Session, section string) *web.Response {
	if delegating(s) && !slices.Contains(s.Sections, section) {
		return web.Redirect("/")
	}
	return nil
}

func GateModulePage(s *session.Session, moduleID string) *web.Response {
	def, ok := catalog.Module(moduleID)
	if !ok || !DelegateCanOpen(def, s) {
		return web.Redirect("/")
	}
	return nil
}

func IsPremium(state services.AccountState) bool {
	return state.Status == "vip" || state.Status == "paid"
}

func AccountPremium(ctx context.Context, svc *services.Services, userID string) bool {
	state, err := svc.AccountState(ctx, userID)
	return err == nil && IsPremium(state)
}

func AccountAlpha(ctx context.Context, svc *services.Services, userID string) bool {
	state, err := svc.AccountState(ctx, userID)
	return err == nil && state.Alpha
}

func BroadcasterPremium(ctx context.Context, svc *services.Services, s *session.Session) bool {
	return s != nil && AccountPremium(ctx, svc, s.EffectiveID())
}

func BoardPremium(ctx context.Context, svc *services.Services, s *session.Session, own services.AccountState) bool {
	if s != nil && s.EffectiveID() == s.UserID {
		return IsPremium(own)
	}
	return BroadcasterPremium(ctx, svc, s)
}

func BroadcasterAlpha(ctx context.Context, svc *services.Services, s *session.Session) bool {
	return s != nil && AccountAlpha(ctx, svc, s.EffectiveID())
}

func ModuleLocked(ctx context.Context, svc *services.Services, s *session.Session, def catalog.ModuleDef) bool {
	return def.BetaLocked(BroadcasterPremium(ctx, svc, s))
}

func ModuleWriteDenial(ctx context.Context, svc *services.Services, s *session.Session, def catalog.ModuleDef) (status int, message string) {
	if def.Hidden || !DelegateCanOpen(def, s) {
		return http.StatusForbidden, notAllowed
	}
	if ModuleLocked(ctx, svc, s, def) {
		return http.StatusForbidden, PremiumOnly
	}
	return 0, ""
}

func ModuleFlags(ctx context.Context, svc *services.Services, userID string) (map[string]bool, error) {
	rows, err := svc.ListModules(ctx, userID)
	features := make([]catalog.FeatureRow, len(rows))
	for i, row := range rows {
		features[i] = catalog.FeatureRow{Name: row.Name, Enabled: row.IsEnabled}
	}
	return catalog.ModuleFlags(features), err
}
