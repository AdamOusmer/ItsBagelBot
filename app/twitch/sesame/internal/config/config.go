// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package config

import (
	"strings"
	"time"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/env/conf"
	"ItsBagelBot/pkg/svcboot"
)

type Config struct {
	svcboot.Infra

	// A name other than the existing durable's replays the whole DeliverAll stream.
	ConsumerName string
	TTSEnabled   bool
	// Enable only after every loyalty and projector reader supports mixed counter batches.
	PartitionCounters bool

	conf.Lanes

	MinRoutines    int
	MaxRoutines    int
	MinConsumers   int
	MaxConsumers   int
	ScaleUpAfter   time.Duration
	ScaleDownAfter time.Duration
	PremiumReserve int

	// DrainTimeout must stay below the pod's terminationGracePeriodSeconds.
	DrainTimeout time.Duration

	OutgressSystemSubject string
	ProjectionLiveSubject string
	SpecialUserIDs        string
	AutoRefundChannel     string
	CheckinChannelID      string
	BotUserID             string

	PrivateFailureText bool
	ShieldEnabled      bool
	EmotesEnabled      bool
	NukeEnabled        bool

	LiveTTL time.Duration

	IdempotencyEnabled bool
	// Must cover the feeding streams and AckWait or late redeliveries run effects twice.
	IdempotencyTTL time.Duration

	conf.Projection

	CommandsDashboardPrefix string
	ModulesRPCPrefix        string
	PublicBaseURL           string
	LeaderboardBaseURL      string
	QueueBaseURL            string
	GossipRPCPrefix         string
	CheckSongRollout        bool
	LoyaltyRPCPrefix        string
	OutgressRPCPrefix       string
}

func Load() *Config {
	maxRoutines := max(1, env.GetInt("SESAME_MAX_ROUTINES", 8))
	return &Config{
		Infra: svcboot.LoadInfra(),

		ConsumerName:      env.Get("SESAME_CONSUMER_NAME", "worker"),
		TTSEnabled:        env.GetBool("SESAME_TTS_ENABLED", false),
		PartitionCounters: env.GetBool("SESAME_PARTITION_COUNTERS", false),

		Lanes:      conf.LoadLanes(),
		Projection: conf.LoadProjectionViaProjector(),

		MinRoutines:    env.GetInt("SESAME_MIN_ROUTINES", min(4, maxRoutines)),
		MaxRoutines:    maxRoutines,
		MinConsumers:   env.GetInt("SESAME_MIN_CONSUMERS", 1),
		MaxConsumers:   env.GetInt("SESAME_MAX_CONSUMERS", 3),
		ScaleUpAfter:   env.GetDuration("SESAME_SCALE_UP_AFTER", time.Second),
		ScaleDownAfter: env.GetDuration("SESAME_SCALE_DOWN_AFTER", 30*time.Second),
		PremiumReserve: env.GetInt("SESAME_PREMIUM_RESERVE_PERCENT", 25),

		DrainTimeout: env.GetDuration("SESAME_DRAIN_TIMEOUT", 25*time.Second),

		OutgressSystemSubject: conf.OutgressSystemSubject.Get(),

		ProjectionLiveSubject: conf.BroadcasterLive.Get(),

		SpecialUserIDs: env.Get("TWITCH_SPECIAL_USER_IDS", ""),

		AutoRefundChannel: env.Get("TWITCH_AUTOREFUND_CHANNEL", ""),
		CheckinChannelID:  env.Get("TWITCH_CHECKIN_CHANNEL_ID", ""),

		BotUserID: env.Get("TWITCH_BOT_USER_ID", ""),

		PrivateFailureText: env.Get("SESAME_PRIVATE_FAILURE_TEXT", "false") == "true",
		ShieldEnabled:      env.Get("SESAME_NUKE_SHIELD", "false") == "true",
		EmotesEnabled:      env.Get("SESAME_EMOTES", "true") == "true",

		NukeEnabled: env.Get("SESAME_NUKE", "on") != "off",

		LiveTTL: env.GetDuration("SESAME_LIVE_TTL", 12*time.Hour),

		IdempotencyEnabled: env.Get("SESAME_IDEMPOTENCY", "on") != "off",
		IdempotencyTTL:     max(env.GetDuration("SESAME_IDEMPOTENCY_TTL", bus.TwitchEffectRetention()), bus.TwitchEffectRetention()),

		CommandsDashboardPrefix: conf.CommandsPrefix.Get(),

		ModulesRPCPrefix: conf.ModulesPrefix.Get(),

		PublicBaseURL: strings.TrimRight(env.Get("SESAME_PUBLIC_BASE_URL", "https://commands.itsbagelbot.com"), "/"),

		LeaderboardBaseURL: strings.TrimRight(env.Get("SESAME_LEADERBOARD_BASE_URL", "https://leaderboard.itsbagelbot.com"), "/"),
		QueueBaseURL:       strings.TrimRight(env.Get("SESAME_QUEUE_BASE_URL", "https://queue.itsbagelbot.com"), "/"),

		CheckSongRollout: env.GetBool("CHECK_SONG_ROLLOUT", false),
		GossipRPCPrefix:  conf.GossipPrefix.Get(),

		LoyaltyRPCPrefix: conf.LoyaltyPrefix.Get(),

		OutgressRPCPrefix: conf.OutgressRPCPrefix.Get(),
	}
}
