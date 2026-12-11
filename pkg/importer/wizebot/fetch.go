// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package wizebot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"ItsBagelBot/pkg/importer"
	"ItsBagelBot/pkg/monitor"
)

const (
	sessionCookieName = "wizebot_network"
	browserUA         = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36"
)

var (
	siteURL      = func(handle string) string { return "https://" + handle + ".streaming.lv" }
	fetchTimeout = 10 * time.Second

	// Interpolated into a host: no dots, slashes or escapes, so it cannot reach another origin.
	handleShape = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,24}$`)
	listTokenRe = regexp.MustCompile(`commands_list\.php\?t=([0-9a-f]{64})`)

	noRedirects = &http.Client{
		Transport:     monitor.ExternalTransport(nil),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
)

type session struct {
	base   string
	handle string
	cookie string
}

type call struct {
	method  string
	url     string
	label   string
	body    string
	headers map[string]string
}

type reply struct {
	status int
	header http.Header
	text   string
}

func Fetch(ctx context.Context, credential string) ([]byte, error) {
	login, err := normalizeHandle(credential)
	if err != nil {
		return nil, err
	}
	s := &session{base: siteURL(login), handle: login}
	if s.cookie, err = s.openSession(ctx); err != nil {
		return nil, err
	}
	token, err := s.listToken(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.readList(ctx, token)
	if err != nil {
		return nil, err
	}
	return []byte(list), nil
}

func normalizeHandle(raw string) (string, error) {
	login := importer.LowerJS(importer.TrimJS(raw))
	if login == "" {
		return "", errors.New("wizebot: a channel name is required (the subdomain of your streaming website)")
	}
	if !handleShape.MatchString(login) {
		return "", fmt.Errorf(
			"wizebot: %s is not a Wizebot channel name (letters, digits and dashes, 25 characters at most)", importer.Quote(raw))
	}
	return login, nil
}

func (s *session) openSession(ctx context.Context) (string, error) {
	res, err := send(ctx, call{
		method:  http.MethodGet,
		url:     s.base + "/",
		label:   "opening the streaming website",
		headers: map[string]string{"User-Agent": browserUA, "Accept": "text/html"},
	})
	if err != nil {
		return "", err
	}
	if res.status >= 300 && res.status <= 399 {
		return "", fmt.Errorf("wizebot: no Wizebot streaming website is enabled for %s", importer.Quote(s.handle))
	}
	if err := requireStatus(res.status, "opening the streaming website"); err != nil {
		return "", err
	}
	cookie := sessionCookie(res.header)
	if cookie == "" {
		return "", fmt.Errorf("wizebot: the streaming website for %s did not start a session", importer.Quote(s.handle))
	}
	return cookie, nil
}

func (s *session) listToken(ctx context.Context) (string, error) {
	res, err := send(ctx, call{
		method: http.MethodPost,
		url:    s.base + "/ajax.php",
		label:  "reading the command table",
		body:   "p=commands",
		headers: map[string]string{
			"User-Agent":       browserUA,
			"Cookie":           s.cookie,
			"X-Requested-With": "XMLHttpRequest",
			"Content-Type":     "application/x-www-form-urlencoded",
		},
	})
	if err != nil {
		return "", err
	}
	if err := requireStatus(res.status, "reading the command table"); err != nil {
		return "", err
	}
	m := listTokenRe.FindStringSubmatch(res.text)
	if m == nil {
		return "", fmt.Errorf("wizebot: the streaming website for %s did not expose a command list", importer.Quote(s.handle))
	}
	return m[1], nil
}

func (s *session) readList(ctx context.Context, token string) (string, error) {
	res, err := send(ctx, call{
		method: http.MethodGet,
		url:    s.base + "/ajax/list/commands_list.php?t=" + token,
		label:  "downloading the command list",
		headers: map[string]string{
			"User-Agent": browserUA,
			"Cookie":     s.cookie,
			"Accept":     "application/json, text/plain",
		},
	})
	if err != nil {
		return "", err
	}
	if err := requireStatus(res.status, "downloading the command list"); err != nil {
		return "", err
	}
	if importer.TrimJS(res.text) == "" {
		return "", fmt.Errorf(
			"wizebot: the command list for %s came back empty (the streaming website did not accept the session)",
			importer.Quote(s.handle))
	}
	return res.text, nil
}

func requireStatus(status int, label string) error {
	if status == http.StatusOK {
		return nil
	}
	return fmt.Errorf("wizebot: %s returned %d", label, status)
}

func sessionCookie(header http.Header) string {
	for _, line := range header.Values("Set-Cookie") {
		pair, _, _ := strings.Cut(line, ";")
		if pair = importer.TrimJS(pair); strings.HasPrefix(pair, sessionCookieName+"=") {
			return pair
		}
	}
	return ""
}

func send(ctx context.Context, c call) (reply, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, c.method, c.url, strings.NewReader(c.body))
	if err != nil {
		return reply{}, transportError(c.label, err)
	}
	for name, value := range c.headers {
		req.Header.Set(name, value)
	}
	res, err := noRedirects.Do(req)
	if err != nil {
		return reply{}, transportError(c.label, err)
	}
	defer res.Body.Close()
	text, err := importer.ReadCappedText(res.Body, importer.MaxResponseBodyBytes)
	if err != nil {
		return reply{}, transportError(c.label, err)
	}
	return reply{status: res.StatusCode, header: res.Header, text: text}, nil
}

func transportError(label string, err error) error {
	var capped *importer.CappedBodyError
	if errors.As(err, &capped) {
		return fmt.Errorf("wizebot: %s: the response exceeds %d bytes", label, capped.Cap)
	}
	return fmt.Errorf("wizebot: %s: %s", label, importer.ReasonOf(err))
}
