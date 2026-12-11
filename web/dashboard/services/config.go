// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"slices"
	"strings"

	"go.laravel.com/config"

	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/pkg/env/conf"
)

type Subjects struct {
	Broadcaster, Dashboard, Commands, Modules, Automations, Projector string
	Outgress, OutgressRPC, Gossip, Loyalty, Overlays                  string
	GoveeKey, SpotifyKey, Audit, Delegation, Notifications            string
	Transactions, UsersMarketing, DashboardDevice, StreamInfo         string
}

func loadSubjects(env *config.Env) Subjects {
	pick := func(name, fallback string) string {
		if value := strings.TrimSpace(env.String(name, "")); value != "" {
			return value
		}
		return fallback
	}
	shared := func(subject conf.Subject) string { return pick(subject.Key(), subject.Default()) }
	dashboard := pick("NATS_DASHBOARD_SUBJECT_PREFIX", "rpc.dashboard")
	return Subjects{
		Broadcaster:     pick("NATS_BROADCASTER_STATUS_SUBJECT", "rpc.broadcaster.status.get"),
		StreamInfo:      pick("NATS_BROADCASTER_STREAM_INFO_SUBJECT", "rpc.broadcaster.stream_info.get"),
		DashboardDevice: pick("NATS_DASHBOARD_DEVICE_SUBJECT_PREFIX", dashboard+".device"),
		Dashboard:       dashboard,
		Commands:        shared(conf.CommandsPrefix),
		Modules:         shared(conf.ModulesPrefix),
		Automations:     pick("NATS_AUTOMATIONS_SUBJECT_PREFIX", "rpc.automations"),
		Projector:       shared(conf.ProjectorDashboardPrefix),
		Outgress:        shared(conf.OutgressSystemSubject),
		OutgressRPC:     shared(conf.OutgressRPCPrefix),
		Gossip:          shared(conf.GossipPrefix),
		Loyalty:         shared(conf.LoyaltyPrefix),
		Overlays:        pick("NATS_OVERLAYS_SUBJECT_PREFIX", "rpc.overlays"),
		GoveeKey:        pick("NATS_MODULES_GOVEE_SUBJECT_PREFIX", "rpc.modules.govee"),
		SpotifyKey:      pick("NATS_MODULES_SPOTIFY_SUBJECT_PREFIX", "rpc.modules.spotify"),
		Audit:           pick("NATS_ADMIN_AUDIT_SUBJECT_PREFIX", adminauth.DefaultAuditPrefix),
		Delegation:      pick("NATS_DELEGATION_SUBJECT_PREFIX", "rpc.delegation"),
		Notifications:   pick("NATS_NOTIFICATIONS_SUBJECT_PREFIX", "rpc.notifications"),
		Transactions:    pick("NATS_TRANSACTIONS_SUBJECT_PREFIX", "rpc.transactions"),
		UsersMarketing:  pick("NATS_USERS_MARKETING_SUBJECT_PREFIX", "rpc.internal.users.marketing"),
	}
}

var defaultSpotifyScopes = []string{"user-read-currently-playing", "user-read-playback-state", "user-modify-playback-state"}

type NightbotApp struct {
	ClientID, ClientSecret, RedirectURI string
}

func (a NightbotApp) Configured() bool {
	return !slices.Contains([]string{a.ClientID, a.ClientSecret, a.RedirectURI}, "")
}

type EdgeCredentials struct {
	ZoneID, Token string
}

func (e EdgeCredentials) Configured() bool { return e.ZoneID != "" && e.Token != "" }

type ReplayApp struct {
	AccountID     string `json:"accountID"`
	ApplicationID string `json:"applicationID"`
	LicenseKey    string `json:"licenseKey"`
}

func (a ReplayApp) Configured() bool {
	return a.AccountID != "" && a.ApplicationID != "" && a.LicenseKey != ""
}

type OverlaysInternal struct {
	URL, CAPEM string
}

