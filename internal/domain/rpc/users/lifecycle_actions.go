// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package usersrpc

type LifecycleAction string

const (
	LifecycleGet               LifecycleAction = "get"
	LifecycleDue               LifecycleAction = "due"
	LifecycleSeed              LifecycleAction = "seed"
	LifecycleSeedAck           LifecycleAction = "seed_ack"
	LifecycleSeedBlocked       LifecycleAction = "seed_blocked"
	LifecycleEnable            LifecycleAction = "enable"
	LifecycleDisable           LifecycleAction = "disable"
	LifecycleSubscriptionOwned LifecycleAction = "subscription_owned"
	LifecycleBan               LifecycleAction = "ban"
	LifecycleUnban             LifecycleAction = "unban"
	LifecycleVerifiedUnban     LifecycleAction = "verified_unban"
	LifecycleTimeout           LifecycleAction = "timeout"
	LifecycleTimeoutExpired    LifecycleAction = "timeout_expired"
	LifecycleGrantMissing      LifecycleAction = "grant_missing"
	LifecycleGrantRestored     LifecycleAction = "grant_restored"
	LifecycleGrantSaved        LifecycleAction = "grant_saved"
	LifecycleOnboarded         LifecycleAction = "onboarded"
	LifecycleScopeMissing      LifecycleAction = "scope_missing"
	LifecycleEngage            LifecycleAction = "engage"
	LifecycleDormancy          LifecycleAction = "dormancy"
	LifecycleDormancyClaim     LifecycleAction = "dormancy_claim"
	LifecycleDormancyProbe     LifecycleAction = "dormancy_probe"
	LifecycleDormancyLive      LifecycleAction = "dormancy_live"
	LifecycleDormancyDefer     LifecycleAction = "dormancy_defer"
	LifecycleRetry             LifecycleAction = "retry"
	LifecycleEnrollRetry       LifecycleAction = "enroll_retry"
	LifecycleDegradedRetry     LifecycleAction = "degraded_retry"
	LifecycleClaim             LifecycleAction = "claim"
	LifecycleRecoverySuccess   LifecycleAction = "recovery_success"
	LifecycleRecoveryFailed    LifecycleAction = "recovery_failed"
	LifecycleControlClaim      LifecycleAction = "control_claim"
	LifecycleControlSuccess    LifecycleAction = "control_success"
	LifecycleControlFailed     LifecycleAction = "control_failed"
	LifecycleCleanupClaim      LifecycleAction = "cleanup_claim"
	LifecycleCleanupSuccess    LifecycleAction = "cleanup_success"
	LifecycleCleanupFailed     LifecycleAction = "cleanup_failed"
	LifecycleNoticeEligible    LifecycleAction = "notice_eligible"
	LifecycleNoticeClaim       LifecycleAction = "notice_claim"
	LifecycleNoticeAck         LifecycleAction = "notice_ack"
	LifecycleRetractionAck     LifecycleAction = "retraction_ack"
	LifecycleEraseClaim        LifecycleAction = "erase_claim"
	LifecycleEraseAck          LifecycleAction = "erase_ack"
)

const (
	ReasonGrantMissing       = "grant_missing"
	ReasonBotBanned          = "bot_banned"
	ReasonSeedUnknown        = "unknown"
	ReasonStreamOffline      = "offline"
	ReasonLiveUnavailable    = "unavailable"
	ReasonListenerTransient  = "listener_transient"
	ReasonListenerPermission = "listener_permission"
	ReasonListenerRevoked    = "listener_revoked"
	ErasedByOutgress         = "outgress"
	ErasedByNotifications    = "notifications"
)
