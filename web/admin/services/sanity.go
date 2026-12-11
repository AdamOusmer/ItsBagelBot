// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"go.laravel.com/config"

	"ItsBagelBot/web/dashboard/platform/configcheck"
)

const (
	originKey          configcheck.Key = "ORIGIN"
	twitchRedirectKey  configcheck.Key = "TWITCH_REDIRECT_URI"
	dashboardOriginKey configcheck.Key = "DASHBOARD_PUBLIC_ORIGIN"
	botRedirectKey     configcheck.Key = "BOT_REDIRECT_URI"
	l1CapacityKey      configcheck.Key = "ADMIN_L1_CACHE_CAPACITY"

	twitchCallbackPath = "/auth/callback"
	botCallbackPath    = "/auth/bot/callback"
)

func envOf(env *config.Env, key configcheck.Key) string {
	return env.String(string(key), "")
}

func assertCallback(env *config.Env, key configcheck.Key, rule configcheck.CallbackRule) error {
	value := envOf(env, key)
	if value == "" && key == botRedirectKey {
		return nil
	}
	return configcheck.Callback(value, rule)
}

func assertConfigSane(env *config.Env) error {
	origin, err := configcheck.Origin(originKey, envOf(env, originKey))
	if err != nil {
		return err
	}
	steps := []func() error{
		func() error {
			return assertCallback(env, twitchRedirectKey, configcheck.CallbackRule{Name: twitchRedirectKey, Origin: origin, Path: twitchCallbackPath})
		},
		func() error {
			_, err := configcheck.Origin(dashboardOriginKey, envOf(env, dashboardOriginKey))
			return err
		},
		func() error {
			return assertCallback(env, botRedirectKey, configcheck.CallbackRule{Name: botRedirectKey, Origin: origin, Path: botCallbackPath})
		},
		func() error { return configcheck.PositiveInt(l1CapacityKey, envOf(env, l1CapacityKey)) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}
