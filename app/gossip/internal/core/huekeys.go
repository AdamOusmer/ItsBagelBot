// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package core

import (
	"context"

	huerpc "ItsBagelBot/internal/domain/rpc/hue"

	"github.com/nats-io/nats.go"
)

type HueCredentials struct {
	RefreshToken string
	AppKey       string
}

type HueKeyClient struct {
	get    *KeyClient[huerpc.ConnectionGetRequest, huerpc.ConnectionGetReply]
	rotate *KeyClient[huerpc.ConnectionRotateRequest, huerpc.ConnectionMutateReply]
	dead   *KeyClient[huerpc.ConnectionDeadRequest, huerpc.ConnectionMutateReply]
}

func NewHueKeyClient(nc *nats.Conn, prefix string) *HueKeyClient {
	refusal := func(r huerpc.ConnectionMutateReply) string { return r.Error }
	return &HueKeyClient{
		get: newKeyClient[huerpc.ConnectionGetRequest](keyClientConfig[huerpc.ConnectionGetReply]{
			NC: nc, Subject: prefix + ".get", Label: "hue key get",
			ReplyErr: func(r huerpc.ConnectionGetReply) string { return r.Error },
		}),
		rotate: newKeyClient[huerpc.ConnectionRotateRequest](keyClientConfig[huerpc.ConnectionMutateReply]{
			NC: nc, Subject: prefix + ".rotate", Label: "hue key rotate", ReplyErr: refusal,
		}),
		dead: newKeyClient[huerpc.ConnectionDeadRequest](keyClientConfig[huerpc.ConnectionMutateReply]{
			NC: nc, Subject: prefix + ".dead", Label: "hue key dead", ReplyErr: refusal,
		}),
	}
}

func (c *HueKeyClient) Credentials(ctx context.Context, broadcasterID string) (HueCredentials, error) {
	reply, err := c.get.Call(ctx, huerpc.ConnectionGetRequest{UserID: broadcasterID})
	if err != nil {
		return HueCredentials{}, err
	}
	return HueCredentials{RefreshToken: reply.RefreshToken, AppKey: reply.AppKey}, nil
}

func (c *HueKeyClient) Rotate(ctx context.Context, broadcasterID, prevToken, newToken string) error {
	_, err := c.rotate.Call(ctx, huerpc.ConnectionRotateRequest{UserID: broadcasterID, PrevToken: prevToken, NewToken: newToken})
	return err
}

func (c *HueKeyClient) MarkDead(ctx context.Context, broadcasterID, token string) error {
	_, err := c.dead.Call(ctx, huerpc.ConnectionDeadRequest{UserID: broadcasterID, Token: token})
	return err
}
