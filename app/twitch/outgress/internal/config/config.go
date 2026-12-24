// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package config

import (
	"time"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/bus/subject"
	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/env/conf"
	"ItsBagelBot/pkg/svcboot"
)

type Config struct {
	svcboot.Infra

	PremiumSubject  string
	StandardSubject string
	SystemSubject   string
	RPCPrefix       string

	MinRoutines    int
	MaxRoutines    int
	MaxConsumers   int
	ScaleUpAfter   time.Duration
	ScaleDownAfter time.Duration
	PremiumReserve int

	SystemWorkers int

	TwitchClientID        string
	TwitchClientSecret    string
	TwitchExtensionSecret string

	TwitchConduitID string

	TwitchBotUserID string

	TwitchBotRefreshToken string

	TokensSubjectPrefix string

	CacheInvalidatePrefix string

	LiveTTL time.Duration

	StreamLaneSubject string

	AuthzGrantedSubject    string
	AuthzRevokedSubject    string
	AuthzSubRevokedSubject string
	UserUpdateSubject      string

	NotifySendSubject    string
	UsersStateSubject    string
	UsersActiveSubject   string
	UsersIdentitySubject string

	RateRegion          string
	LeaseEpoch          time.Duration
	LeaseGuard          time.Duration
	LeaseMinMembers     int
	LeaseReplicas       int
	LeaseReplicaTimeout time.Duration
}

func Load() *Config {
	return &Config{
		Infra:                  svcboot.LoadInfra(),
		PremiumSubject:         conf.OutgressPremiumSubject.Get(),
		StandardSubject:        conf.OutgressStandardSubject.Get(),
		SystemSubject:          conf.OutgressSystemSubject.Get(),
		RPCPrefix:              conf.OutgressRPCPrefix.Get(),
		TwitchClientID:         env.MustGet("TWITCH_CLIENT_ID"),
		TwitchClientSecret:     env.MustGet("TWITCH_CLIENT_SECRET"),
		TwitchExtensionSecret:  env.Get("TWITCH_EXTENSION_SECRET", ""),
		TwitchConduitID:        env.MustGet("TWITCH_CONDUIT_ID"),
		TwitchBotUserID:        conf.BotUserID(),
		TwitchBotRefreshToken:  env.Get("TWITCH_BOT_REFRESH_TOKEN", ""),
		TokensSubjectPrefix:    conf.TokensSubjectPrefix.Get(),
		CacheInvalidatePrefix:  conf.CacheInvalidationPrefix.Get(),
		LiveTTL:                env.GetDuration("WORKER_LIVE_TTL", 12*time.Hour),
		StreamLaneSubject:      conf.StreamLaneSubject.Get(),
		AuthzGrantedSubject:    env.Get("NATS_SUBJECT_AUTHZ_GRANTED", subject.AuthzGranted),
		AuthzRevokedSubject:    env.Get("NATS_SUBJECT_AUTHZ_REVOKED", subject.AuthzRevoked),
		AuthzSubRevokedSubject: env.Get("NATS_SUBJECT_AUTHZ_SUBREVOKED", subject.AuthzSubRevoked),
		UserUpdateSubject:      env.Get("NATS_SUBJECT_USER_UPDATE", subject.AuthzUserUpdate),
		NotifySendSubject:      conf.AdminNotifications.Get() + ".send",
		UsersStateSubject:      conf.DashboardPrefix.Get() + "." + usersrpc.DashboardVerbStateGet,
		UsersActiveSubject:     conf.DashboardPrefix.Get() + "." + usersrpc.DashboardVerbActiveSet,
		UsersIdentitySubject:   conf.DashboardPrefix.Get() + "." + usersrpc.DashboardVerbIdentitySync,
		MinRoutines:            env.GetInt("OUTGRESS_MIN_ROUTINES", 2),
		MaxRoutines:            env.GetInt("OUTGRESS_MAX_ROUTINES", 8),
		MaxConsumers:           env.GetInt("OUTGRESS_MAX_CONSUMERS", 3),
		ScaleUpAfter:           env.GetDuration("OUTGRESS_SCALE_UP_AFTER", 5*time.Second),
		ScaleDownAfter:         env.GetDuration("OUTGRESS_SCALE_DOWN_AFTER", 30*time.Second),
		PremiumReserve:         env.GetInt("OUTGRESS_PREMIUM_RESERVE_PERCENT", 25),
		SystemWorkers:          env.GetInt("OUTGRESS_SYSTEM_WORKERS", 2),
		RateRegion:             env.Get("OUTGRESS_REGION", "local"),
		LeaseEpoch:             env.GetDuration("OUTGRESS_LEASE_EPOCH", 30*time.Second),
		LeaseGuard:             env.GetDuration("OUTGRESS_LEASE_GUARD", 250*time.Millisecond),
		LeaseMinMembers:        env.GetInt("OUTGRESS_LEASE_MIN_MEMBERS", 1),
		LeaseReplicas:          env.GetInt("OUTGRESS_LEASE_REPLICAS", 0),
		LeaseReplicaTimeout:    env.GetDuration("OUTGRESS_LEASE_REPLICA_TIMEOUT", 2*time.Second),
	}
}
