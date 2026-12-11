// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package deploys

import (
	"net/http"
	"time"

	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/services"
)

const keepAlive = 20 * time.Second

func refusedStream(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}

func relay(r *web.Request, feed *services.RunFeed, snapshot *services.DeployRun, send func(web.Event) error) error {
	last := int64(-1)
	emit := func(run *services.DeployRun) error {
		if run.Seq <= last {
			return nil
		}
		last = run.Seq
		return send(web.Event{Name: "run", Data: run})
	}
	if err := emit(snapshot); err != nil {
		return err
	}
	for {
		select {
		case <-r.Done():
			return nil
		case run := <-feed.Runs():
			if err := emit(run); err != nil {
				return err
			}
		}
	}
}

func stream(r *web.Request) *web.Response {
	if access.RequireRole(r, access.DeploysManage) == nil {
		return refusedStream(http.StatusForbidden, "forbidden")
	}
	svc := services.From(r.Context())
	runID := r.PathValue("id")
	feed, unwatch := svc.WatchDeployRun(r.Context(), runID)
	r.OnFinish(unwatch)
	snapshot, err := svc.DeployRun(r.Context(), runID)
	if err != nil {
		return refusedStream(services.DeployStatus(err), err.Error())
	}
	return web.EventStream{
		KeepAlive:       keepAlive,
		WithoutEndEvent: true,
		Stream: func(send func(web.Event) error) error {
			return relay(r, feed, snapshot, send)
		},
	}.Response()
}
