// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import "fmt"

const (
	MaxFetchURLBytes      = 512
	CodeFetchDefCollision = "fetch_def_collision"
	CodeFetchDefCreated   = "fetch_def_created"
)

type FetchSlotSink interface {
	Acquire(url string) (string, bool)
}

type FetchDefs struct {
	list  []ManifestFetch
	names map[string]struct{}
}

func NewFetchDefs() *FetchDefs {
	return &FetchDefs{names: map[string]struct{}{}}
}

func (d *FetchDefs) Len() int {
	return len(d.list)
}

func (d *FetchDefs) List() []ManifestFetch {
	return d.list
}

func (d *FetchDefs) Register(def ManifestFetch, diags *[]Diagnostic) bool {
	if _, taken := d.names[def.Name]; taken {
		message := fmt.Sprintf("fetch definition %s was already synthesized with different contents; the earlier one wins", Quote(def.Name))
		*diags = append(*diags, WarnDiag(-1, CodeFetchDefCollision, message))
		return false
	}
	if len(d.list) >= MaxCommands {
		return false
	}
	d.names[def.Name] = struct{}{}
	d.list = append(d.list, def)
	*diags = append(*diags, WarnDiag(-1, CodeFetchDefCreated, createdFetchDefMessage(def)))
	return true
}

func createdFetchDefMessage(def ManifestFetch) string {
	if def.URL != "" {
		return fmt.Sprintf("created fetch definition %s for %s; review it under Commands → Fetch definitions", Quote(def.Name), def.URL)
	}
	return fmt.Sprintf("created fetch definition %s; add its URL under Commands → Fetch definitions", Quote(def.Name))
}

var manifestSources = map[FetchSlugSource]Source{
	FetchSlugSE:       SourceStreamElements,
	FetchSlugMoobot:   SourceMoobot,
	FetchSlugNightbot: SourceNightbot,
	FetchSlugFossabot: SourceFossabot,
	FetchSlugWizebot:  SourceWizebot,
	FetchSlugSlcb:     SourceStreamlabs,
}

type slotSink struct {
	source FetchSlugSource
	base   string
	defs   *FetchDefs
	diags  *[]Diagnostic
	byURL  map[string]string
	slots  int
}

func MakeFetchSlotSink(source FetchSlugSource, commandName string, defs *FetchDefs, diags *[]Diagnostic) FetchSlotSink {
	return &slotSink{
		source: source,
		base:   FetchDefSlug(source, commandName),
		defs:   defs,
		diags:  diags,
		byURL:  map[string]string{},
	}
}

func (s *slotSink) Acquire(url string) (string, bool) {
	if known, ok := s.byURL[url]; ok {
		return known, true
	}
	key := s.base
	if s.slots > 0 {
		key = fmt.Sprintf("%s_%d", s.base, s.slots+1)
	}
	if !s.defs.Register(ManifestFetch{Name: key, URL: url, Source: manifestSources[s.source]}, s.diags) {
		return "", false
	}
	s.slots++
	s.byURL[url] = key
	return key, true
}
