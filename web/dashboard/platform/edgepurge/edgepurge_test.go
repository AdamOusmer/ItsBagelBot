// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package edgepurge_test

import (
	"bytes"
	"context"
	"testing"
	"testing/synctest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/platform/edgepurge"
)

func TestQueuedPurgesUseTheApplicationAfterTheCallerExits(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Services: func(_ *config.Env, app *laravel.App) any {
			return edgepurge.New(app, nil, edgepurge.Zone{ID: "test", Token: "token"}, zap.NewNop())
		},
	})
	api := httpclienttest.New(client).Respond("api.cloudflare.com/client/v4/zones/test/purge_cache", httpclienttest.Status(200))
	purger := laravel.ServicesOf[*edgepurge.Purger](client.Context())

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		purger.PurgeRenamedChannel(ctx, "42", "Baker")
		cancel()
		time.Sleep(11 * time.Second)
		synctest.Wait()
	})

	api.AssertSentCount(2)
	api.AssertSent(func(req *httpclienttest.Request) bool {
		return bytes.Contains(req.Body, []byte("/user/baker"))
	})
	api.AssertSent(func(req *httpclienttest.Request) bool {
		return bytes.Contains(req.Body, []byte("lb:baker"))
	})
}
