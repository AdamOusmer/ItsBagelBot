// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
)

const (
	ReadTimeout  = 2 * time.Second
	WriteTimeout = 5 * time.Second
)

type Code = domainrpc.Code

const (
	CodeNone        = domainrpc.CodeOK
	CodeInvalid     = domainrpc.CodeInvalid
	CodeNotFound    = domainrpc.CodeNotFound
	CodeForbidden   = domainrpc.CodeForbidden
	CodeConflict    = domainrpc.CodeConflict
	CodeUnavailable = domainrpc.CodeUnavailable
	CodeInternal    = domainrpc.CodeInternal
)

var legacyInvalidText = []string{"invalid user_id", "bad request"}

var clientStatus = map[Code]int{
	CodeInvalid:   http.StatusBadRequest,
	CodeForbidden: http.StatusForbidden,
	CodeNotFound:  http.StatusNotFound,
	CodeConflict:  http.StatusConflict,
}

type Error struct {
	Message string
	Code    Code
}

func (e *Error) Error() string { return e.Message }

func codeOf(code, message string) Code {
	code = strings.TrimSpace(code)
	if index := slices.IndexFunc(domainrpc.Codes(), func(known Code) bool { return string(known) == code }); index >= 0 {
		return domainrpc.Codes()[index]
	}
	if legacyInvalid(message) {
		return CodeInvalid
	}
	return CodeNone
}

func legacyInvalid(message string) bool {
	return slices.ContainsFunc(legacyInvalidText, func(text string) bool { return strings.Contains(message, text) })
}

func CodeOf(err error) Code {
	var refusal *Error
	if errors.As(err, &refusal) {
		return refusal.Code
	}
	return CodeNone
}

func ClientStatus(err error) int {
	if status, ok := clientStatus[CodeOf(err)]; ok {
		return status
	}
	return http.StatusBadGateway
}

type Client struct {
	nc *nats.Conn
}

func NewClient(nc *nats.Conn) *Client {
	return &Client{nc: nc}
}

func (c *Client) Ready() bool {
	return c.nc.Status() == nats.CONNECTED
}

func (c *Client) Publish(ctx context.Context, subject string, payload []byte) error {
	return bus.PublishCore(ctx, c.nc, subject, payload)
}

func (c *Client) Invalidations(prefix string) *bus.Invalidations {
	return bus.NewInvalidations(c.nc, prefix, nil)
}

func Refusal(message string, code Code) *Error {
	return &Error{Message: message, Code: codeOf(string(code), message)}
}

func asRefusal(err error) error {
	var reply bus.RPCReplyError
	if errors.As(err, &reply) {
		return Refusal(reply.Message, reply.Code)
	}
	return err
}

func bodyOrEmpty(payload any) any {
	if payload == nil {
		return struct{}{}
	}
	return payload
}

type Call struct {
	Subject string
	Body    any
	Timeout time.Duration
}

func Request[T any](ctx context.Context, c *Client, call Call) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, call.Timeout)
	defer cancel()
	reply, err := bus.RequestJSON[T](ctx, c.nc, call.Subject, bodyOrEmpty(call.Body))
	return reply, asRefusal(err)
}

func Reply[T any](ctx context.Context, c *Client, call Call) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, call.Timeout)
	defer cancel()
	var reply T
	err := bus.RequestInto(ctx, c.nc, bus.RPCRequest{Subject: call.Subject, Body: bodyOrEmpty(call.Body), DecodeErrorReply: true}, &reply)
	return reply, err
}

func (c *Client) PublishJSON(ctx context.Context, subject string, payload any, flush bool) error {
	body, err := codec.Marshal(payload)
	if err != nil {
		return err
	}
	if flush {
		return bus.PublishCoreFlushed(ctx, c.nc, subject, body)
	}
	return bus.PublishCore(ctx, c.nc, subject, body)
}
