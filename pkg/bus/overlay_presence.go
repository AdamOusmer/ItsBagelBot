// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

const (
	overlayPresenceRoot  = "overlays.session.presence."
	overlayPresenceReply = "overlays.session.presence.reply."
	overlayPresenceWait  = 500 * time.Millisecond
)

// Replies must stay under overlays.session: the gateway NATS role cannot publish to _INBOX.
type OverlayPresence struct {
	nc *nats.Conn
}

func NewOverlayPresence(nc *nats.Conn) OverlayPresence { return OverlayPresence{nc: nc} }

func (p OverlayPresence) TTSConnected(ctx context.Context, userID string) (bool, error) {
	reply := overlayPresenceReply + strings.TrimPrefix(nats.NewInbox(), nats.InboxPrefix)
	sub, err := p.nc.SubscribeSync(reply)
	if err != nil {
		return false, err
	}
	defer func() { _ = sub.Unsubscribe() }()
	if err := p.nc.PublishRequest(overlayPresenceRoot+userID, reply, nil); err != nil {
		return false, err
	}
	wait, cancel := context.WithTimeout(ctx, overlayPresenceWait)
	defer cancel()
	_, err = sub.NextMsgWithContext(wait)
	if unanswered(err) && ctx.Err() == nil {
		return false, nil
	}
	return err == nil, err
}

func unanswered(err error) bool {
	return errors.Is(err, nats.ErrNoResponders) || errors.Is(err, context.DeadlineExceeded)
}
