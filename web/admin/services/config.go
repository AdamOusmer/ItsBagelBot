// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"strings"

	"go.laravel.com/config"

	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/pkg/env/conf"
)

const defaultL1CacheCapacity = 250

type Subjects struct {
	Shards, Scale, Autoscale, Trials, Status, User, Auth, Audit, Analytics   string
	Outgress, OutgressRPC, Notifications, Loyalty, Modules, Health, LiveList string
}

func pick(env *config.Env, name, fallback string) string {
	if value := strings.TrimSpace(env.String(name, "")); value != "" {
		return value
	}
	return fallback
}

func loadSubjects(env *config.Env) Subjects {
	return Subjects{
		Shards:        pick(env, "NATS_ADMIN_SUBJECT", "twitch.ingress.admin.shards.get"),
		Scale:         pick(env, "NATS_SHARD_SCALE_SUBJECT", "twitch.ingress.admin.shards.scale"),
		Autoscale:     pick(env, "NATS_SHARD_AUTOSCALE_SUBJECT", "twitch.ingress.admin.shards.autoscale"),
		Trials:        pick(env, "NATS_TRIAL_SUBJECT_PREFIX", "twitch.ingress.admin.trials"),
		Status:        pick(env, "NATS_STATUS_SUBJECT_PREFIX", "twitch.ingress.status"),
		User:          pick(env, "NATS_ADMIN_USER_SUBJECT_PREFIX", "rpc.admin.user"),
		Auth:          pick(env, "NATS_ADMIN_AUTH_SUBJECT_PREFIX", adminauth.DefaultAuthPrefix),
		Audit:         pick(env, "NATS_ADMIN_AUDIT_SUBJECT_PREFIX", adminauth.DefaultAuditPrefix),
		Analytics:     pick(env, "NATS_ADMIN_ANALYTICS_SUBJECT", "rpc.admin.analytics"),
		Outgress:      pick(env, "NATS_OUTGRESS_SYSTEM_SUBJECT", "twitch.outgress.system"),
		OutgressRPC:   pick(env, "NATS_OUTGRESS_RPC_PREFIX", "rpc.outgress"),
		Notifications: pick(env, "NATS_ADMIN_NOTIFICATIONS_SUBJECT_PREFIX", "rpc.admin.notifications"),
		Loyalty:       pick(env, "NATS_LOYALTY_SUBJECT_PREFIX", "rpc.loyalty"),
		Modules:       pick(env, "NATS_MODULES_SUBJECT_PREFIX", "rpc.modules"),
		Health:        pick(env, "NATS_RPC_HEALTH_PREFIX", "rpc.health"),
		LiveList:      pick(env, "NATS_BROADCASTER_LIVE_LIST_SUBJECT", "rpc.broadcaster.live.list"),
	}
}

type TwitchApp struct {
	ClientID, ClientSecret, RedirectURI string
}

type BotApp struct {
	UserID, ClientID, ClientSecret, RedirectURI string
}

type ReleaseApp struct {
	AppID, InstallationID, PrivateKey, Owner, Repo, WorkflowRepo string
}

type DBAdmin struct {
	Host, Port, User, Password, CACert, ClientCert, ClientKey string
}

func firstOf(env *config.Env, names ...string) string {
	for _, name := range names {
		if value := env.String(name, ""); value != "" {
			return value
		}
	}
	return ""
}

func loadDBAdmin(env *config.Env) DBAdmin {
	addrHost, addrPort, _ := strings.Cut(firstOf(env, "DB_ADMIN_ADDR", "DB_ADDR"), ":")
	return DBAdmin{
		Host:       cmp.Or(firstOf(env, "DB_ADMIN_HOST"), addrHost),
		Port:       cmp.Or(firstOf(env, "DB_ADMIN_PORT"), addrPort, "3306"),
		User:       firstOf(env, "DB_ADMIN_USER"),
		Password:   firstOf(env, "DB_ADMIN_PASS", "DB_ADMIN_PASSWORD"),
		CACert:     firstOf(env, "DB_ADMIN_CA_CERT", "DB_CA_CERT"),
		ClientCert: firstOf(env, "DB_ADMIN_CLIENT_CERT"),
		ClientKey:  firstOf(env, "DB_ADMIN_CLIENT_KEY"),
	}
}

