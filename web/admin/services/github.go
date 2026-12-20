// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json/v2"
	"encoding/pem"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"go.laravel.com/httpclient"
	"golang.org/x/sync/singleflight"
)

const (
	githubBase        = "https://api.github.com"
	githubTokenMargin = time.Minute
	githubJWTBackdate = 60
	githubJWTLifetime = 540
)

var githubHTTP = httpclient.BaseURL(githubBase).
	Accept("application/vnd.github+json").
	Header("X-GitHub-Api-Version", "2022-11-28")

type statusError struct {
	status  int
	message string
}

func (e *statusError) Error() string { return e.message }

func statusErrorf(status int, format string, args ...any) error {
	return &statusError{status: status, message: fmt.Sprintf(format, args...)}
}

type installationToken struct {
	mu      sync.Mutex
	value   string
	expires time.Time
	flight  singleflight.Group
}

var githubInstallation installationToken

func (t *installationToken) fresh() (string, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.value, time.Until(t.expires) > githubTokenMargin
}

func (t *installationToken) store(value string, expires time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.value, t.expires = value, expires
}

type mintedToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type jwtClaims struct {
	Iat int64  `json:"iat"`
	Exp int64  `json:"exp"`
	Iss string `json:"iss"`
}

func parseAppKey(text string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(text))
	if block == nil {
		return nil, errors.New("release GitHub App private key is not PEM")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("release GitHub App private key is not RSA")
	}
	return key, nil
}

func appJWT(app ReleaseApp, now time.Time) (string, error) {
	key, err := parseAppKey(app.PrivateKey)
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(jwtClaims{
		Iat: now.Unix() - githubJWTBackdate,
		Exp: now.Unix() + githubJWTLifetime,
		Iss: app.AppID,
	})
	if err != nil {
		return "", err
	}
	encode := base64.RawURLEncoding.EncodeToString
	signed := encode([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + encode(claims)
	digest := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return signed + "." + encode(signature), nil
}

func mintInstallationToken(ctx context.Context, app ReleaseApp) (string, error) {
	if slices.Contains([]string{app.AppID, app.InstallationID, app.PrivateKey}, "") {
		return "", statusErrorf(503, "release GitHub App credentials are not configured")
	}
	signed, err := appJWT(app, time.Now())
	if err != nil {
		return "", err
	}
	res, err := githubHTTP.Token(signed).Post(ctx, "/app/installations/"+app.InstallationID+"/access_tokens")
	if err != nil {
		return "", err
	}
	if !res.Successful() {
		return "", statusErrorf(res.Status, "mint installation token: %d", res.Status)
	}
	minted, err := res.JSON[mintedToken]()
	if err != nil {
		return "", err
	}
	githubInstallation.store(minted.Token, minted.ExpiresAt)
	return minted.Token, nil
}

func githubToken(ctx context.Context, app ReleaseApp) (string, error) {
	if value, ok := githubInstallation.fresh(); ok {
		return value, nil
	}
	value, err, _ := githubInstallation.flight.Do("mint", func() (any, error) {
		return mintInstallationToken(context.WithoutCancel(ctx), app)
	})
	if err != nil {
		return "", err
	}
	return value.(string), nil
}

type githubCall struct {
	Method string
	Path   string
	Body   any
}

var releaseRepoName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func (app ReleaseApp) workflows() ReleaseApp {
	if app.WorkflowRepo == "" {
		return app
	}
	app.Repo = app.WorkflowRepo
	if owner, name, ok := strings.Cut(app.WorkflowRepo, "/"); ok && strings.EqualFold(owner, app.Owner) {
		app.Repo = name
	}
	return app
}

func (app ReleaseApp) separateWorkflows() bool {
	return !strings.EqualFold(app.workflows().Repo, app.Repo)
}

func githubSend(ctx context.Context, app ReleaseApp, call githubCall) (*httpclient.Response, error) {
	if !releaseRepoName.MatchString(app.Repo) || strings.Trim(app.Repo, ".") == "" {
		return nil, statusErrorf(503, "release repository must be a repository under the configured owner")
	}
	token, err := githubToken(ctx, app)
	if err != nil {
		return nil, err
	}
	client := githubHTTP.Token(token)
	if call.Body != nil {
		client = client.JSON(call.Body)
	}
	res, err := client.Send(ctx, call.Method, "/repos/"+app.Owner+"/"+app.Repo+call.Path)
	if err != nil {
		return nil, err
	}
	if !res.Successful() {
		return nil, statusErrorf(res.Status, "GitHub %s %s: %d", call.Method, call.Path, res.Status)
	}
	return res, nil
}

func githubJSON[T any](ctx context.Context, app ReleaseApp, path string) (T, error) {
	var zero T
	res, err := githubSend(ctx, app, githubCall{Method: "GET", Path: path})
	if err != nil {
		return zero, err
	}
	return res.JSON[T]()
}

func githubMaybe[T any](ctx context.Context, app ReleaseApp, path string) (*T, error) {
	value, err := githubJSON[T](ctx, app, path)
	var refused *statusError
	if errors.As(err, &refused) && refused.status == 404 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func githubInto[T any](app ReleaseApp, dst *T, path string) func(context.Context) error {
	return func(ctx context.Context) (err error) {
		*dst, err = githubJSON[T](ctx, app, path)
		return err
	}
}

func githubMaybeInto[T any](app ReleaseApp, dst **T, path string) func(context.Context) error {
	return func(ctx context.Context) (err error) {
		*dst, err = githubMaybe[T](ctx, app, path)
		return err
	}
}
