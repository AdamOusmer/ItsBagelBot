// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"

	"ItsBagelBot/pkg/codec"
)

type OverlayCommand string

func (c OverlayCommand) Valid() bool {
	switch c {
	case "test", "refresh", "bypass":
		return true
	default:
		return false
	}
}

type OverlayTarget struct {
	UserID    uint64
	OverlayID uint64
}

func (t OverlayTarget) Subject() string {
	return fmt.Sprintf("dev.overlay.source.%d.%d", t.UserID, t.OverlayID)
}

type OverlaySession struct {
	URL   string
	JWT   string
	Seed  string
	Inbox string
}

func (s OverlaySession) Send(ctx context.Context, target OverlayTarget, command OverlayCommand) error {
	if min(target.UserID, target.OverlayID) == 0 || !command.Valid() {
		return errors.New("invalid overlay target or command")
	}
	opts := baseOptions(connectionIdentity{name: "overlay-developer", jwt: s.JWT, nkeySeed: s.Seed})
	opts = append(opts, nats.CustomInboxPrefix(s.Inbox), nats.RetryOnFailedConnect(false), nats.NoReconnect(), nats.Timeout(4*time.Second))
	nc, err := nats.Connect(s.URL, opts...)
	if err != nil {
		return err
	}
	defer nc.Close()
	body, err := codec.Marshal(struct {
		Command OverlayCommand `json:"command"`
	}{command})
	if err != nil {
		return err
	}
	reply, err := nc.RequestWithContext(ctx, target.Subject(), body)
	if err != nil {
		return err
	}
	var result struct {
		Sent bool `json:"sent"`
	}
	if err := codec.Unmarshal(reply.Data, &result); err != nil {
		return err
	}
	if !result.Sent {
		return errors.New("gateway declined overlay command")
	}
	return nil
}
