// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package usersrpc

const (
	DashboardVerbUpsertUser         = "upsert_user"
	DashboardVerbGrantSave          = "grant_save"
	DashboardVerbGrantHas           = "grant_has"
	DashboardVerbActiveSet          = "active_set"
	DashboardVerbActiveGet          = "active_get"
	DashboardVerbStatusGet          = "status_get"
	DashboardVerbStateGet           = "state_get"
	DashboardVerbConsentSet         = "consent_set"
	DashboardVerbMarketingSet       = "marketing_set"
	DashboardVerbSessionReplaySet   = "session_replay_set"
	DashboardVerbMarketingTokenGet  = "marketing_token_get"
	DashboardVerbMarketingTokenSet  = "marketing_token_set"
	DashboardVerbLifecycleRetry     = "lifecycle_retry"
	DashboardVerbLoginResolve       = "login_resolve"
	DashboardVerbIdentitySync       = "identity_sync"
	DashboardVerbOnboardedSet       = "onboarded_set"
	DashboardVerbLocaleSet          = "locale_set"
	DashboardVerbCommandsPageSet    = "commands_page_set"
	DashboardVerbLeaderboardPageSet = "leaderboard_page_set"
	DashboardVerbSongQueuePageSet   = "songqueue_page_set"
	DashboardVerbVoiceGet           = "voice_get"
	DashboardVerbVoiceSafety        = "voice_safety"
	DashboardVerbDeleteSelf         = "delete_self"
)

const (
	AdminVerbGet            = "get"
	AdminVerbList           = "list"
	AdminVerbStats          = "stats"
	AdminVerbEnrollment     = "enrollment"
	AdminVerbOverview       = "overview"
	AdminVerbTokenStatus    = "token_status"
	AdminVerbBan            = "ban"
	AdminVerbUnban          = "unban"
	AdminVerbSetStatus      = "set_status"
	AdminVerbVoiceUsageSet  = "voice_usage_set"
	AdminVerbSetActive      = "set_active"
	AdminVerbSetCreatorCode = "set_creator_code"
	AdminVerbTestSet        = "test.set"
	AdminVerbAlphaSet       = "alpha.set"
	AdminVerbReset          = "reset"
	AdminVerbTokenSet       = "token_set"
	AdminVerbTokenClear     = "token_clear"
	AdminVerbBotTokenSet    = "bot_token_set"
	AdminVerbDelete         = "delete"
)
