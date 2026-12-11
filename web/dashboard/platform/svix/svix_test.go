// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package svix_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/web/dashboard/platform/svix"
)

var (
	key = []byte("0123456789abcdef0123456789abcdef")
	now = time.Unix(1_700_000_000, 0)
)

func sign(id string, at time.Time, body string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + strconv.FormatInt(at.Unix(), 10) + "." + body))
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestVerify(t *testing.T) {
	secret := "whsec_" + base64.StdEncoding.EncodeToString(key)
	good := sign("msg_1", now, "{}")
	cases := []struct {
		name       string
		secret     string
		id         string
		at         time.Time
		signatures string
		body       string
		want       bool
	}{
		{"valid", secret, "msg_1", now, good, "{}", true},
		{"valid without prefix", base64.StdEncoding.EncodeToString(key), "msg_1", now, good, "{}", true},
		{"unpadded secret", "whsec_" + base64.RawStdEncoding.EncodeToString(key), "msg_1", now, good, "{}", true},
		{"second signature matches", secret, "msg_1", now, "v1,AAAA " + good, "{}", true},
		{"tampered body", secret, "msg_1", now, good, "{ }", false},
		{"other id", secret, "msg_2", now, good, "{}", false},
		{"stale timestamp", secret, "msg_1", now.Add(-6 * time.Minute), sign("msg_1", now.Add(-6*time.Minute), "{}"), "{}", false},
		{"edge of tolerance", secret, "msg_1", now.Add(-5 * time.Minute), sign("msg_1", now.Add(-5*time.Minute), "{}"), "{}", true},
		{"unknown version", secret, "msg_1", now, "v2" + good[2:], "{}", false},
		{"empty signature", secret, "msg_1", now, "", "{}", false},
		{"wrong secret", "whsec_" + base64.StdEncoding.EncodeToString([]byte("another key another key another!")), "msg_1", now, good, "{}", false},
	}
	for _, c := range cases {
		headers := http.Header{}
		headers.Set("svix-id", c.id)
		headers.Set("svix-timestamp", strconv.FormatInt(c.at.Unix(), 10))
		headers.Set("svix-signature", c.signatures)
		if got := svix.Verify(svix.Delivery{Secret: c.secret, Headers: headers, Body: c.body, Now: now}); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestVerifyNeedsEveryHeader(t *testing.T) {
	full := map[string]string{"svix-id": "msg_1", "svix-timestamp": strconv.FormatInt(now.Unix(), 10), "svix-signature": sign("msg_1", now, "{}")}
	for missing := range full {
		headers := http.Header{}
		for name, value := range full {
			if name != missing {
				headers.Set(name, value)
			}
		}
		delivery := svix.Delivery{Secret: base64.StdEncoding.EncodeToString(key), Headers: headers, Body: "{}", Now: now}
		if svix.Verify(delivery) {
			t.Errorf("accepted a delivery without %s", missing)
		}
	}
}
