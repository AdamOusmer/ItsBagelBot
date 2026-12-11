// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package giveaways

import (
	"regexp"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/laravel/kit"

	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

const (
	titleMax        = 160
	reasonMax       = 500
	maxPrizeMonths  = 12
	titleRequired   = "title required"
	reasonRequired  = "internal reason required"
	winnersRequired = "winner count must be a positive whole number"
	monthsRequired  = "prize duration must be a whole number from 1 to 12"
)

var digitsOnly = regexp.MustCompile(`^[0-9]+$`)

func wholeUpTo(raw string, upper int64) (int, bool) {
	number, ok := engagement.SafeInt(raw)
	return int(number), ok && number > 0 && number <= upper
}

func draftFields(form map[string]string) (services.GiveawayCreateInput, *actions.Refusal) {
	title := kit.UTF16Prefix(importer.TrimJS(form["title"]), titleMax)
	reason := kit.UTF16Prefix(importer.TrimJS(form["reason"]), reasonMax)
	winners, winnersOK := wholeUpTo(form["winner_count"], kit.MaxSafeInteger)
	months, monthsOK := wholeUpTo(form["prize_months"], maxPrizeMonths)
	input := services.GiveawayCreateInput{
		GiveawayDraftInput: services.GiveawayDraftInput{WinnerCount: winners, PrizeMonths: months},
		Title:              title,
		Reason:             reason,
	}
	switch {
	case title == "":
		return input, actions.BadRequest(titleRequired)
	case reason == "":
		return input, actions.BadRequest(reasonRequired)
	case !winnersOK:
		return input, actions.BadRequest(winnersRequired)
	case !monthsOK:
		return input, actions.BadRequest(monthsRequired)
	}
	return input, nil
}
