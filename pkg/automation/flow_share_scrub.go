// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"math"
	"regexp"

	"ItsBagelBot/pkg/tmpl"
)

type ScrubKind string

const (
	ScrubURLCredentials ScrubKind = "url_credentials"
	ScrubKnownToken     ScrubKind = "known_token"
	ScrubJWT            ScrubKind = "jwt"
	ScrubHighEntropy    ScrubKind = "high_entropy"
)

type ScrubbedText struct {
	Text  string
	Kinds []ScrubKind
}

var (
	fsURLPattern  = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^\s"'<>]+`)
	fsUserinfo    = regexp.MustCompile(`(?i)^([a-z][a-z0-9+.-]*://)([^/?#]*)@`)
	fsURLParam    = regexp.MustCompile(`([?&#])([^=&#?]+)=([^&#]*)`)
	fsSecretParam = regexp.MustCompile(`(?i)(^|[_-])(token|secret|password|passwd|pwd|auth|authorization|apikey|key|signature|sig|credentials?|session)$`)
)

var fsKnownTokens = []*regexp.Regexp{
	regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}`),
	regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`),
	regexp.MustCompile(`\b(?:sk|rk)_(?:live|test)_[A-Za-z0-9]{16,}`),
	regexp.MustCompile(`\bxox[abeoprs]-[A-Za-z0-9-]{10,}`),
	regexp.MustCompile(`\bxapp-[A-Za-z0-9-]{10,}`),
	regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`),
	regexp.MustCompile(`\bAIza[A-Za-z0-9_-]{35}`),
	regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`),
	regexp.MustCompile(`\bnpm_[A-Za-z0-9]{30,}`),
	regexp.MustCompile(`\boauth:[A-Za-z0-9]{20,}`),
}

var fsBearerToken = regexp.MustCompile(`(?i)\bBearer +[A-Za-z0-9._~+/=-]{16,}`)
var fsHasDigit = regexp.MustCompile(`[0-9]`)
var fsJWT = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]*`)

var fsLongRun = regexp.MustCompile(`[A-Za-z0-9+=_-]{24,}`)
var fsRunSeparators = regexp.MustCompile(`[_-]`)

const (
	fsMinSegment       = 24
	fsMinDigitSwitches = 4
	fsMinBitsPerChar   = 3
)

type fsQueryParam struct{ Name, Value string }

func fsIsSecretParam(p fsQueryParam) bool {
	if p.Value == "" || tmpl.HasBrace(p.Value) {
		return false
	}
	return fsSecretParam.MatchString(p.Name)
}

func fsBitsPerChar(chars []rune) float64 {
	counts := map[rune]int{}
	for _, c := range chars {
		counts[c]++
	}
	n := float64(len(chars))
	bits := 0.0
	for _, count := range counts {
		p := float64(count) / n
		bits -= p * math.Log2(p)
	}
	return bits
}

func fsDigitSwitches(chars []rune) int {
	switches := 0
	for i := 1; i < len(chars); i++ {
		if fsIsDigitRune(chars[i]) != fsIsDigitRune(chars[i-1]) {
			switches++
		}
	}
	return switches
}

func fsIsDigitRune(r rune) bool { return r >= '0' && r <= '9' }

func fsLooksRandom(segments []string) bool {
	for _, segment := range segments {
		chars := []rune(segment)
		if len(chars) < fsMinSegment {
			continue
		}
		if fsDigitSwitches(chars) >= fsMinDigitSwitches && fsBitsPerChar(chars) >= fsMinBitsPerChar {
			return true
		}
	}
	return false
}

func fsScrubURLs(text string) (string, bool) {
	found := false
	out := fsURLPattern.ReplaceAllStringFunc(text, func(url string) string {
		clean := fsUserinfo.ReplaceAllStringFunc(url, func(m string) string {
			sub := fsUserinfo.FindStringSubmatch(m)
			scheme, info := sub[1], sub[2]
			if tmpl.HasBrace(info) {
				return m
			}
			found = true
			return scheme
		})
		return fsURLParam.ReplaceAllStringFunc(clean, func(m string) string {
			sub := fsURLParam.FindStringSubmatch(m)
			mark, name, value := sub[1], sub[2], sub[3]
			if !fsIsSecretParam(fsQueryParam{Name: name, Value: value}) {
				return m
			}
			found = true
			return mark + name + "="
		})
	})
	return out, found
}

func fsRemover(pattern *regexp.Regexp, drop func(string) bool) func(string) (string, bool) {
	return func(text string) (string, bool) {
		found := false
		out := pattern.ReplaceAllStringFunc(text, func(m string) string {
			if drop != nil && !drop(m) {
				return m
			}
			found = true
			return ""
		})
		return out, found
	}
}

var (
	fsRemoveJWT        = fsRemover(fsJWT, nil)
	fsRemoveBearer     = fsRemover(fsBearerToken, fsHasDigit.MatchString)
	fsRemoveRandomRuns = fsRemover(fsLongRun, func(run string) bool {
		return fsLooksRandom(fsRunSeparators.Split(run, -1))
	})
	fsRemoveKnownTokens = fsRemovers(fsKnownTokens)
)

func fsRemovers(patterns []*regexp.Regexp) []func(string) (string, bool) {
	removers := make([]func(string) (string, bool), len(patterns))
	for i, p := range patterns {
		removers[i] = fsRemover(p, nil)
	}
	return removers
}

func fsAddKind(kinds []ScrubKind, seen map[ScrubKind]bool, kind ScrubKind) []ScrubKind {
	if seen[kind] {
		return kinds
	}
	seen[kind] = true
	return append(kinds, kind)
}

func ScrubSecrets(input string) ScrubbedText {
	text, hit := fsScrubURLs(input)
	var kinds []ScrubKind
	seen := map[ScrubKind]bool{}
	if hit {
		kinds = fsAddKind(kinds, seen, ScrubURLCredentials)
	}
	for _, remove := range fsRemoveKnownTokens {
		var found bool
		text, found = remove(text)
		if found {
			kinds = fsAddKind(kinds, seen, ScrubKnownToken)
		}
	}
	var bearerFound bool
	text, bearerFound = fsRemoveBearer(text)
	if bearerFound {
		kinds = fsAddKind(kinds, seen, ScrubKnownToken)
	}
	var jwtFound bool
	text, jwtFound = fsRemoveJWT(text)
	if jwtFound {
		kinds = fsAddKind(kinds, seen, ScrubJWT)
	}
	var entropyFound bool
	text, entropyFound = fsRemoveRandomRuns(text)
	if entropyFound {
		kinds = fsAddKind(kinds, seen, ScrubHighEntropy)
	}
	return ScrubbedText{Text: text, Kinds: kinds}
}
