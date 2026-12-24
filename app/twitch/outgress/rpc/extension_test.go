// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const (
	extensionViewerSubject  = "test.outgress.extension.viewer"
	extensionReceiptSubject = "test.outgress.extension.receipt"
	gatewayPatience         = 2 * time.Second
)

var (
	extensionKey = twitch.ExtensionKey(bytes.Repeat([]byte{9}, 32))
	foreignKey   = twitch.ExtensionKey(bytes.Repeat([]byte{1}, 32))
)

type claims map[string]any

func (c claims) with(change claims) claims {
	changed := maps.Clone(c)
	maps.Copy(changed, change)
	return changed
}

func (c claims) signedBy(t *testing.T, key twitch.ExtensionKey) string {
	t.Helper()
	body, err := codec.Marshal(c)
	require.NoError(t, err)
	message := jwtPart([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + jwtPart(body)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message))
	return message + "." + jwtPart(mac.Sum(nil))
}

func jwtPart(raw []byte) string { return base64.RawURLEncoding.EncodeToString(raw) }

func viewerClaims() claims {
	return claims{"channel_id": "7", "opaque_user_id": "U1", "role": "viewer", "exp": time.Now().Add(time.Minute).Unix()}
}

func receiptData() claims {
	return claims{"transactionId": "tx-1", "userId": "456", "time": time.Now().UTC().Format(time.RFC3339Nano), "product": claims{"sku": "cupcake"}}
}

func receiptClaims(data claims) claims {
	return claims{"topic": "bits_transaction_receipt", "exp": time.Now().Add(time.Minute).Unix(), "data": data}
}

func serveExtension(t *testing.T, key twitch.ExtensionKey, users chatterRevocationTransport) *nats.Conn {
	t.Helper()
	nc := testnats.Connect(t)
	api := twitch.NewClient("client", twitch.NewStaticTokenSource("app"), nil, nil)
	api.SetTransport(users)
	require.NoError(t, SubscribeManage(SubscriptionConfig{
		RPCWiring: bus.RPCWiring{NC: nc, Queue: "outgress", Log: zap.NewNop()},
		Prefix:    "test.outgress", Extension: key, Limiter: &chatterFakeLimiter{allow: true},
	}, nil, api))
	return nc
}

func checkToken[T any](t *testing.T, nc *nats.Conn, subject, token string) (T, domainrpc.Code) {
	t.Helper()
	reply, err := bus.RequestJSONTimeout[T](t.Context(), nc, subject, outgressrpc.ExtensionTokenRequest{Token: token}, gatewayPatience)
	var refused bus.RPCReplyError
	if errors.As(err, &refused) {
		return reply, refused.Code
	}
	require.NoError(t, err)
	return reply, domainrpc.CodeOK
}

func twitchAnswers(status int, body string) chatterRevocationTransport {
	return func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	}
}

func twitchHangs(req *http.Request) (*http.Response, error) {
	<-req.Context().Done()
	return nil, req.Context().Err()
}

func TestExtensionViewerIsReadFromTheTokenTwitchSigned(t *testing.T) {
	nc := serveExtension(t, extensionKey, nil)
	reply, code := checkToken[outgressrpc.ExtensionViewerReply](t, nc, extensionViewerSubject, viewerClaims().signedBy(t, extensionKey))
	require.Equal(t, domainrpc.CodeOK, code)
	require.Equal(t, outgressrpc.ExtensionViewerReply{ChannelID: 7, ViewerID: "U1"}, reply)
}