func dopplerTokens(env *config.Env) func(service string) string {
	return func(service string) string {
		name := "DOPPLER_TOKEN_" + strings.ToUpper(strings.ReplaceAll(service, "-", "_"))
		return strings.TrimSpace(env.String(name, ""))
	}
}

type Config struct {
	AppEnv                  string
	Origin                  string
	DashboardPublicOrigin   string
	Twitch                  TwitchApp
	Bot                     BotApp
	Release                 ReleaseApp
	DBAdmin                 DBAdmin
	DopplerToken            func(service string) string
	ImpersonationPrivateKey string
	InvalidationPrefix      string
	L1CacheCapacity         int
	LocalesDir              string
	NATSURL                 string
	NATSHubURL              string
	SessionKey              string
	ValkeyAddr              string
	ValkeyPassword          string
	Subjects                Subjects
}

func LoadConfig(env *config.Env) Config {
	natsURL := env.String("NATS_URL", "nats://127.0.0.1:4222")
	return Config{
		AppEnv:                env.String("APP_ENV", "production"),
		Origin:                strings.TrimRight(env.String("ORIGIN", ""), "/"),
		DashboardPublicOrigin: strings.TrimRight(strings.TrimSpace(env.String("DASHBOARD_PUBLIC_ORIGIN", "")), "/"),
		Twitch: TwitchApp{
			ClientID:     env.String("TWITCH_CLIENT_ID", ""),
			ClientSecret: env.String("TWITCH_CLIENT_SECRET", ""),
			RedirectURI:  env.String("TWITCH_REDIRECT_URI", ""),
		},
		Bot: BotApp{
			UserID:       strings.TrimSpace(env.String("TWITCH_BOT_USER_ID", "")),
			ClientID:     env.String("DASHBOARD_TWITCH_CLIENT_ID", ""),
			ClientSecret: env.String("DASHBOARD_TWITCH_CLIENT_SECRET", ""),
			RedirectURI:  env.String("BOT_REDIRECT_URI", ""),
		},
		Release: ReleaseApp{
			AppID:          env.String("RELEASE_GITHUB_APP_ID", ""),
			InstallationID: env.String("RELEASE_GITHUB_APP_INSTALLATION_ID", ""),
			PrivateKey:     strings.ReplaceAll(env.String("RELEASE_GITHUB_APP_PRIVATE_KEY", ""), `\n`, "\n"),
			Owner:          pick(env, "RELEASE_GITHUB_OWNER", "AdamOusmer"),
			Repo:           pick(env, "RELEASE_GITHUB_REPO", "ItsBagelBot"),
			WorkflowRepo:   pick(env, "RELEASE_WORKFLOW_REPO", ""),
		},
		DBAdmin:                 loadDBAdmin(env),
		DopplerToken:            dopplerTokens(env),
		ImpersonationPrivateKey: env.String("IMPERSONATION_PRIVATE_KEY", ""),
		InvalidationPrefix:      env.String(conf.CacheInvalidationPrefix.Key(), conf.CacheInvalidationPrefix.Default()),
		L1CacheCapacity:         env.Int("ADMIN_L1_CACHE_CAPACITY", defaultL1CacheCapacity),
		LocalesDir:              env.String("LOCALES_DIR", "../../locales"),
		NATSURL:                 natsURL,
		NATSHubURL:              pick(env, "NATS_HUB_URL", natsURL),
		SessionKey:              strings.TrimSpace(env.String("SESSION_KEY", "")),
		ValkeyAddr:              env.String("VALKEY_ADDR", "127.0.0.1:6379"),
		ValkeyPassword:          env.String("VALKEY_PASSWORD", ""),
		Subjects:                loadSubjects(env),
	}
}
