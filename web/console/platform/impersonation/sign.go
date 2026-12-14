// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package impersonation

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Claims struct {
	Sub, Login, DisplayName, ByID, ByLogin string
}

func parsePrivateKey(b64 string) (ed25519.PrivateKey, error) {
	if b64 == "" {
		return nil, errors.New("IMPERSONATION_PRIVATE_KEY not set")
	}
	der, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("IMPERSONATION_PRIVATE_KEY must be an Ed25519 PKCS8 key")
	}
	return key, nil
}

func Sign(claims Claims, privateKeyB64 string, now time.Time) (string, error) {
	key, err := parsePrivateKey(privateKeyB64)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(Payload{
		Iss: Issuer, Aud: Audience, JTI: uuid.NewString(), Sub: claims.Sub, Login: claims.Login,
		DisplayName: claims.DisplayName, ByID: claims.ByID, ByLogin: claims.ByLogin,
		Iat: now.Unix(), Exp: now.Add(maxTTL).Unix(),
	})
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(raw)
	return body + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(key, []byte(body))), nil
}
