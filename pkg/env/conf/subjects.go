// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package conf

import (
	"strings"

	"ItsBagelBot/pkg/bus/subject"
	"ItsBagelBot/pkg/env"
)

type Subject struct {
	key      string
	fallback string
}

func (s Subject) Get() string { return env.Get(s.key, s.fallback) }

func (s Subject) Key() string { return s.key }

func (s Subject) Default() string { return s.fallback }

var (
	CacheInvalidationPrefix   = Subject{"NATS_CACHE_INVALIDATION_PREFIX", "cache.invalidate"}
	ProjectionUsersSubject    = Subject{"NATS_INTERNAL_PROJECTION_USERS_SUBJECT", "rpc.internal.projection.users.get"}
	ProjectionModulesSubject  = Subject{"NATS_INTERNAL_PROJECTION_MODULES_SUBJECT", "rpc.internal.projection.modules.get"}
	ProjectionCommandsSubject = Subject{"NATS_INTERNAL_PROJECTION_COMMANDS_SUBJECT", "rpc.internal.projection.commands.get"}
	ProjectorDashboardPrefix  = Subject{"NATS_PROJECTOR_DASHBOARD_SUBJECT_PREFIX", "rpc.projector.dashboard"}

	IngressPremiumSubject   = Subject{"NATS_INGRESS_PREMIUM_SUBJECT", subject.IngressPremium}
	IngressStandardSubject  = Subject{"NATS_INGRESS_STANDARD_SUBJECT", subject.IngressStandard}
	StreamLaneSubject       = Subject{"NATS_SUBJECT_LANE_STREAM", subject.IngressStream}
	OutgressPremiumSubject  = Subject{"NATS_OUTGRESS_PREMIUM_SUBJECT", subject.OutgressPremium}
	OutgressStandardSubject = Subject{"NATS_OUTGRESS_STANDARD_SUBJECT", subject.OutgressStandard}
	OutgressSystemSubject   = Subject{"NATS_OUTGRESS_SYSTEM_SUBJECT", subject.OutgressSystem}
	OutgressRPCPrefix       = Subject{"NATS_OUTGRESS_RPC_PREFIX", "rpc.outgress"}

	UsersGetSubject      = Subject{"NATS_INTERNAL_USERS_GET_SUBJECT", "rpc.internal.users.get"}
	UsersEmailSubject    = Subject{"NATS_INTERNAL_USERS_EMAIL_SUBJECT", "rpc.internal.users.email.get"}
	TokensSubjectPrefix  = Subject{"NATS_INTERNAL_TOKENS_SUBJECT_PREFIX", "rpc.internal.tokens"}
	BillingApplySubject  = Subject{"NATS_INTERNAL_BILLING_SUBJECT", "rpc.internal.billing.apply"}
	CommandsPrefix       = Subject{"NATS_COMMANDS_SUBJECT_PREFIX", "rpc.commands"}
	FetchKeyPrefix       = Subject{"NATS_INTERNAL_FETCH_KEY_SUBJECT_PREFIX", "rpc.internal.commands.fetchkey"}
	ModulesPrefix        = Subject{"NATS_MODULES_SUBJECT_PREFIX", "rpc.modules"}
	GoveeKeyPrefix       = Subject{"NATS_INTERNAL_GOVEE_KEY_SUBJECT_PREFIX", "rpc.internal.govee.key"}
	SpotifyKeyPrefix     = Subject{"NATS_INTERNAL_SPOTIFY_KEY_SUBJECT_PREFIX", "rpc.internal.spotify.key"}
	LoyaltyPrefix        = Subject{"NATS_LOYALTY_SUBJECT_PREFIX", "rpc.loyalty"}
	GossipPrefix         = Subject{"NATS_GOSSIP_SUBJECT_PREFIX", "rpc.gossip"}
	BroadcasterLive      = Subject{"NATS_BROADCASTER_LIVE_SUBJECT", "rpc.broadcaster.live.get"}
	AdminNotifications   = Subject{"NATS_ADMIN_NOTIFICATIONS_SUBJECT_PREFIX", "rpc.admin.notifications"}
	NotificationsCleanup = Subject{"NATS_NOTIFICATIONS_CLEANUP_SUBJECT", "rpc.internal.notifications.cleanup"}

	ProjectionFetchesSubject = Subject{"NATS_INTERNAL_PROJECTION_COMMANDS_FETCHES_SUBJECT", "rpc.internal.projection.commands.fetches.get"}
	UsersMarketingPrefix     = Subject{"NATS_INTERNAL_USERS_MARKETING_SUBJECT_PREFIX", "rpc.internal.users.marketing"}
	DashboardPrefix          = Subject{"NATS_DASHBOARD_SUBJECT_PREFIX", "rpc.dashboard"}
	DelegationPrefix         = Subject{"NATS_DELEGATION_SUBJECT_PREFIX", "rpc.delegation"}
	NotificationsPrefix      = Subject{"NATS_NOTIFICATIONS_SUBJECT_PREFIX", "rpc.notifications"}
	TransactionsPrefix       = Subject{"NATS_TRANSACTIONS_SUBJECT_PREFIX", "rpc.transactions"}
	GoveeSettingsPrefix      = Subject{"NATS_MODULES_GOVEE_SUBJECT_PREFIX", "rpc.modules.govee"}
	SpotifySettingsPrefix    = Subject{"NATS_MODULES_SPOTIFY_SUBJECT_PREFIX", "rpc.modules.spotify"}
	BroadcasterStatus        = Subject{"NATS_BROADCASTER_STATUS_SUBJECT", "rpc.broadcaster.status.get"}
	BroadcasterStreamInfo    = Subject{"NATS_BROADCASTER_STREAM_INFO_SUBJECT", "rpc.broadcaster.stream_info.get"}
	BroadcasterLiveList      = Subject{"NATS_BROADCASTER_LIVE_LIST_SUBJECT", "rpc.broadcaster.live.list"}

	AdminAuthPrefix         = Subject{"NATS_ADMIN_AUTH_SUBJECT_PREFIX", "rpc.admin.user.auth"}
	AdminAuditPrefix        = Subject{"NATS_ADMIN_AUDIT_SUBJECT_PREFIX", "rpc.admin.user.audit"}
	AdminUserPrefix         = Subject{"NATS_ADMIN_USER_SUBJECT_PREFIX", "rpc.admin.user"}
	AdminMarketingPrefix    = Subject{"NATS_ADMIN_MARKETING_SUBJECT_PREFIX", "rpc.admin.marketing"}
	AdminAnalyticsSubject   = Subject{"NATS_ADMIN_ANALYTICS_SUBJECT", "rpc.admin.analytics"}
	AdminActiveStaffSubject = Subject{"NATS_INTERNAL_ADMIN_ACTIVE_STAFF_SUBJECT", "rpc.internal.admin.staff.active"}
	AdminAuditAppendSubject = Subject{"NATS_INTERNAL_ADMIN_AUDIT_SUBJECT", "rpc.internal.admin.audit.append"}
)

func BotUserID() string { return strings.TrimSpace(env.Get("TWITCH_BOT_USER_ID", "")) }
