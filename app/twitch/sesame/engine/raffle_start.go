// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/draw"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
)

func (c RaffleModuleConfig) Terms(launch RaffleLaunch) draw.Terms {
	launch.MidCountDisabled = !c.MidCountOn()
	return RaffleTerms(launch)
}

type RaffleStart struct {
	draw.OpenRequest
	ModAmount bool
}

func StartRaffle(ctx context.Context, d Deps, req RaffleStart) (draw.Round, string, error) {
	refusal, err := raffleStartRefusal(ctx, d.Proj, req)
	if err != nil || refusal != "" {
		return draw.Round{}, refusal, err
	}
	r, result, err := d.Draw.Open(ctx, req.OpenRequest)
	switch {
	case errors.Is(err, draw.ErrInvalidTerms):
		return draw.Round{}, "invalid", nil
	case err != nil || result == draw.Opened:
		return r, "", err
	case result == draw.JoinableBusy:
		active, _, err := d.Draw.Joinable(ctx, req.Channel)
		return draw.Round{}, raffleBusyReason(active), err
	default:
		return draw.Round{}, "busy_raffle", nil
	}
}

func raffleStartRefusal(ctx context.Context, proj projection.Reader, req RaffleStart) (string, error) {
	view, state, err := ModuleLookup{Proj: proj, BroadcasterID: uint64(req.Channel), Name: catalog.ModLoyalty, Absent: ModuleOff}.Resolve(ctx)
	switch {
	case err != nil:
		return "", err
	case state != ModuleOn:
		return "loyalty_off", nil
	case req.ModAmount && !modsMayAdjustPoints(view):
		return "points_off", nil
	default:
		return "", nil
	}
}

func modsMayAdjustPoints(loyalty projection.ModuleView) bool {
	cfg, ok := decodeLoyaltyConfig(loyalty.Configs)
	return ok && cfg.ModsMayAdjustPoints()
}

func raffleBusyReason(round draw.Round) string {
	if round.Terms.Kind == draw.KindGiveaway {
		return "busy_giveaway"
	}
	return "busy_raffle"
}

func (c RaffleModuleConfig) OpenedLine(ctx context.Context, proj projection.Reader, locale string, r draw.Round) string {
	a := RaffleAnnouncement{Locale: locale}
	fields := raffleOpeningFields(locale, r, DrawCurrencyName(ctx, proj, uint64(r.Channel)))
	return a.render(strings.TrimSpace(c.OpenedMessage), raffleOpenedKey(r.Terms), fields...)
}

func raffleOpeningFields(locale string, r draw.Round, currency string) []string {
	left := r.ClosesAt.Sub(r.OpenedAt)
	return []string{"points", currency, "amount", strconv.FormatInt(r.Terms.Prize.Points, 10),
		"count", strconv.Itoa(draw.ResolveWinners(r.Terms.Winners, 0, r.Terms.Prize)),
		"time", i18n.CompactDuration(locale, left),
		"mins", strconv.FormatInt(int64((left+time.Minute-1)/time.Minute), 10),
		"secs", strconv.FormatInt(int64((left+time.Second-1)/time.Second), 10),
	}
}

func raffleOpenedKey(terms draw.Terms) string {
	switch {
	case terms.Winners.Auto:
		return "raffle.opened.auto"
	case draw.ResolveWinners(terms.Winners, 0, terms.Prize) == 1:
		return "raffle.opened"
	default:
		return "raffle.opened.split"
	}
}
