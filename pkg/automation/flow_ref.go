// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

const NewFlowID = "new"

type FlowRef struct {
	Layer string   `json:"layer"`
	ID    string   `json:"id,omitempty"`
	Name  string   `json:"name,omitempty"`
	Alert AlertKey `json:"alert,omitempty"`
}

func flASCIIAlnum(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

func flURIUnreserved(c byte) bool {
	return flASCIIAlnum(c) || strings.IndexByte("-_.!~*'()", c) >= 0
}

func flEncodeURIComponent(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if flURIUnreserved(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		const hex = "0123456789ABCDEF"
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0xF])
	}
	return b.String()
}

func flDecodeURIComponent(s string) (string, bool) {
	decoded, err := url.PathUnescape(s)
	if err != nil || !utf8.ValidString(decoded) {
		return "", false
	}
	return decoded, true
}

func FlowRouteID(ref FlowRef) string {
	switch ref.Layer {
	case "automation":
		return "a-" + flEncodeURIComponent(ref.ID)
	case "command":
		return "c-" + flEncodeURIComponent(ref.Name)
	default:
		return "l-" + string(ref.Alert)
	}
}

func ParseFlowRouteID(routeID string) (FlowRef, bool) {
	tail := ""
	if len(routeID) >= 2 {
		tail = routeID[2:]
	}
	rest, ok := flDecodeURIComponent(tail)
	if !ok || rest == "" {
		return FlowRef{}, false
	}
	switch {
	case strings.HasPrefix(routeID, "a-"):
		return FlowRef{Layer: "automation", ID: rest}, true
	case strings.HasPrefix(routeID, "c-"):
		return FlowRef{Layer: "command", Name: rest}, true
	case strings.HasPrefix(routeID, "l-"):
		return flAlertRef(rest)
	}
	return FlowRef{}, false
}

func flAlertRef(name string) (FlowRef, bool) {
	if !slices.Contains(AlertKeys, AlertKey(name)) {
		return FlowRef{}, false
	}
	return FlowRef{Layer: "alert", Alert: AlertKey(name)}, true
}

func FlowKey(ref FlowRef) string {
	switch ref.Layer {
	case "automation":
		return "automation:" + ref.ID
	case "command":
		return "command:" + ref.Name
	default:
		return "alert:" + string(ref.Alert)
	}
}
