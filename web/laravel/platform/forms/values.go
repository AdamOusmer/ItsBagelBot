// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package forms

import "go.laravel.com/web"

func Values(r *web.Request) map[string]string {
	values, err := r.Bind[map[string]string]()
	if err != nil {
		return map[string]string{}
	}
	return values
}
