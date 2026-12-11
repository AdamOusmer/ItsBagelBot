// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"strconv"
)

type Concept string

const (
	ConceptUser           Concept = "user"
	ConceptTouser         Concept = "touser"
	ConceptArgs           Concept = "args"
	ConceptQuerystring    Concept = "querystring"
	ConceptChannel        Concept = "channel"
	ConceptTitle          Concept = "title"
	ConceptGame           Concept = "game"
	ConceptUptime         Concept = "uptime"
	ConceptChannelViewers Concept = "channel.viewers"
	ConceptFollowers      Concept = "followers"
	ConceptSubs           Concept = "subs"
	ConceptFollowage      Concept = "followage"
	ConceptAccountage     Concept = "accountage"
	ConceptRandom         Concept = "random"
	ConceptChoice         Concept = "choice"
	ConceptRandomViewer   Concept = "random.viewer"
	ConceptCount          Concept = "count"
	ConceptCounter        Concept = "counter"
	ConceptCountdown      Concept = "countdown"
	ConceptCountup        Concept = "countup"
	ConceptTime           Concept = "time"
	ConceptUrlfetch       Concept = "urlfetch"
	ConceptPoints         Concept = "points"
	ConceptPointsName     Concept = "points.name"
	ConceptIf             Concept = "if"
	ConceptMath           Concept = "math"
	ConceptRepeat         Concept = "repeat"
	ConceptChatters       Concept = "chatters"
	ConceptUserID         Concept = "user.id"
	ConceptUserLogin      Concept = "user.login"
)

var targets = map[Concept]string{
	ConceptUser:           "user",
	ConceptTouser:         "touser",
	ConceptArgs:           "args",
	ConceptQuerystring:    "querystring",
	ConceptChannel:        "channel",
	ConceptTitle:          "title",
	ConceptGame:           "game",
	ConceptUptime:         "uptime",
	ConceptChannelViewers: "channel.viewers",
	ConceptFollowers:      "followers",
	ConceptSubs:           "subs",
	ConceptFollowage:      "followage",
	ConceptAccountage:     "accountage",
	ConceptRandom:         "random",
	ConceptChoice:         "choice",
	ConceptRandomViewer:   "random.viewer",
	ConceptCount:          "count",
	ConceptCounter:        "counter",
	ConceptCountdown:      "countdown",
	ConceptCountup:        "countup",
	ConceptTime:           "time",
	ConceptUrlfetch:       "urlfetch",
	ConceptPoints:         "points",
	ConceptPointsName:     "points.name",
	ConceptIf:             "if",
	ConceptMath:           "math",
	ConceptRepeat:         "repeat",
	ConceptChatters:       "chatters",
	ConceptUserID:         "user.id",
	ConceptUserLogin:      "user.login",
}

func Emit(concept Concept, payload *string) (string, bool) {
	return intactSpan(targets[concept], payload)
}

const PositionalMax = 30

func isPositionalIndex(x int) bool {
	return x >= 1 && x <= PositionalMax
}

func Positional(n int, fallback *string) (string, bool) {
	if !isPositionalIndex(n) {
		return "", false
	}
	return spanWithOptionalFallback(spanRef{name: strconv.Itoa(n)}, fallback)
}

func slicedBoundInvalid(bound *int) bool {
	return bound != nil && !isPositionalIndex(*bound)
}

func Slice(n, m *int, fallback *string) (string, bool) {
	if n == nil && m == nil {
		return "", false
	}
	if slicedBoundInvalid(n) || slicedBoundInvalid(m) {
		return "", false
	}
	return spanWithOptionalFallback(spanRef{optionalIndex(n), new(optionalIndex(m))}, fallback)
}

func optionalIndex(x *int) string {
	if x == nil {
		return ""
	}
	return strconv.Itoa(*x)
}

func spanWithOptionalFallback(ref spanRef, fallback *string) (string, bool) {
	if fallback == nil {
		return intactSpan(ref.name, ref.payload)
	}
	return intactSpanWithFallback(ref.name, ref.payload, *fallback)
}
