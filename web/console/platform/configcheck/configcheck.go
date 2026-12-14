// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package configcheck

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
)

type Key string

func parseHTTPS(name Key, value string) (*url.URL, error) {
	if value == "" {
		return nil, fmt.Errorf("%s is not set", name)
	}
	parsed, err := url.Parse(value)
	if err != nil || !parsed.IsAbs() {
		return nil, fmt.Errorf("%s must be an absolute URL", name)
	}
	if parsed.Scheme != "https" && parsed.Hostname() != "localhost" {
		return nil, fmt.Errorf("%s must use https", name)
	}
	return parsed, nil
}

func Origin(name Key, value string) (string, error) {
	parsed, err := parseHTTPS(name, value)
	if err != nil {
		return "", err
	}
	if originHasExtras(parsed) {
		return "", fmt.Errorf("%s must be an origin only, without path/query/hash", name)
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

func originHasExtras(parsed *url.URL) bool {
	if parsed.Path != "" && parsed.Path != "/" {
		return true
	}
	return parsed.RawQuery != "" || parsed.Fragment != ""
}

type CallbackRule struct {
	Name   Key
	Origin string
	Path   string
}

func Callback(value string, rule CallbackRule) error {
	parsed, err := parseHTTPS(rule.Name, value)
	if err != nil {
		return err
	}
	if got := parsed.Scheme + "://" + parsed.Host; rule.Origin != "" && got != rule.Origin {
		return fmt.Errorf("%s origin %s does not match %s", rule.Name, got, rule.Origin)
	}
	if parsed.Path != rule.Path {
		return fmt.Errorf("%s path %s does not match %s", rule.Name, parsed.Path, rule.Path)
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return errors.New(string(rule.Name) + " must not include query/hash")
	}
	return nil
}

func PositiveInt(name Key, value string) error {
	if value == "" {
		return nil
	}
	if parsed, err := strconv.ParseInt(value, 10, 64); err != nil || parsed < 1 {
		return fmt.Errorf("%s must be a positive integer", name)
	}
	return nil
}
