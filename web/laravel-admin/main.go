// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	laravel "go.laravel.com"

	"ItsBagelBot/web/laravel-admin/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
