// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package validate

import (
	"net"
	"net/url"
	"strings"
)

func FetchURL(raw string) error {
	if err := FetchTarget(raw); err != nil {
		return err
	}
	return FloorClean(raw)
}

// FetchTarget is FetchURL without the content floor, for a URL that already carries viewer text.
func FetchTarget(raw string) error {
	if len(raw) == 0 || len(raw) > MaxFetchURLLength {
		return ErrFetchURL
	}

	parsed := parsedAbsoluteHTTPS(raw)
	if parsed == nil {
		return ErrFetchURL
	}
	if err := FetchHostAllowed(parsed.Hostname()); err != nil {
		return err
	}
	if port := parsed.Port(); port != "" && port != "443" {
		return ErrFetchURL
	}
	return nil
}

func parsedAbsoluteHTTPS(raw string) *url.URL {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Opaque != "" {
		return nil
	}
	if parsed.Scheme != "https" || parsed.Host == "" {
		return nil
	}
	return parsed
}

// Gossip must re-run this before every dial: the denylist can change after save.
func FetchHostAllowed(host string) error {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	switch {
	case host == "":
		return ErrFetchHost
	case net.ParseIP(host) != nil:
		return ErrFetchHost
	case deniedHostName(host):
		return ErrFetchHost
	}
	return nil
}

func deniedHostName(host string) bool {
	return host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal")
}
