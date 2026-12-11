// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package svix

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	toleranceSeconds = 300
	secretPrefix     = "whsec_"
)

type Delivery struct {
	Secret  string
	Headers http.Header
	Body    string
	Now     time.Time
}

func decodeBase64(encoded string) ([]byte, error) {
	if decoded, err := base64.StdEncoding.DecodeString(encoded); err == nil {
		return decoded, nil
	}
	return base64.RawStdEncoding.DecodeString(strings.TrimRight(encoded, "="))
}

func signingKey(secret string) ([]byte, error) {
	return decodeBase64(strings.TrimPrefix(secret, secretPrefix))
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func fresh(timestamp string, now time.Time) bool {
	sent, err := strconv.ParseFloat(strings.TrimSpace(timestamp), 64)
	if err != nil || !finite(sent) {
		return false
	}
	return math.Abs(float64(now.UnixMilli())/1000-sent) <= toleranceSeconds
}

func matches(candidate string, expected []byte) bool {
	version, value, _ := strings.Cut(candidate, ",")
	value, _, _ = strings.Cut(value, ",")
	if version != "v1" || value == "" {
		return false
	}
	got, err := decodeBase64(value)
	return err == nil && hmac.Equal(got, expected)
}

func (d Delivery) clock() time.Time {
	if d.Now.IsZero() {
		return time.Now()
	}
	return d.Now
}

func (d Delivery) expectedSignature(id, timestamp string) ([]byte, bool) {
	key, err := signingKey(d.Secret)
	if err != nil || !fresh(timestamp, d.clock()) {
		return nil, false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "." + d.Body))
	return mac.Sum(nil), true
}

func Verify(d Delivery) bool {
	id, timestamp, signatures := d.Headers.Get("svix-id"), d.Headers.Get("svix-timestamp"), d.Headers.Get("svix-signature")
	if slices.Contains([]string{id, timestamp, signatures}, "") {
		return false
	}
	expected, ok := d.expectedSignature(id, timestamp)
	if !ok {
		return false
	}
	for candidate := range strings.SplitSeq(signatures, " ") {
		if matches(candidate, expected) {
			return true
		}
	}
	return false
}
