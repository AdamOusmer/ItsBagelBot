// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package brand

import (
	"embed"
	"io/fs"
)

//go:embed motion/gif/symbol/standard-256.gif motion/gif/symbol/premium-256.gif
var motion embed.FS

func Symbols() fs.FS {
	symbols, err := fs.Sub(motion, "motion/gif/symbol")
	if err != nil {
		panic(err)
	}
	return symbols
}
