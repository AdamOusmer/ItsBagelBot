// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package giveaways

import (
	"net/http"

	"go.laravel.com/web"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/services"
)

func prizeError(status int, message string) *web.Response {
	return web.JSON(map[string]string{"error": message}).WithStatus(status)
}

func prizes(r *web.Request) *web.Response {
	admin := access.RequireRole(r, access.GiveawaysManage)
	if admin == nil {
		return prizeError(http.StatusForbidden, "forbidden")
	}
	userID := importer.TrimJS(r.URL.Query().Get("q"))
	if !digitsOnly.MatchString(userID) {
		return prizeError(http.StatusBadRequest, "numeric user id required")
	}
	awards, err := services.From(r.Context()).GiveawayHistory(r.Context(), admin.ID, userID)
	if err != nil {
		return prizeError(http.StatusBadGateway, err.Error())
	}
	return web.JSON(map[string]any{"awards": awards})
}
