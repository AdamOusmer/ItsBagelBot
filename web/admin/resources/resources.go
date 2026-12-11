// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package resources

import (
	"embed"
	"io/fs"
)

//go:embed views js/lib/access-roles.json
var files embed.FS

var Views, _ = fs.Sub(files, "views")

var AccessRoles, _ = files.ReadFile("js/lib/access-roles.json")
