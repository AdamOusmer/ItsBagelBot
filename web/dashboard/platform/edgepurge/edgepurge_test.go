// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package edgepurge_test

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/platform/edgepurge"
)

func TestQueuedPurgesUseTheApplicationAfterTheCallerExits(t *testing.T) {
	zone := edgepurge.Zone{ID: "test", Token: "token"}
	client := laraveltest.New(t, laravel.Options{
		Services: func(_ *config.Env, app *laravel.App) any {
			return edgepurge.New(nil, zone, zap.NewNop()).WithApplication(app)
		},
		HTTP: func(client *httpclient.Client) *httpclient.Client {
			return client.BeforeSending(func(req *http.Request) error { return req.Context().Err() })
		},
	})
	api := httpclienttest.New(client).Respond("api.cloudflare.com/client/v4/zones/test/purge_cache", httpclienttest.Status(200))
	purger := laravel.ServicesOf[*edgepurge.Purger](client.Context())
	requestPurger := edgepurge.New(nil, zone, zap.NewNop())
	request := context.WithoutCancel(client.Context())

	synctest.Test(t, func(t *testing.T) {
		event, finish := context.WithCancel(context.Background())
		purger.PurgeRenamedChannel(event, "42", "Baker")
		finish()

		ctx, cancel := context.WithCancel(request)
		requestPurger.SchedulePurgeChannel(ctx, "43", "Chef")
		cancel()
		time.Sleep(11 * time.Second)
		synctest.Wait()
	})

	api.AssertSentCount(3)
	for _, item := range []string{"/user/baker", "lb:baker", "/user/chef"} {
		api.AssertSent(func(req *httpclienttest.Request) bool {
			return bytes.Contains(req.Body, []byte(item))
		})
	}
}
