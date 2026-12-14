// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"ItsBagelBot/app/db/transactions/mail"
	"ItsBagelBot/app/db/transactions/web"
	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/monitor"
)

type GiftNotifier struct {
	nc             *nats.Conn
	sendSubject    string
	emailSubject   string
	userGetSubject string
	mailer         *mail.Mailer
	log            *zap.Logger
}

type GiftNotifierConfig struct {
	SendSubject    string
	EmailSubject   string
	UserGetSubject string
	Mailer         *mail.Mailer
}

func NewGiftNotifier(w bus.RPCWiring, cfg GiftNotifierConfig) *GiftNotifier {
	return &GiftNotifier{
		nc:             w.NC,
		sendSubject:    cfg.SendSubject,
		emailSubject:   cfg.EmailSubject,
		userGetSubject: cfg.UserGetSubject,
		mailer:         cfg.Mailer,
		log:            w.Log,
	}
}

func (g *GiftNotifier) senderLogin(ctx context.Context, notice web.GiftNotice) string {
	req := usersrpc.AdminRequest{UserID: strconv.FormatUint(notice.GiftedByID, 10)}
	reply, err := bus.RequestJSONTimeout[usersrpc.AdminReply](ctx, g.nc, g.userGetSubject, req, 2*time.Second)
	if err != nil || reply.User == nil {
		return ""
	}
	if reply.User.ID != notice.GiftedByID {
		return ""
	}
	return reply.User.Username
}

func (g *GiftNotifier) Notify(ctx context.Context, notice web.GiftNotice) error {

	notice.GiftedByLogin = g.senderLogin(ctx, notice)
	if g.mailer == nil {
		return g.sendNotification(ctx, notice)
	}
	var wg sync.WaitGroup
	var emailErr error
	mailCtx := monitor.Concurrent(ctx)
	wg.Go(func() { emailErr = g.sendEmail(mailCtx, notice) })
	notificationErr := g.sendNotification(ctx, notice)
	wg.Wait()
	return errors.Join(notificationErr, emailErr)
}

func (g *GiftNotifier) sendNotification(ctx context.Context, notice web.GiftNotice) error {

	body := "You have been gifted ItsBagelBot Premium"
	if notice.GiftedByLogin != "" {
		body = fmt.Sprintf("%s gifted you ItsBagelBot Premium", notice.GiftedByLogin)
	}
	body += " — the priority lane and premium perks are active on your account now."

	reply, err := bus.RequestJSONTimeout[notificationsrpc.SendReply](ctx, g.nc, g.sendSubject,
		notificationsrpc.SendRequest{
			Scope:        "direct",
			TargetUserID: strconv.FormatUint(notice.RecipientID, 10),
			Title:        "You received Premium",
			Body:         body,
			Level:        "success",
			ActorID:      strconv.FormatUint(notice.GiftedByID, 10),
			ActorLogin:   notice.GiftedByLogin,
			RequestID:    "tebex-gift-" + notice.WebhookID,
		}, 5*time.Second)
	if err != nil || reply.Error != "" {
		return errors.New("direct gift notification failed")
	}
	return nil
}

func (g *GiftNotifier) sendEmail(ctx context.Context, notice web.GiftNotice) error {
	recipient := strconv.FormatUint(notice.RecipientID, 10)
	reply, err := bus.RequestJSONTimeout[usersrpc.EmailGetReply](ctx, g.nc, g.emailSubject,
		usersrpc.EmailGetRequest{UserID: recipient}, 3*time.Second)
	if err != nil || reply.Error != "" {
		return errors.New("gift email contact lookup failed")
	}
	if reply.Email == "" {
		g.log.Info("gift email skipped: no contact email on record", zap.String("webhook_id", notice.WebhookID), zap.Uint64("recipient", notice.RecipientID))
		return nil
	}
	message := mail.GiftMessage{
		To: reply.Email, Locale: reply.Locale, GiftedByLogin: notice.GiftedByLogin,
		PersonalMessage: notice.GiftMessage, IdempotencyKey: "tebex-gift-" + notice.WebhookID,
	}
	if err := g.mailer.SendGift(ctx, message); err != nil {
		return errors.New("gift email send failed")
	}
	g.log.Info("gift email sent", zap.String("webhook_id", notice.WebhookID), zap.Uint64("recipient", notice.RecipientID))
	return nil
}
