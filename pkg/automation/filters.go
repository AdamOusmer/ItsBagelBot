// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
)

func FiltersPass(kind domain.EventKind, filters map[string]string, event map[string]string) bool {
	for key, want := range filters {
		if !filterMatches(kind, key, event[key], want) {
			return false
		}
	}
	return true
}

func firstFilterMiss(kind domain.EventKind, filters map[string]string, event map[string]string, authored []string) (string, bool) {
	rank := func(key string) int {
		if i := slices.Index(authored, key); i >= 0 {
			return i
		}
		return len(authored)
	}
	keys := slices.Sorted(maps.Keys(filters))
	slices.SortStableFunc(keys, func(a, b string) int { return cmp.Compare(rank(a), rank(b)) })
	for _, key := range keys {
		if !filterMatches(kind, key, event[key], filters[key]) {
			return key, true
		}
	}
	return "", false
}

func authoredFilterKeys(params codec.RawMessage) []string {
	var keys []string
	_ = codec.ExtractEach(params, func(key, _ []byte, _ codec.Kind) error {
		keys = append(keys, string(key))
		return nil
	}, codec.Path{"filters"})
	return keys
}

func filterMatches(kind domain.EventKind, key, got, want string) bool {
	i := slices.IndexFunc(kind.Fields, func(f domain.EventField) bool { return f.Name == key })
	return i >= 0 && filterPasses(kind.Fields[i].Numeric, got, want)
}

func filterPasses(numeric bool, got, want string) bool {
	if !numeric {
		return strings.EqualFold(got, want)
	}
	have, errGot := strconv.ParseInt(got, 10, 64)
	min, errWant := strconv.ParseInt(want, 10, 64)
	return errGot == nil && errWant == nil && have >= min
}
