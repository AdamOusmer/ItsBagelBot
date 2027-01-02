// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package eventsub

const (
	StreamOnline  = "stream.online"
	StreamOffline = "stream.offline"

	ChatMessage           = "channel.chat.message"
	ChatNotification      = "channel.chat.notification"
	ChatMessageDelete     = "channel.chat.message_delete"
	ChatClear             = "channel.chat.clear"
	ChatClearUserMessages = "channel.chat.clear_user_messages"

	ChannelUpdate       = "channel.update"
	ChannelFollow       = "channel.follow"
	ChannelSubscribe    = "channel.subscribe"
	ChannelSubGift      = "channel.subscription.gift"
	ChannelSubMessage   = "channel.subscription.message"
	ChannelCheer        = "channel.cheer"
	ChannelRaid         = "channel.raid"
	ChannelBan          = "channel.ban"
	ChannelUnban        = "channel.unban"
	ChannelUnbanRequest = "channel.unban_request.create"
	ChannelAdBreakBegin = "channel.ad_break.begin"

	RewardRedemption = "channel.channel_points_custom_reward_redemption.add"

	UserUpdate              = "user.update"
	UserAuthorizationGrant  = "user.authorization.grant"
	UserAuthorizationRevoke = "user.authorization.revoke"

	ConduitShardDisabled = "conduit.shard.disabled"
)