func TestExtensionRefusesWhatTwitchDidNotSign(t *testing.T) {
	nc := serveExtension(t, extensionKey, nil)
	viewer, receipt := viewerClaims(), receiptClaims(receiptData())
	unsigned := viewer.signedBy(t, extensionKey)
	unsigned = unsigned[:strings.LastIndex(unsigned, ".")+1]
	old := receiptData().with(claims{"time": time.Now().Add(-301 * time.Second).UTC().Format(time.RFC3339Nano)})

	for name, refused := range map[string]struct{ subject, token string }{
		"no token":                   {extensionViewerSubject, ""},
		"garbage":                    {extensionViewerSubject, "a.b.c"},
		"no signature":               {extensionViewerSubject, unsigned},
		"a fourth part":              {extensionViewerSubject, viewer.signedBy(t, extensionKey) + ".x"},
		"another key":                {extensionViewerSubject, viewer.signedBy(t, foreignKey)},
		"expired":                    {extensionViewerSubject, viewer.with(claims{"exp": time.Now().Unix()}).signedBy(t, extensionKey)},
		"no expiry":                  {extensionViewerSubject, viewer.with(claims{"exp": nil}).signedBy(t, extensionKey)},
		"channel without a number":   {extensionViewerSubject, viewer.with(claims{"channel_id": "abc"}).signedBy(t, extensionKey)},
		"no viewer":                  {extensionViewerSubject, viewer.with(claims{"opaque_user_id": ""}).signedBy(t, extensionKey)},
		"receipt as a viewer":        {extensionViewerSubject, receipt.signedBy(t, extensionKey)},
		"viewer as a receipt":        {extensionReceiptSubject, viewer.signedBy(t, extensionKey)},
		"receipt from another key":   {extensionReceiptSubject, receipt.signedBy(t, foreignKey)},
		"receipt of another topic":   {extensionReceiptSubject, receipt.with(claims{"topic": "other"}).signedBy(t, extensionKey)},
		"expired receipt":            {extensionReceiptSubject, receipt.with(claims{"exp": time.Now().Unix()}).signedBy(t, extensionKey)},
		"receipt older than 5 min":   {extensionReceiptSubject, receiptClaims(old).signedBy(t, extensionKey)},
		"receipt without a time":     {extensionReceiptSubject, receiptClaims(receiptData().with(claims{"time": nil})).signedBy(t, extensionKey)},
		"receipt without a purchase": {extensionReceiptSubject, receiptClaims(receiptData().with(claims{"transactionId": ""})).signedBy(t, extensionKey)},
	} {
		_, code := checkToken[domainrpc.Refusal](t, nc, refused.subject, refused.token)
		assert.Equal(t, domainrpc.CodeForbidden, code, name)
	}
}

func TestBitsReceiptIsAcceptedWithOrWithoutAName(t *testing.T) {
	recent := receiptData().with(claims{"time": time.Now().Add(-290 * time.Second).UTC().Format(time.RFC3339Nano)})
	for name, tc := range map[string]struct {
		data  claims
		users chatterRevocationTransport
		want  string
	}{
		"name found":           {receiptData(), twitchAnswers(http.StatusOK, `{"data":[{"id":"456","login":"moonbeam","display_name":"Moonbeam"}]}`), "Moonbeam"},
		"almost 5 minutes old": {recent, twitchAnswers(http.StatusOK, `{"data":[]}`), ""},
		"Twitch fails":         {receiptData(), twitchAnswers(http.StatusInternalServerError, `{}`), ""},
		"Twitch hangs":         {receiptData(), twitchHangs, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			nc := serveExtension(t, extensionKey, tc.users)
			reply, code := checkToken[outgressrpc.ExtensionReceiptReply](t, nc, extensionReceiptSubject, receiptClaims(tc.data).signedBy(t, extensionKey))
			require.Equal(t, domainrpc.CodeOK, code)
			require.Equal(t, outgressrpc.ExtensionReceiptReply{TransactionID: "tx-1", SKU: "cupcake", DisplayName: tc.want}, reply)
		})
	}
}

func TestExtensionIsUnavailableWithoutAUsableSecret(t *testing.T) {
	for _, secret := range []string{"", "not base64", "QUJD!"} {
		key, err := twitch.ParseExtensionKey(secret)
		require.Error(t, err)
		nc := serveExtension(t, key, nil)

		_, viewer := checkToken[domainrpc.Refusal](t, nc, extensionViewerSubject, viewerClaims().signedBy(t, nil))
		_, receipt := checkToken[domainrpc.Refusal](t, nc, extensionReceiptSubject, receiptClaims(receiptData()).signedBy(t, nil))
		require.Equal(t, []domainrpc.Code{domainrpc.CodeUnavailable, domainrpc.CodeUnavailable}, []domainrpc.Code{viewer, receipt}, secret)
	}
}

func TestExtensionSecretIsReadTheWayTwitchShowsIt(t *testing.T) {
	key, err := twitch.ParseExtensionKey("CQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQk=")
	require.NoError(t, err)
	require.Equal(t, extensionKey, key)
}
