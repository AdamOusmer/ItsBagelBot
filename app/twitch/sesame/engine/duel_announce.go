// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/i18n"
)

func i18nT(locale, key string) string { return i18n.T(locale, key) }

type duelVoice struct {
	locale string
	points string
}

func duelAutoWonText(v duelVoice, payout DuelStake, balance string) string {
	key := "duel.auto_won"
	tokens := []string{"user", payout.Login, "amount", strconv.FormatInt(payout.Stake, 10), "points", v.points}
	if balance == "" {
		key = "duel.auto_won_unpaid"
	} else {
		tokens = append(tokens, "balance", balance)
	}
	return expandTokens(module.Locale(v.locale), tokenExpansion{
		namespace: "duel",
		text:      i18nT(v.locale, key),
		kv:        tokens,
	})
}

func duelNoShowText(v duelVoice, st *DuelState) string {
	return expandTokens(module.Locale(v.locale), tokenExpansion{
		namespace: "duel",
		text:      i18nT(v.locale, "duel.auto_noshow"),
		kv: []string{
			"opener", st.Opener, "target", st.Challenged,
			"amount", strconv.FormatInt(st.OpenerStake, 10), "points", v.points,
		},
	})
}

func (s *ValkeyDuelStore) announce(ctx context.Context, broadcasterID uint64, render func(duelVoice) string) {
	dctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	text := render(s.voiceOf(dctx, broadcasterID))
	if text == "" {
		return
	}
	_ = s.cfg.post(dctx, broadcasterID, announcementLine{text: text}, s.log)
}

func (s *ValkeyDuelStore) voiceOf(ctx context.Context, broadcasterID uint64) duelVoice {
	cfg, _ := ReadLoyaltyConfig(ctx, s.cfg.Proj, broadcasterID)
	return duelVoice{locale: s.localeOf(ctx, broadcasterID), points: cfg.Name()}
}

func (s *ValkeyDuelStore) localeOf(ctx context.Context, broadcasterID uint64) string {
	if u, err := s.cfg.Proj.User(ctx, broadcasterID); err == nil {
		return u.Locale
	}
	return ""
}
