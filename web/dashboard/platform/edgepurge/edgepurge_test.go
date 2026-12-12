// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package edgepurge_test

import (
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

func TestDelayedPurgesUseTheApplicationAfterTheRequestEnds(t *testing.T) {
	var purger *edgepurge.Purger
	client := laraveltest.New(t, laravel.Options{
		Config: laraveltest.Config(),
		Services: func(_ *config.Env, app *laravel.App) any {
			purger = edgepurge.New(app, nil, edgepurge.Zone{ID: "test", Token: "test"}, zap.NewNop())
			return purger
		},
	})
	fake := httpclienttest.New(client)
	ctx, cancel := context.WithCancel(client.Context())
	defer cancel()
	synctest.Test(t, func(t *testing.T) {
		purger.PurgeRenamedChannel(ctx, "42", "example")
		cancel()
		purger.PurgeRenamedChannel(context.Background(), "42", "example")
		time.Sleep(11 * time.Second)
		synctest.Wait()
	})
	fake.AssertSentCount(2)
	for _, field := range []string{"files", "tags"} {
		fake.AssertSent(func(req *httpclienttest.Request) bool {
			body, err := req.JSON[map[string][]string]()
			return err == nil && len(body[field]) > 0
		})
	}
}