type Config struct {
	AppEnv                 string
	MailingAddress         string
	ResendWebhookSecret    string
	Nightbot               NightbotApp
	EdgePurge              EdgeCredentials
	OverlaysInternal       OverlaysInternal
	OverlayOrigin          string
	Replay                 ReplayApp
	SpotifyRedirectURI     string
	SpotifyScopes          []string
	Origin                 string
	TwitchClientID         string
	TwitchClientSecret     string
	TwitchRedirectURI      string
	TwitchBotUserID        string
	LoginScopes            []string
	SessionKey             string
	ImpersonationPublicKey string
	TebexCancelURL         string
	InvalidationPrefix     string
	L1CacheCapacity        int
	LocalesDir             string
	NATSURL                string
	ValkeyAddr             string
	ValkeyPassword         string
	Subjects               Subjects
}

func LoadConfig(env *config.Env) Config {
	return Config{
		AppEnv:              env.String("APP_ENV", "production"),
		MailingAddress:      strings.TrimSpace(env.String("BUSINESS_MAILING_ADDRESS", "")),
		ResendWebhookSecret: strings.TrimSpace(env.String("RESEND_WEBHOOK_SECRET", "")),
		Nightbot: NightbotApp{
			ClientID:     env.String("NIGHTBOT_CLIENT_ID", ""),
			ClientSecret: env.String("NIGHTBOT_CLIENT_SECRET", ""),
			RedirectURI:  env.String("NIGHTBOT_REDIRECT_URI", ""),
		},
		EdgePurge:        EdgeCredentials{ZoneID: env.String("CF_ZONE_ID", ""), Token: env.String("CF_CACHE_PURGE_TOKEN", "")},
		OverlaysInternal: OverlaysInternal{URL: env.String("OVERLAYS_INTERNAL_URL", ""), CAPEM: env.String("OVERLAYS_INTERNAL_CA_PEM", "")},
		OverlayOrigin:    env.String("OVERLAY_ORIGIN", ""),
		Replay: ReplayApp{
			AccountID:     env.String("NR_ACCOUNT_ID", ""),
			ApplicationID: env.String("NR_BROWSER_APPLICATION_ID", ""),
			LicenseKey:    env.String("NR_BROWSER_LICENSE_KEY", ""),
		},
		SpotifyRedirectURI:     env.String("SPOTIFY_REDIRECT_URI", ""),
		SpotifyScopes:          strings.Fields(env.String("DASHBOARD_SPOTIFY_SCOPES", strings.Join(defaultSpotifyScopes, " "))),
		Origin:                 strings.TrimRight(env.String("ORIGIN", ""), "/"),
		TwitchClientID:         env.String("TWITCH_CLIENT_ID", ""),
		TwitchClientSecret:     env.String("TWITCH_CLIENT_SECRET", ""),
		TwitchRedirectURI:      env.String("TWITCH_REDIRECT_URI", ""),
		TwitchBotUserID:        strings.TrimSpace(env.String("TWITCH_BOT_USER_ID", "")),
		LoginScopes:            strings.Fields(env.String("DASHBOARD_LOGIN_SCOPES", "")),
		SessionKey:             strings.TrimSpace(env.String("SESSION_KEY", "")),
		ImpersonationPublicKey: env.String("IMPERSONATION_PUBLIC_KEY", ""),
		TebexCancelURL:         httpsURL(env.String("TEBEX_CANCEL_URL", "")),
		InvalidationPrefix:     env.String(conf.CacheInvalidationPrefix.Key(), conf.CacheInvalidationPrefix.Default()),
		L1CacheCapacity:        env.Int("DASHBOARD_L1_CACHE_CAPACITY", 5000),
		LocalesDir:             env.String("LOCALES_DIR", "../../locales"),
		NATSURL:                env.String("NATS_URL", "nats://127.0.0.1:4222"),
		ValkeyAddr:             env.String("VALKEY_ADDR", "127.0.0.1:6379"),
		ValkeyPassword:         env.String("VALKEY_PASSWORD", ""),
		Subjects:               loadSubjects(env),
	}
}
