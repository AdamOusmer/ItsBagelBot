// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package subject

const (
	IngressEventPrefix = "twitch.ingress.event."
	IngressEvents      = IngressEventPrefix + ">"
	IngressPremium     = IngressEventPrefix + "premium"
	IngressStandard    = IngressEventPrefix + "standard"
	IngressStream      = IngressEventPrefix + "stream"

	IngressRetryPrefix = "twitch.ingress.retry."
	IngressRetries     = IngressRetryPrefix + ">"

	IngressStatusRoot = "twitch.ingress.status"
	IngressStatuses   = IngressStatusRoot + ".>"

	AuthzGranted       = IngressStatusRoot + ".authz.granted"
	AuthzRevoked       = IngressStatusRoot + ".authz.revoked"
	AuthzSubRevoked    = IngressStatusRoot + ".authz.subrevoked"
	AuthzUserUpdate    = IngressStatusRoot + ".authz.user_update"
	AuthzBotModeration = IngressStatusRoot + ".authz.bot_moderation"

	OutgressPrefix   = "twitch.outgress."
	OutgressPremium  = OutgressPrefix + "premium"
	OutgressStandard = OutgressPrefix + "standard"
	OutgressSystem   = OutgressPrefix + "system"
)
