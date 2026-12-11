// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"errors"
	"slices"

	"ItsBagelBot/web/dashboard/platform/oauth"
)

var (
	errLoginNotConfigured = errors.New("TWITCH_CLIENT_ID/SECRET/REDIRECT_URI not set")
	errBotNotConfigured   = errors.New("DASHBOARD_TWITCH_CLIENT_ID/SECRET not set")
)

var LoginScopes = []string{"openid", "user:read:email"}

// Without user:read:moderated_channels the bot token 401s; any new scope needs a bot re-auth.
var BotScopes = []string{
	"openid",
	"chat:read",
	"chat:edit",
	"user:read:chat",
	"user:write:chat",
	"user:bot",
	"moderator:read:followers",
	"moderator:read:chatters",
	"moderator:manage:banned_users",
	"moderator:manage:chat_messages",
	"moderator:manage:announcements",
	"moderator:manage:shoutouts",
	"moderator:manage:chat_settings",
	"moderator:manage:unban_requests",
	"user:manage:whispers",
	"user:read:moderated_channels",
	"moderator:read:suspicious_users",
	"moderator:manage:automod",
}

func (s *Services) LoginClient() (oauth.Client, error) {
	app := s.Config.Twitch
	if slices.Contains([]string{app.ClientID, app.ClientSecret, app.RedirectURI}, "") {
		return oauth.Client{}, errLoginNotConfigured
	}
	return oauth.Client{ID: app.ClientID, Secret: app.ClientSecret, RedirectURI: app.RedirectURI}, nil
}

// The bot grant is minted and consumed by the dashboard's Twitch app, so the client id must be the dashboard's.
func (s *Services) BotClient() (oauth.Client, error) {
	bot := s.Config.Bot
	if bot.ClientID == "" || bot.ClientSecret == "" {
		return oauth.Client{}, errBotNotConfigured
	}
	redirect := cmp.Or(bot.RedirectURI, s.Config.Origin+botCallbackPath)
	return oauth.Client{ID: bot.ClientID, Secret: bot.ClientSecret, RedirectURI: redirect, ForceVerify: true}, nil
}
