// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import "strings"

func ErrDiag(itemIndex int, code, message string) Diagnostic {
	return Diagnostic{Severity: SeverityError, ItemIndex: itemIndex, Code: code, Message: message}
}

func WarnDiag(itemIndex int, code, message string) Diagnostic {
	return Diagnostic{Severity: SeverityWarn, ItemIndex: itemIndex, Code: code, Message: message}
}

type failedKey struct {
	collection string
	index      int
}

type FailedItems struct {
	set map[failedKey]struct{}
}

var failedPrefixes = []struct{ prefix, collection string }{
	{"command", "commands"},
	{"timer", "timers"},
	{"trigger", "triggers"},
	{"quote", "quotes"},
}

func failedCollection(code string) (string, bool) {
	for _, p := range failedPrefixes {
		if strings.HasPrefix(code, p.prefix) {
			return p.collection, true
		}
	}
	return "", false
}

func NewFailedItems(diags []Diagnostic) *FailedItems {
	f := &FailedItems{set: map[failedKey]struct{}{}}
	for _, d := range diags {
		if d.Severity != SeverityError || d.ItemIndex < 0 {
			continue
		}
		if collection, ok := failedCollection(d.Code); ok {
			f.set[failedKey{collection, d.ItemIndex}] = struct{}{}
		}
	}
	return f
}

func (f *FailedItems) Has(collection string, idx int) bool {
	_, hit := f.set[failedKey{collection, idx}]
	return hit
}
