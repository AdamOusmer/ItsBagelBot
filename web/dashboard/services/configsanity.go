// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/config"

	"ItsBagelBot/web/dashboard/platform/configcheck"
)

var webhookSecret = regexp.MustCompile(`^whsec_[A-Za-z0-9+/]+={0,2}$`)

func checkOptionalHTTPS(name, value string) error {
	if value == "" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || !parsed.IsAbs() {
		return fmt.Errorf("%s must be an absolute URL", name)
	}
	if parsed.Scheme != "https" {
		return fmt.Errorf("%s must use https", name)
	}
	return nil
}

func assertConfigSane(env *config.Env) error {
	var origin string
	if raw := env.String("ORIGIN", ""); raw != "" {
		checked, err := configcheck.Origin("ORIGIN", raw)
		if err != nil {
			return err
		}
		origin = checked
	}
	return errors.Join(
		configcheck.Callback(env.String("TWITCH_REDIRECT_URI", ""), configcheck.CallbackRule{Name: "TWITCH_REDIRECT_URI", Origin: origin, Path: "/auth/callback"}),
		checkOptionalHTTPS("TEBEX_PREMIUM_CHECKOUT_URL", env.String("TEBEX_PREMIUM_CHECKOUT_URL", "")),
		checkOptionalHTTPS("TEBEX_CANCEL_URL", env.String("TEBEX_CANCEL_URL", "")),
		configcheck.PositiveInt("DASHBOARD_L1_CACHE_CAPACITY", env.String("DASHBOARD_L1_CACHE_CAPACITY", "")),
	)
}

func marketingWarnings(env *config.Env) []string {
	var warnings []string
	if strings.TrimSpace(env.String("BUSINESS_MAILING_ADDRESS", "")) == "" {
		warnings = append(warnings, "BUSINESS_MAILING_ADDRESS is empty. Marketing opt-in is disabled.")
	}
	if secret := strings.TrimSpace(env.String("RESEND_WEBHOOK_SECRET", "")); secret != "" && !webhookSecret.MatchString(secret) {
		warnings = append(warnings, "RESEND_WEBHOOK_SECRET is not a whsec_ base64 secret. Resend webhooks will be rejected.")
	}
	return warnings
}
