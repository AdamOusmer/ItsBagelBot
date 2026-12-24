// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package forms

import (
	"net/http"

	"go.laravel.com/web"
)

func SeeOther(location string) *web.Response {
	return web.Redirect(location).WithStatus(http.StatusSeeOther)
}
