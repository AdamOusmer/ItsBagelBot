// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package layoutprop

import (
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Kept(r *web.Request, prop *inertia.Prop) *inertia.Prop {
	return prop.Once().Fresh(Reloading(r))
}

func Reloading(r *web.Request) bool {
	ref, err := url.Parse(r.Header.Get("Referer"))
	return err == nil && ref.Host == r.Host && ref.RequestURI() == r.URL.RequestURI()
}
