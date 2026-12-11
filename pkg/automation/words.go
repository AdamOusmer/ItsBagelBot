// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import "strings"

const maxPositional = 30

type Words []string

func (w Words) At(n int) string {
	if n > len(w) {
		return ""
	}
	return w[n-1]
}

func (w Words) From(n int) string {
	return w.Range(n, len(w))
}

func (w Words) Range(n, end int) string {
	if n > len(w) {
		return ""
	}
	if end > len(w) {
		end = len(w)
	}
	return strings.Join(w[n-1:end], " ")
}

func positionalIndex(name string) (int, bool) {
	if len(name) > 2 || strings.HasPrefix(name, "0") {
		return 0, false
	}
	n := 0
	for i := 0; i < len(name); i++ {
		if name[i] < '0' || name[i] > '9' {
			return 0, false
		}
		n = n*10 + int(name[i]-'0')
	}
	if n < 1 || n > maxPositional {
		return 0, false
	}
	return n, true
}
