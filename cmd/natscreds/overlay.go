// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"ItsBagelBot/pkg/bus"

	"github.com/nats-io/jwt/v2"
	"github.com/nats-io/nkeys"
)

const gatewayAccount = "CONTROLS_GATEWAY_RPC"

var overlayUsage = errors.New("usage: natscreds overlay <test|refresh|bypass> <twitch-user-id> <overlay-id>")

func overlayID(raw string) uint64 {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || strconv.FormatUint(id, 10) != raw {
		return 0
	}
	return id
}

func runOverlay(args []string, store Doppler, out io.Writer) error {
	if len(args) != 4 || args[0] != "overlay" {
		return overlayUsage
	}
	action := bus.OverlayCommand(args[1])
	target := bus.OverlayTarget{UserID: overlayID(args[2]), OverlayID: overlayID(args[3])}
	if !action.Valid() || min(target.UserID, target.OverlayID) == 0 {
		return overlayUsage
	}
	url := os.Getenv("NATS_RPC_URL")
	if url == "" {
		return errors.New("NATS_RPC_URL is required")
	}
	session, err := overlaySession(store, target)
	if err != nil {
		return err
	}
	session.URL = url
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := session.Send(ctx, target, action); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Sent %s to connected overlay %d for Twitch user %d.\n", action, target.OverlayID, target.UserID)
	return err
}

func overlaySession(store Doppler, target bus.OverlayTarget) (bus.OverlaySession, error) {
	signer, err := existingSigner(store, secretRef{project: operatorProject, key: accountSeedName(gatewayAccount)}, "gateway")
	if err != nil {
		return bus.OverlaySession{}, err
	}
	defer signer.Wipe()
	user, err := nkeys.CreateUser()
	if err != nil {
		return bus.OverlaySession{}, err
	}
	defer user.Wipe()
	pub, err := user.PublicKey()
	if err != nil {
		return bus.OverlaySession{}, err
	}
	inbox := "_INBOX.overlaydev." + pub
	claims := jwt.NewUserClaims(pub)
	claims.Expires = time.Now().Add(time.Minute).Unix()
	claims.Pub.Allow.Add(target.Subject())
	claims.Sub.Allow.Add(inbox + ".>")
	token, err := claims.Encode(signer)
	if err != nil {
		return bus.OverlaySession{}, err
	}
	seed, err := user.Seed()
	return bus.OverlaySession{JWT: token, Seed: string(seed), Inbox: inbox}, err
}
