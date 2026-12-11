// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type tree map[string]any

type Catalog struct {
	trees map[Locale]tree
}

func LoadCatalog(dir string) (*Catalog, error) {
	catalog := &Catalog{trees: map[Locale]tree{}}
	for _, locale := range Locales {
		merged, err := catalogRoot(filepath.Join(dir, string(locale), "console")).load()
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		catalog.trees[locale] = merged
	}
	return catalog, nil
}

type catalogRoot string

func (root catalogRoot) load() (tree, error) {
	merged := tree{}
	err := filepath.WalkDir(string(root), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".json") {
			return nil
		}
		return root.mergeFile(merged, path)
	})
	return merged, err
}

func (root catalogRoot) mergeFile(into tree, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var content map[string]any
	if err := json.Unmarshal(raw, &content); err != nil {
		return err
	}
	relative, _ := filepath.Rel(string(root), path)
	prefix := strings.Split(strings.TrimSuffix(filepath.ToSlash(relative), ".json"), "/")
	if prefix[len(prefix)-1] == "index" {
		prefix = prefix[:len(prefix)-1]
	}
	mergeInto(into, prefix, content)
	return nil
}

func mergeInto(root tree, prefix []string, content map[string]any) {
	for key, value := range content {
		path := append(append([]string{}, prefix...), strings.Split(key, ".")...)
		if branch, ok := value.(map[string]any); ok {
			mergeInto(root, path, branch)
			continue
		}
		parent := branchAt(root, path[:len(path)-1])
		parent[path[len(path)-1]] = value
	}
}

func branchAt(root tree, path []string) tree {
	node := root
	for _, part := range path {
		next, ok := node[part].(tree)
		if !ok {
			next = tree{}
			node[part] = next
		}
		node = next
	}
	return node
}

type messageKey string

func (t tree) lookup(key messageKey) any {
	var node any = t
	for _, part := range strings.Split(string(key), ".") {
		branch, ok := node.(tree)
		if !ok {
			return nil
		}
		node = branch[part]
	}
	return node
}

func (c *Catalog) text(locale Locale, key messageKey) (string, bool) {
	for _, candidate := range []Locale{locale, DefaultLocale} {
		if value, ok := c.trees[candidate].lookup(key).(string); ok {
			return value, true
		}
	}
	return "", false
}

func (c *Catalog) Translate(locale Locale, key string, params map[string]string) string {
	text, ok := c.text(locale, messageKey(key))
	if !ok {
		return key
	}
	for name, value := range params {
		text = strings.ReplaceAll(text, "{"+name+"}", value)
	}
	return text
}

func (c *Catalog) localeName(locale Locale) string {
	if name, ok := c.trees[locale].lookup("lang.name").(string); ok {
		return name
	}
	return string(locale)
}

func (c *Catalog) LocaleNames() map[string]string {
	names := make(map[string]string, len(Locales))
	for _, locale := range Locales {
		names[string(locale)] = c.localeName(locale)
	}
	return names
}
