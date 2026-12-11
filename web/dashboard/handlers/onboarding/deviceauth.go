// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/services"
)

const (
	desktopClientID = "itsbagelbot-desktop"
	minPort         = 1024
	maxPort         = 65535
	stateMax        = 512
	deviceNameMax   = 64
	loopbackHost    = "127.0.0.1"
	callbackPath    = "/callback"
)

var (
	platforms        = []string{"macos", "windows", "linux"}
	codeChallengeRE  = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	codeVerifierRE   = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)
	codeRE           = regexp.MustCompile(`^[A-Za-z0-9_-]{1,512}$`)
	refreshTokenRE   = regexp.MustCompile(`^bbr_[A-Za-z0-9_-]{1,512}$`)
	unsafeNameChars  = regexp.MustCompile(`[\p{Cc}\p{Cf}]`)
	loopbackRuleList = []func(*url.URL) bool{
		func(u *url.URL) bool { return u.Scheme == "http" },
		func(u *url.URL) bool { return u.User.Username() == "" },
		func(u *url.URL) bool { _, set := u.User.Password(); return !set },
		func(u *url.URL) bool { return u.Hostname() == loopbackHost },
		func(u *url.URL) bool { return u.EscapedPath() == callbackPath },
		func(u *url.URL) bool { return u.RawQuery == "" },
		func(u *url.URL) bool { return u.Fragment == "" && u.RawFragment == "" },
	}
)

func portOf(u *url.URL) (int, error) {
	if u.Port() == "" {
		return 80, nil
	}
	return strconv.Atoi(u.Port())
}

func loopbackShape(u *url.URL) bool {
	return !slices.ContainsFunc(loopbackRuleList, func(rule func(*url.URL) bool) bool { return !rule(u) })
}

type redirectURI string

func validRedirectURI(value redirectURI) bool {
	u, err := url.Parse(string(value))
	if err != nil || !loopbackShape(u) {
		return false
	}
	port, err := portOf(u)
	return err == nil && port >= minPort && port <= maxPort
}

func validState(params url.Values) bool {
	value := params.Get("state")
	return value != "" && importer.UTF16Len(value) <= stateMax
}

func validCodeChallenge(params url.Values) bool {
	return params.Get("code_challenge_method") == "S256" && codeChallengeRE.MatchString(params.Get("code_challenge"))
}

func sanitizeDeviceName(params url.Values) string {
	cleaned := strings.TrimSpace(unsafeNameChars.ReplaceAllString(params.Get("device_name"), ""))
	runes := []rune(cleaned)
	return string(runes[:min(len(runes), deviceNameMax)])
}

type authorizeRequest struct {
	ClientID      string `json:"clientId"`
	RedirectURI   string `json:"redirectUri"`
	CodeChallenge string `json:"codeChallenge"`
	State         string `json:"state"`
	DeviceName    string `json:"deviceName"`
	Platform      string `json:"platform"`
}

type authorizeParse struct {
	request     authorizeRequest
	ok          bool
	fatal       bool
	redirectURI redirectURI
	state       string
}

func parseAuthorizeParams(params url.Values) authorizeParse {
	redirect := redirectURI(params.Get("redirect_uri"))
	if params.Get("client_id") != desktopClientID || !validRedirectURI(redirect) {
		return authorizeParse{fatal: true}
	}
	state := params.Get("state")
	refused := authorizeParse{redirectURI: redirect, state: state}
	if !validState(params) || params.Get("response_type") != "code" {
		return refused
	}
	if !validCodeChallenge(params) {
		return refused
	}
	if !slices.Contains(platforms, params.Get("platform")) {
		return refused
	}
	return authorizeParse{ok: true, request: authorizeRequest{
		ClientID: desktopClientID, RedirectURI: string(redirect), CodeChallenge: params.Get("code_challenge"), State: state,
		DeviceName: sanitizeDeviceName(params), Platform: params.Get("platform"),
	}}
}

type tokenRequest struct {
	refreshToken string
	code         string
	codeVerifier string
	redirectURI  string
}

func (t tokenRequest) isCodeGrant() bool { return t.refreshToken == "" }

func (t tokenRequest) rateKey() string {
	if t.isCodeGrant() {
		return t.code
	}
	return t.refreshToken
}

func parseCodeGrant(form url.Values) (tokenRequest, services.OAuthError) {
	request := tokenRequest{code: form.Get("code"), codeVerifier: form.Get("code_verifier"), redirectURI: form.Get("redirect_uri")}
	credentialsShaped := codeRE.MatchString(request.code) && codeVerifierRE.MatchString(request.codeVerifier)
	if !credentialsShaped || !validRedirectURI(redirectURI(request.redirectURI)) {
		return tokenRequest{}, services.OAuthInvalidRequest
	}
	return request, ""
}

func parseTokenRequest(form url.Values) (tokenRequest, services.OAuthError) {
	if form.Get("client_id") != desktopClientID {
		return tokenRequest{}, services.OAuthInvalidClient
	}
	switch form.Get("grant_type") {
	case "authorization_code":
		return parseCodeGrant(form)
	case "refresh_token":
		if !refreshTokenRE.MatchString(form.Get("refresh_token")) {
			return tokenRequest{}, services.OAuthInvalidRequest
		}
		return tokenRequest{refreshToken: form.Get("refresh_token")}, ""
	}
	return tokenRequest{}, services.OAuthUnsupportedGrant
}

func formEscape(value string) string {
	var out strings.Builder
	for _, b := range []byte(value) {
		switch {
		case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9', b == '*', b == '-', b == '.', b == '_':
			out.WriteByte(b)
		case b == ' ':
			out.WriteByte('+')
		default:
			out.WriteString("%" + strings.ToUpper(strconv.FormatInt(int64(b)+0x100, 16)[1:]))
		}
	}
	return out.String()
}

func callbackURL(redirect redirectURI, pairs ...string) string {
	u, err := url.Parse(string(redirect))
	if err != nil {
		return string(redirect)
	}
	parts := make([]string, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, formEscape(pairs[i])+"="+formEscape(pairs[i+1]))
	}
	u.RawQuery = strings.Join(parts, "&")
	return u.String()
}
