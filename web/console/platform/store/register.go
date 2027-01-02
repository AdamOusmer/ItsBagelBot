// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package store

import (
	"time"

	laravel "go.laravel.com"

	"ItsBagelBot/web/console/platform/session"
)

func Register(app *laravel.Registrar, backend Backend) {
	lifetime := time.Duration(app.Env().Int("SESSION_LIFETIME", int(session.TTL/time.Minute))) * time.Minute
	app.SessionStore(Driver, NewSessionStore(lifetime, backend))
	app.CacheStore(Driver, NewCacheStore(backend))
}
