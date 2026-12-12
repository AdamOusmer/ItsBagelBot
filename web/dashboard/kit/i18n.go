// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type messageKey string

type messages map[messageKey][]*string

type Catalog struct {
	messages messages
	slots    map[Locale]int
	navs     map[Locale]catalogNavigation
	names    map[string]string
}

type catalogNavigation struct {
	links  []NavChild
	labels map[string]string
}

func LoadCatalog(dir string) (*Catalog, error) {
	catalog := &Catalog{
		messages: make(messages),
		slots:    make(map[Locale]int, len(Locales)),
		navs:     make(map[Locale]catalogNavigation, len(Locales)),
		names:    make(map[string]string, len(Locales)),
	}
	for slot, locale := range Locales {
		catalog.slots[locale] = slot
		err := catalogRoot(filepath.Join(dir, string(locale), "console")).load(catalog.messages, slot)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	for _, locale := range Locales {
		catalog.names[string(locale)] = catalog.localeName(locale)
		catalog.navs[locale] = catalog.buildNavigation(locale)
	}
	return catalog, nil
}

type catalogRoot string

func (root catalogRoot) load(into messages, slot int) error {
	return filepath.WalkDir(string(root), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".json") {
			return nil
		}
		return root.mergeFile(into, slot, path)
	})
}

func (root catalogRoot) mergeFile(into messages, slot int, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var content map[string]any
	if err := json.Unmarshal(raw, &content); err != nil {
		return err
	}
	relative, _ := filepath.Rel(string(root), path)
	prefix := strings.TrimSuffix(filepath.ToSlash(relative), ".json")
	if prefix == "index" {
		prefix = ""
	}
	prefix = strings.TrimSuffix(prefix, "/index")
	into.merge(slot, messageKey(strings.ReplaceAll(prefix, "/", ".")), content)
	return nil
}

func (table messages) merge(slot int, prefix messageKey, content map[string]any) {
	if prefix != "" {
		prefix += "."
	}
	for name, value := range content {
		key := prefix + messageKey(name)
		switch item := value.(type) {
		case map[string]any:
			table.merge(slot, key, item)
		case string:
			values := table[key]
			if values == nil {
				values = make([]*string, len(Locales))
				table[key] = values
			}
			values[slot] = &item
		}
	}
}

func (c *Catalog) text(locale Locale, key messageKey) (string, bool) {
	values := c.messages[key]
	if values == nil {
		return "", false
	}
	for _, candidate := range []Locale{locale, DefaultLocale} {
		if slot, ok := c.slots[candidate]; ok && values[slot] != nil {
			return *values[slot], true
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
	slot := c.slots[locale]
	if names := c.messages["lang.name"]; names != nil && names[slot] != nil {
		return *names[slot]
	}
	return string(locale)
}

func (c *Catalog) LocaleNames() map[string]string {
	return maps.Clone(c.names)
}

func (c *Catalog) ModuleNav(locale Locale) []NavChild {
	return slices.Clone(c.navigation(locale).links)
}

func (c *Catalog) NavLabels(locale Locale) map[string]string {
	return maps.Clone(c.navigation(locale).labels)
}

func (c *Catalog) navigation(locale Locale) catalogNavigation {
	nav, ok := c.navs[locale]
	if !ok {
		nav = c.navs[DefaultLocale]
	}
	return nav
}

func (c *Catalog) buildNavigation(locale Locale) catalogNavigation {
	translate := func(key string) string { return c.Translate(locale, key, nil) }
	labels := make(map[string]string, len(DashboardSections)+2)
	for _, section := range DashboardSections {
		labels[section.LabelKey] = translate(section.LabelKey)
	}
	for _, key := range []string{"nav.channelpoints", "nav.beta"} {
		labels[key] = translate(key)
	}
	return catalogNavigation{links: ModuleSectionLinks(translate), labels: labels}
}
