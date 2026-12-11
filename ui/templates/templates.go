// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package uitemplates

import (
	"embed"
	"html/template"
	"io/fs"
	"strings"
)

//go:embed views/*.html data/*.json
var embedded embed.FS

var FS = subFS("views")

func subFS(dir string) fs.FS {
	sub, err := fs.Sub(embedded, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func parse() (*template.Template, error) {
	root := template.New("ui").Funcs(Funcs())
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		body, err := fs.ReadFile(FS, entry.Name())
		if err != nil {
			return nil, err
		}
		if _, err := root.New("ui::" + strings.TrimSuffix(entry.Name(), ".html")).Parse(string(body)); err != nil {
			return nil, err
		}
	}
	return root, nil
}
