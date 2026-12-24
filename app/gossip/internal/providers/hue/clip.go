// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/pkg/codec"
)

const clipRoot = "/route/clip/v2/resource/"

type clipProblem struct {
	Description string `json:"description"`
}

type clipReply[T any] struct {
	Errors []clipProblem `json:"errors"`
	Data   []T           `json:"data"`
}

// Every bridge call spends the one daily quota Hue gives our app.
func (p *api) route(ctx context.Context, req core.Request, out any) error {
	if err := p.daily.Enforce(ctx, p.limiter, true); err != nil {
		return err
	}
	req.NoRedirects = true
	return p.http.Do(ctx, req, out)
}

func (s session) clip(ctx context.Context, req core.Request, out any) error {
	if err := s.bridge.Acquire(ctx, 1); err != nil {
		return err
	}
	defer s.bridge.Release(1)
	req.Path = clipRoot + req.Path
	req.Headers = bearerHeader(s.bearer)
	req.Headers["hue-application-key"] = s.creds.AppKey
	req.DecodeError = decodeClipError
	err := s.api.route(ctx, req, out)
	var ue *core.UpstreamError
	if errors.As(err, &ue) && ue.Status == http.StatusUnauthorized {
		return errors.Join(err, s.api.cache.DelJSON(ctx, s.connection.tokenKey()))
	}
	return err
}

func decodeClipError(upstream *core.UpstreamError, body []byte) error {
	var reply clipReply[struct{}]
	if codec.Unmarshal(body, &reply) == nil && len(reply.Errors) > 0 {
		upstream.Message = reply.Errors[0].Description
	}
	return upstream
}

func readAll[T any](ctx context.Context, s session, resource string) ([]T, error) {
	var reply clipReply[T]
	if err := s.clip(ctx, core.Request{Method: http.MethodGet, Path: resource}, &reply); err != nil {
		return nil, err
	}
	return reply.Data, rejection(reply.Errors)
}

func (s session) put(ctx context.Context, resource string, body any) (offline bool, err error) {
	raw, err := codec.Marshal(body)
	if err != nil {
		return false, err
	}
	var reply clipReply[struct{}]
	if err := s.clip(ctx, core.Request{Method: http.MethodPut, Path: resource, Body: raw}, &reply); err != nil {
		return false, err
	}
	return mentionsOffline(reply.Errors), rejection(reply.Errors)
}

// The bridge also lists warnings here, such as "command (.dimming) may not have effect" on a light that is off.
func rejection(problems []clipProblem) error {
	for _, problem := range problems {
		if !strings.Contains(problem.Description, "may not have effect") {
			return &core.UpstreamError{Status: http.StatusBadRequest, Message: problem.Description}
		}
	}
	return nil
}

func mentionsOffline(problems []clipProblem) bool {
	for _, problem := range problems {
		if strings.Contains(problem.Description, "communication issues") {
			return true
		}
	}
	return false
}
