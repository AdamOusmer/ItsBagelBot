// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tebex

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
)

func (spec BasketSpec) Attribution(secret string) map[string]string {
	custom := map[string]string{"user_id": strconv.FormatUint(spec.UserID, 10)}
	if spec.GiftedByID == 0 || secret == "" {
		return custom
	}
	custom["sig"] = hex.EncodeToString(spec.giftMAC(secret))
	custom["gifted_by"] = strconv.FormatUint(spec.GiftedByID, 10)
	if spec.GiftMessage != "" {
		custom["gift_message"] = spec.GiftMessage
	}
	return custom
}

func (spec BasketSpec) giftMAC(secret string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "itsbagelbot:tebex:gift:v1\x00%d\x00%d\x00%s", spec.UserID, spec.GiftedByID, spec.GiftMessage)
	return mac.Sum(nil)
}

func (spec BasketSpec) ValidGift(secret, signature string) bool {
	if secret == "" || len(signature) != 2*sha256.Size {
		return false
	}
	if spec.GiftedByID == 0 || spec.GiftedByID == spec.UserID {
		return false
	}
	decoded, err := hex.DecodeString(signature)
	return err == nil && hmac.Equal(spec.giftMAC(secret), decoded)
}
