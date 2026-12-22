// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

const (
	blockTrack  = "track"
	blockArtist = "artist"
	blockAlbum  = "album"

	catalogIDLength = 22
	entryNameRunes  = 64
)

var blockKinds = []string{blockTrack, blockArtist, blockAlbum}

type SongRules struct {
	MaxPerArtist     *int `json:"maxPerArtist"`
	MaxMinutes       *int `json:"maxMinutes"`
	RefuseExplicit   bool `json:"refuseExplicit"`
	RefuseDuplicates bool `json:"refuseDuplicates"`
}

type Limits struct {
	Quotas   Quotas
	MaxDepth *int
	Rules    SongRules
}

type SongBlock struct {
	Kind string `json:"k"`
	ID   string `json:"id"`
	Name string `json:"n"`
}

type BannedViewer struct {
	ID   string `json:"id"`
	Name string `json:"n"`
}

func readRules(raw any) SongRules {
	object := asMap(raw)
	return SongRules{
		MaxPerArtist: positiveCount(object["maxPerArtist"]), MaxMinutes: positiveCount(object["maxMinutes"]),
		RefuseExplicit: object["refuseExplicit"] == true, RefuseDuplicates: object["refuseDuplicates"] == true,
	}
}

func readEntries[T any](raw any, shape func(map[string]any) T) []T {
	values, _ := raw.([]any)
	entries := make([]T, 0, len(values))
	for _, value := range values {
		entries = append(entries, shape(asMap(value)))
	}
	return entries
}

func readBlock(entry map[string]any) SongBlock {
	return SongBlock{Kind: services.JSString(entry["k"]), ID: services.JSString(entry["id"]), Name: services.JSString(entry["n"])}
}

func readBanned(entry map[string]any) BannedViewer {
	return BannedViewer{ID: services.JSString(entry["id"]), Name: services.JSString(entry["n"])}
}

func (b SongBlock) valid() bool {
	return slices.Contains(blockKinds, b.Kind) && len(b.ID) == catalogIDLength && !strings.ContainsFunc(b.ID, notAlphanumeric)
}

func notAlphanumeric(r rune) bool {
	return r > unicode.MaxASCII || !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

func (b SongBlock) same(other SongBlock) bool { return b.Kind == other.Kind && b.ID == other.ID }

func (v BannedViewer) valid() bool {
	id, err := strconv.ParseUint(v.ID, 10, 64)
	return err == nil && validate.UserID(id) == nil
}

func (v BannedViewer) same(other BannedViewer) bool { return v.ID == other.ID }

// The modules service refuses a whole config holding a floor term, so an offensive title keeps its id and loses its name.
func storedName(name string) string {
	clean := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, name))
	if _, hit := moderation.CheckFloor(clean); hit {
		return ""
	}
	if runes := []rune(clean); len(runes) > entryNameRunes {
		return string(runes[:entryNameRunes])
	}
	return clean
}

type listEntry[T any] interface {
	valid() bool
	same(T) bool
}

func parseEntries[T listEntry[T]](raw string) ([]T, bool) {
	var entries []T
	if err := codec.Unmarshal([]byte(raw), &entries); err != nil || len(entries) == 0 {
		return nil, false
	}
	return entries, !slices.ContainsFunc(entries, func(entry T) bool { return !entry.valid() })
}

func withEntries[T listEntry[T]](list, added []T) []T {
	for _, entry := range added {
		if !slices.ContainsFunc(list, entry.same) {
			list = append(list, entry)
		}
	}
	return list
}

func withoutEntries[T listEntry[T]](list, removed []T) []T {
	return slices.DeleteFunc(list, func(entry T) bool { return slices.ContainsFunc(removed, entry.same) })
}

func (s Store) Block(ctx context.Context, songs []SongBlock) (Result, error) {
	for i := range songs {
		songs[i].Name = storedName(songs[i].Name)
	}
	return s.editConfig(ctx, func(view View) map[string]any {
		return map[string]any{"blocklist": withEntries(view.Blocklist, songs)}
	})
}

func (s Store) Unblock(ctx context.Context, songs []SongBlock) (Result, error) {
	return s.editConfig(ctx, func(view View) map[string]any {
		return map[string]any{"blocklist": withoutEntries(view.Blocklist, songs)}
	})
}

func (s Store) Ban(ctx context.Context, viewers []BannedViewer) (Result, error) {
	for i := range viewers {
		viewers[i].Name = storedName(viewers[i].Name)
	}
	return s.editConfig(ctx, func(view View) map[string]any {
		return map[string]any{"bannedViewers": withEntries(view.BannedViewers, viewers)}
	})
}

func (s Store) Unban(ctx context.Context, viewers []BannedViewer) (Result, error) {
	return s.editConfig(ctx, func(view View) map[string]any {
		return map[string]any{"bannedViewers": withoutEntries(view.BannedViewers, viewers)}
	})
}

func (s Store) editConfig(ctx context.Context, edit func(View) map[string]any) (Result, error) {
	rows, err := s.backend.ListModulesForEditing(ctx, s.userID)
	if err != nil {
		return Result{}, err
	}
	view := rowView(rows)
	_, revision := services.ModuleEditState(services.ModuleRow(rows, moduleName))
	saved, err := s.backend.PatchModule(ctx, services.ModulePatch{
		UserID: s.userID, Name: moduleName, IsEnabled: view.Enabled, Partial: edit(view), ExpectedRev: &revision,
	})
	switch {
	case rpc.CodeOf(err) == rpc.CodeInvalid:
		return Result{Code: "list_full"}, nil
	case saved.Conflict:
		return Result{Code: "conflict"}, nil
	}
	return succeeded, err
}

func (r SongRules) detail() string {
	return "/artist=" + countText(r.MaxPerArtist) + "/minutes=" + countText(r.MaxMinutes) +
		"/refuseExplicit=" + strconv.FormatBool(r.RefuseExplicit) + "/refuseDuplicates=" + strconv.FormatBool(r.RefuseDuplicates)
}

func runEntries[T listEntry[T]](save func(Store, context.Context, []T) (Result, error)) func(context.Context, Store, actionForm) (outcome, error) {
	return func(ctx context.Context, store Store, form actionForm) (outcome, error) {
		entries, valid := parseEntries[T](form.Entries)
		if !valid {
			return settle(Result{Code: "invalid_selection"}, ""), nil
		}
		result, err := save(store, ctx, entries)
		return settle(result, strconv.Itoa(len(entries))), err
	}
}
