// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"strconv"
	"time"

	"ItsBagelBot/app/db/modules/ent"
	"ItsBagelBot/app/db/modules/ent/huecredential"
	domaincrypto "ItsBagelBot/internal/domain/crypto"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/crypto"
	"ItsBagelBot/pkg/db"

	"go.uber.org/zap"
)

var ErrNoHueConnection = errors.New("no hue connection on record")

var ErrHueConnectionChanged = errors.New("hue connection changed since this token was read")

type HueConnection struct {
	RefreshToken string `json:"refresh_token"`
	AppKey       string `json:"app_key"`
}

type HueStatus struct {
	Present        bool
	NeedsReconnect bool
}

type HueCreds struct {
	client *ent.Client
	packer domaincrypto.Packer
}

func NewHueCreds(client *ent.Client, packer domaincrypto.Packer) *HueCreds {
	return &HueCreds{client: client, packer: packer}
}

func NewHueCredsFromEnv(client *ent.Client, log *zap.Logger) *HueCreds {
	packer := crypto.OptionalFromEnv("hue", log)
	if packer == nil {
		return nil
	}
	return NewHueCreds(client, packer)
}

func (h *HueCreds) Set(ctx context.Context, userID uint64, connection HueConnection) error {
	if err := validate.UserID(userID); err != nil {
		return err
	}
	if connection.RefreshToken == "" || connection.AppKey == "" {
		return errors.New("hue refresh token and app key are both required")
	}
	sealed, err := h.seal(userID, connection)
	if err != nil {
		return err
	}
	return db.WithExec(ctx, func(ctx context.Context) error {
		return h.client.HueCredential.Create().
			SetUserID(userID).
			SetConnectionEnc(sealed).
			OnConflictColumns(huecredential.FieldUserID).
			Update(func(u *ent.HueCredentialUpsert) {
				u.SetConnectionEnc(sealed).ClearRefreshFailedAt().SetUpdatedAt(time.Now())
			}).
			Exec(ctx)
	})
}

func (h *HueCreds) Clear(ctx context.Context, userID uint64) error {
	if err := validate.UserID(userID); err != nil {
		return err
	}
	return db.WithExec(ctx, func(ctx context.Context) error {
		_, err := h.client.HueCredential.Delete().Where(huecredential.UserIDEQ(userID)).Exec(ctx)
		return err
	})
}

func (h *HueCreds) Status(ctx context.Context, userID uint64) (HueStatus, error) {
	row, err := h.row(ctx, userID)
	if errors.Is(err, ErrNoHueConnection) {
		return HueStatus{}, nil
	}
	if err != nil {
		return HueStatus{}, err
	}
	return HueStatus{Present: true, NeedsReconnect: row.RefreshFailedAt != nil}, nil
}

func (h *HueCreds) Connection(ctx context.Context, userID uint64) (HueConnection, error) {
	row, err := h.row(ctx, userID)
	if err != nil {
		return HueConnection{}, err
	}
	return h.open(row)
}

func (h *HueCreds) Rotate(ctx context.Context, userID uint64, prev, next string) error {
	if next == "" {
		return errors.New("empty hue refresh token")
	}
	row, connection, err := h.current(ctx, userID, prev)
	if err != nil {
		return err
	}
	connection.RefreshToken = next
	sealed, err := h.seal(userID, connection)
	if err != nil {
		return err
	}
	return h.replace(ctx, row, func(u *ent.HueCredentialUpdate) {
		u.SetConnectionEnc(sealed).ClearRefreshFailedAt()
	})
}

func (h *HueCreds) MarkDead(ctx context.Context, userID uint64, token string) error {
	row, _, err := h.current(ctx, userID, token)
	if err == nil {
		err = h.replace(ctx, row, func(u *ent.HueCredentialUpdate) { u.SetRefreshFailedAt(time.Now()) })
	}
	if errors.Is(err, ErrNoHueConnection) || errors.Is(err, ErrHueConnectionChanged) {
		return nil
	}
	return err
}

func (h *HueCreds) current(ctx context.Context, userID uint64, token string) (*ent.HueCredential, HueConnection, error) {
	row, err := h.row(ctx, userID)
	if err != nil {
		return nil, HueConnection{}, err
	}
	connection, err := h.open(row)
	if err == nil && connection.RefreshToken != token {
		err = ErrHueConnectionChanged
	}
	return row, connection, err
}

func (h *HueCreds) replace(ctx context.Context, row *ent.HueCredential, edit func(*ent.HueCredentialUpdate)) error {
	affected, err := db.WithQuery(ctx, func(ctx context.Context) (int, error) {
		update := h.client.HueCredential.Update().
			Where(huecredential.IDEQ(row.ID), huecredential.ConnectionEncEQ(row.ConnectionEnc))
		edit(update)
		return update.Save(ctx)
	})
	if err == nil && affected == 0 {
		return ErrHueConnectionChanged
	}
	return err
}

func (h *HueCreds) row(ctx context.Context, userID uint64) (*ent.HueCredential, error) {
	if err := validate.UserID(userID); err != nil {
		return nil, err
	}
	row, err := db.WithQuery(ctx, func(ctx context.Context) (*ent.HueCredential, error) {
		return h.client.HueCredential.Query().Where(huecredential.UserIDEQ(userID)).Only(ctx)
	})
	if ent.IsNotFound(err) {
		return nil, ErrNoHueConnection
	}
	return row, err
}

func (h *HueCreds) seal(userID uint64, connection HueConnection) ([]byte, error) {
	plain, err := codec.Marshal(connection)
	if err != nil {
		return nil, err
	}
	sealed, err := h.packer.Pack(plain, hueAAD(userID))
	return sealed.Ciphertext, err
}

func (h *HueCreds) open(row *ent.HueCredential) (HueConnection, error) {
	plain, err := h.packer.Unpack(domaincrypto.SecureEnvelope{Ciphertext: row.ConnectionEnc, AttachedData: hueAAD(row.UserID)})
	if err != nil {
		return HueConnection{}, err
	}
	var connection HueConnection
	err = codec.Unmarshal(plain, &connection)
	return connection, err
}

func hueAAD(userID uint64) []byte {
	return append(strconv.AppendUint(nil, userID, 10), "|hue_connection"...)
}
