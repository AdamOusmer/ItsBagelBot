// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package custom

import (
	"errors"
	"fmt"
	"strings"

	"ItsBagelBot/pkg/codec"
)

// Dot-path indexing only: no JSONPath query language on broadcaster-controlled input.

// Must match the console and commands-service validation.
const maxPathDepth = 8

var errPathInvalid = errors.New("invalid json path")

func buildPath(segments []string) (codec.Path, error) {
	full := segments
	if len(full) > maxPathDepth {
		return nil, fmt.Errorf("%w: deeper than %d", errPathInvalid, maxPathDepth)
	}
	for _, seg := range full {
		if !validSegment(seg) {
			return nil, fmt.Errorf("%w: %q", errPathInvalid, seg)
		}
	}
	return codec.SegmentPath(full), nil
}

// Must match the segment grammar the console and commands service enforce.
func validSegment(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '_', c == '-':
		default:
			return false
		}
	}
	return true
}

func splitTokenPath(defID string) (name string, tail []string) {
	defID = strings.TrimSpace(defID)
	name, tailStr, _ := strings.Cut(defID, ".")
	name = strings.ToLower(name)
	if tailStr == "" {
		return name, nil
	}
	for _, seg := range strings.Split(tailStr, ".") {
		if seg != "" {
			tail = append(tail, seg)
		}
	}
	return name, tail
}

func extractValues(body []byte, path codec.Path) ([]string, error) {
	value, err := codec.ExtractScalar(body, path)
	if err != nil {
		return nil, err
	}
	return []string{value}, nil
}
