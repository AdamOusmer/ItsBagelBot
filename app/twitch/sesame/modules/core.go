// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/catalog"

	"go.uber.org/zap"
)

const (
	bagelMessage = "🥯🥯🥯🥯🥯🥯"
	bagelCount   = 3
)

func Core(d engine.Deps) module.Module {
	started := time.Now()

	m := module.FromCatalog(catalog.ModCore)

	m.Command("ping").Run(func(_ context.Context, c *module.Context, _ string, emit module.Emit) error {
		emit(&module.Output{
			Type:          outgress.TypeChat,
			BroadcasterID: c.Env.BroadcasterUserID,
			Text:          fmt.Sprintf(i18n.T(c.Locale, "ping"), i18n.CompactDuration(c.Locale, time.Since(started))),
		})
		return nil
	})

	m.Command("itsbagelbot").Run(itsBagelBot(d))

	m.On(eventsub.ChatMessage, bagelGreet(d))

	return m.Build()
}

func itsBagelBot(d engine.Deps) module.RunFunc {
	return func(ctx context.Context, c *module.Context, args string, emit module.Emit) error {
		text := i18n.T(c.Locale, "core.itsbagelbot")
		if fields := strings.Fields(args); len(fields) > 0 && strings.EqualFold(fields[0], "source") {
			text = i18n.T(c.Locale, "core.source")
		} else if code := creatorCode(ctx, c, d); code != "" {
			text += " | " + fmt.Sprintf(i18n.T(c.Locale, "core.creator_code"), code)
		}
		emit(&module.Output{Type: outgress.TypeChat, BroadcasterID: c.Env.BroadcasterUserID, Text: text})
		return nil
	}
}

func creatorCode(ctx context.Context, c *module.Context, d engine.Deps) string {
	if d.Proj == nil {
		return ""
	}
	user, err := d.Proj.User(ctx, c.BroadcasterID)
	if err != nil {
		c.Log.Warn("core: creator code lookup failed", c.BID(), zap.Error(err))
		return ""
	}
	return user.CreatorCode
}

func chatLine(text string) module.RunFunc {
	return func(_ context.Context, c *module.Context, _ string, emit module.Emit) error {
		emit(&module.Output{
			Type:          outgress.TypeChat,
			BroadcasterID: c.Env.BroadcasterUserID,
			Text:          text,
		})
		return nil
	}
}

func bagelGreet(d engine.Deps) module.EventHandler {
	log := moduleLog(d)
	return func(ctx context.Context, c *module.Context, emit module.Emit) error {
		if !d.Special.Has(c.Env.ChatterUserID) {
			return nil
		}

		live, err := d.Live.IsLive(ctx, c.BroadcasterID)
		if err != nil {
			log.Warn("core: live check failed for bagel", c.BID(), zap.Error(err))
			return nil
		}
		if !live {
			return nil
		}

		if !greetAllowed(ctx, c, d, log) {
			return nil
		}

		log.Debug("bagel greet",
			zap.String("chatter_id", c.Env.ChatterUserID),
			c.BID(),
		)
		for i := 0; i < bagelCount; i++ {
			emit(&module.Output{
				Type:          outgress.TypeChat,
				BroadcasterID: c.Env.BroadcasterUserID,
				Text:          bagelMessage,
			})
		}
		return nil
	}
}

func greetAllowed(ctx context.Context, c *module.Context, d engine.Deps, log *zap.Logger) bool {
	if c.Env.Trial() {
		return true
	}
	first, err := d.Greet.FirstGreet(ctx, c.BroadcasterID, c.Env.ChatterUserID)
	if err != nil {
		log.Warn("core: greet check failed", c.BID(), zap.Error(err))
		return false
	}
	return first
}
