// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package twitch

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"ItsBagelBot/pkg/codec"
)

const (
	bitsReceiptTopic  = "bits_transaction_receipt"
	bitsReceiptMaxAge = 5 * time.Minute
)

var (
	ErrNoExtensionKey = errors.New("no extension secret configured")
	ErrExtensionToken = errors.New("extension token refused")
)

type ExtensionKey []byte

type ExtensionToken string

type ExtensionViewer struct {
	ChannelID    uint64 `json:"channel_id,string"`
	OpaqueUserID string `json:"opaque_user_id"`
}

type BitsReceipt struct {
	TransactionID string    `json:"transactionId"`
	UserID        string    `json:"userId"`
	Time          time.Time `json:"time"`
	Product       struct {
		SKU string `json:"sku"`
	} `json:"product"`
}

type extensionClaims struct {
	ExtensionViewer
	Expires int64       `json:"exp"`
	Topic   string      `json:"topic"`
	Receipt BitsReceipt `json:"data"`
}

func ParseExtensionKey(secret string) (ExtensionKey, error) {
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		return nil, err
	}
	if len(key) == 0 {
		return nil, ErrNoExtensionKey
	}
	return key, nil
}

func (k ExtensionKey) Viewer(token ExtensionToken) (ExtensionViewer, error) {
	claims, err := k.open(token, extensionClaims.fromViewer)
	return claims.ExtensionViewer, err
}

func (k ExtensionKey) Receipt(token ExtensionToken) (BitsReceipt, error) {
	claims, err := k.open(token, extensionClaims.fromReceipt)
	return claims.Receipt, err
}

func (c extensionClaims) fromViewer() bool {
	return c.ChannelID != 0 && c.OpaqueUserID != ""
}

func (c extensionClaims) fromReceipt() bool {
	return c.Topic == bitsReceiptTopic && c.Receipt.TransactionID != "" && time.Since(c.Receipt.Time) <= bitsReceiptMaxAge
}

func (c extensionClaims) live() bool { return c.Expires > time.Now().Unix() }

func (k ExtensionKey) open(token ExtensionToken, wanted func(extensionClaims) bool) (extensionClaims, error) {
	// Anyone can sign with an empty key.
	if len(k) == 0 {
		return extensionClaims{}, ErrNoExtensionKey
	}
	parts := strings.Split(string(token), ".")
	if len(parts) != 3 || !k.signed(parts) {
		return extensionClaims{}, ErrExtensionToken
	}
	claims := decodeExtensionClaims(parts[1])
	if !claims.live() || !wanted(claims) {
		return extensionClaims{}, ErrExtensionToken
	}
	return claims, nil
}

// The header is never read: verifying with the algorithm it names lets anyone forge a token.
func (k ExtensionKey) signed(parts []string) bool {
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	mac := hmac.New(sha256.New, k)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	return err == nil && hmac.Equal(signature, mac.Sum(nil))
}

func decodeExtensionClaims(payload string) extensionClaims {
	var claims extensionClaims
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil || codec.Unmarshal(raw, &claims) != nil {
		return extensionClaims{}
	}
	return claims
}
