// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"path"

	"ItsBagelBot/brand"
)

//go:embed shell.html base kinds assets
var files embed.FS

var symbols = brand.Symbols()

const shellName = "shell.html"

var contentTypes = map[string]string{
	".LICENSE": "text/plain; charset=utf-8",
	".css":     "text/css; charset=utf-8",
	".gif":     "image/gif",
	".js":      "text/javascript; charset=utf-8",
	".pet":     "application/octet-stream",
	".svg":     "image/svg+xml",
	".ttf":     "font/ttf",
	".webp":    "image/webp",
	".woff2":   "font/woff2",
}

type Asset struct {
	Body        []byte
	ContentType string
}

var page = fillShell()

func Page() []byte {
	return page
}

func File(name string) (Asset, bool) {
	contentType, ok := contentTypes[path.Ext(name)]
	if !ok {
		return Asset{}, false
	}
	body, err := fs.ReadFile(sourceOf(name))
	if err != nil {
		return Asset{}, false
	}
	return Asset{Body: body, ContentType: contentType}, true
}

func sourceOf(name string) (fs.FS, string) {
	if dir, base := path.Split(name); dir == "assets/" && path.Ext(base) == ".gif" {
		return symbols, base
	}
	return files, name
}

func fillShell() []byte {
	shell, err := files.ReadFile(shellName)
	if err != nil {
		panic(err)
	}
	return bytes.ReplaceAll(shell, []byte("__OVERLAY_VERSION__"), []byte(version()))
}

func version() string {
	sum := sha256.New()
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := files.ReadFile(name)
		sum.Write([]byte(name))
		sum.Write(body)
		return err
	})
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(sum.Sum(nil))
}
