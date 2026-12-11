// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

const (
	issuer        = "https://id.twitch.tv/oauth2"
	authorizeURL  = issuer + "/authorize"
	tokenURL      = issuer + "/token"
	helixUsersURL = "https://api.twitch.tv/helix/users"
	helixTimeout  = 2500 * time.Millisecond
)

var (
	ErrClaims   = errors.New("id token claims rejected")
	ErrProtocol = errors.New("oauth protocol error")
)

type Client struct {
	ID          string
	Secret      string
	RedirectURI string
	ForceVerify bool
}

func RandomToken(bytes int) string {
	raw := make([]byte, bytes)
	_, _ = rand.Read(raw)
	return base64.RawURLEncoding.EncodeToString(raw)
}

func (c Client) AuthorizeURL(state, nonce string, scopes []string) string {
	query := url.Values{}
	query.Set("response_type", "code")
	query.Set("client_id", c.ID)
	query.Set("state", state)
	if len(scopes) > 0 {
		query.Set("scope", strings.Join(scopes, " "))
	}
	query.Set("redirect_uri", c.RedirectURI)
	query.Set("nonce", nonce)
	if c.ForceVerify {
		query.Set("force_verify", "true")
	}
	return authorizeURL + "?" + query.Encode()
}

type Claims struct {
	Sub   string `json:"sub"`
	Iss   string `json:"iss"`
	Nonce string `json:"nonce"`
	Exp   int64  `json:"exp"`
	Aud   any    `json:"aud"`
}

func (c Client) audienceIncludes(claims Claims) bool {
	switch aud := claims.Aud.(type) {
	case string:
		return aud == c.ID
	case []any:
		return slices.Contains(aud, any(c.ID))
	}
	return false
}

type Tokens struct {
	AccessToken  string
	RefreshToken string
	Scopes       []string
	Claims       Claims
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	Scope        any    `json:"scope"`
}

func scopesOf(raw any) []string {
	switch scope := raw.(type) {
	case string:
		return strings.Fields(scope)
	case []any:
		out := make([]string, 0, len(scope))
		for _, item := range scope {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out
	}
	return nil
}

func (r tokenResponse) claims() (Claims, error) {
	parts := strings.Split(r.IDToken, ".")
	if len(parts) != 3 {
		return Claims{}, ErrProtocol
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrProtocol
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, ErrProtocol
	}
	return claims, nil
}

type expectedNonce string

func (c Client) checkClaims(claims Claims, nonce expectedNonce, now time.Time) error {
	checks := []bool{
		claims.Iss == issuer,
		c.audienceIncludes(claims),
		claims.Sub != "",
		claims.Nonce == string(nonce),
		claims.Exp > now.Unix(),
	}
	if slices.Contains(checks, false) {
		return ErrClaims
	}
	return nil
}

func (c Client) Exchange(ctx context.Context, code, nonce string) (Tokens, error) {
	form := url.Values{
		"client_id": {c.ID}, "client_secret": {c.Secret}, "code": {code},
		"grant_type": {"authorization_code"}, "redirect_uri": {c.RedirectURI},
	}
	res, err := httpclient.Form(form).Post(ctx, tokenURL)
	if err != nil {
		return Tokens{}, err
	}
	if res.Failed() {
		return Tokens{}, ErrProtocol
	}
	body, err := res.JSON[tokenResponse]()
	if err != nil || body.AccessToken == "" {
		return Tokens{}, ErrProtocol
	}
	claims, err := body.claims()
	if err != nil {
		return Tokens{}, err
	}
	if err := c.checkClaims(claims, expectedNonce(nonce), time.Now()); err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: body.AccessToken, RefreshToken: body.RefreshToken, Scopes: scopesOf(body.Scope), Claims: claims}, nil
}

type Account struct {
	Login       string
	DisplayName string
	Email       string
}

func (c Client) ReadAccount(ctx context.Context, tokens Tokens) *Account {
	if c.ID == "" {
		return nil
	}
	res, err := httpclient.Token(tokens.AccessToken).Header("Client-Id", c.ID).Timeout(helixTimeout).Get(ctx, helixUsersURL)
	if err != nil || !res.Successful() {
		return nil
	}
	body, err := res.JSON[struct {
		Data []helixUser `json:"data"`
	}]()
	if err != nil || len(body.Data) == 0 {
		return nil
	}
	return body.Data[0].account()
}

type helixUser struct {
	Login       string `json:"login"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
}

func (u helixUser) account() *Account {
	if u.Login == "" {
		return nil
	}
	account := &Account{Login: strings.ToLower(u.Login), DisplayName: cmp.Or(u.DisplayName, u.Login)}
	if email := strings.TrimSpace(u.Email); strings.Contains(email, "@") {
		account.Email = email
	}
	return account
}
