// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/web/laravel/kit"

	"ItsBagelBot/web/laravel-admin/services"
)

type botReason string

const (
	botState   botReason = "state"
	botOAuth   botReason = "oauth"
	botScope   botReason = "scope"
	botAccount botReason = "account"
	botConfig  botReason = "config"
	botSave    botReason = "save"
)

func botFailed(reason botReason) *web.Response {
	return web.Redirect("/auth/bot/done?e=" + string(reason))
}

func botLogin(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	if svc.Config.Bot.UserID == "" {
		return botFailed(botConfig)
	}
	client, err := svc.BotClient()
	if err != nil {
		return web.Fail(err)
	}
	return botFlow.authorize(client, services.BotScopes)
}

func botCallback(r *web.Request) *web.Response {
	return botFlow.clear(completeBot(r))
}

func completeBot(r *web.Request) *web.Response {
	handshake := botFlow.read(r)
	if !handshake.valid() {
		return botFailed(botState)
	}
	ctx, svc := r.Context(), services.From(r.Context())
	botID := svc.Config.Bot.UserID
	if botID == "" {
		return botFailed(botConfig)
	}
	client, err := svc.BotClient()
	if err != nil {
		return web.Fail(err)
	}
	tokens, err := client.Exchange(ctx, handshake.code, handshake.nonce)
	if err != nil {
		return exchangeFailure(err, botFailed(botOAuth), botFailed(botState))
	}
	if tokens.Claims.Sub != botID {
		return botFailed(botAccount)
	}
	if len(kit.ScopeGap(services.BotScopes, tokens.Scopes)) > 0 {
		return botFailed(botScope)
	}
	if err := svc.BotTokenSet(ctx, tokens); err != nil {
		svc.Log.Error("bot token save failed", zap.Error(err), zap.String("botId", botID))
		return botFailed(botSave)
	}
	return web.Redirect("/auth/bot/done?ok=1")
}
