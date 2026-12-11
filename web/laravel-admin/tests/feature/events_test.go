// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/web/laravel-admin/services"
	admintests "ItsBagelBot/web/laravel-admin/tests"
)

const feedWait = 5 * time.Second

func nextFeed(t *testing.T, messages <-chan services.FeedMessage) services.FeedMessage {
	t.Helper()
	select {
	case message := <-messages:
		return message
	case <-time.After(feedWait):
		t.Fatal("no feed message")
		return services.FeedMessage{}
	}
}

func TestEventStreamClosesWhenStatusSubscriptionDies(t *testing.T) {
	client, conn := admintests.NewWithNATS(t)
	svc := services.From(client.Context())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	messages := make(chan services.FeedMessage, 16)
	done := make(chan error, 1)
	go func() {
		done <- svc.StreamFeed(ctx, func(message services.FeedMessage) error {
			messages <- message
			return nil
		})
	}()
	if first := nextFeed(t, messages); first.Name != "history" {
		t.Fatalf("first event = %q, want history", first.Name)
	}
	if err := conn.Publish(svc.Config.Subjects.Status+".gossip.up", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if live := nextFeed(t, messages); live.Name != "feed" {
		t.Fatalf("live event = %q, want feed", live.Name)
	}
	svc.Ingress.Hub.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("stream ended with %v", err)
		}
	case <-time.After(feedWait):
		t.Fatal("stream stayed open after the status subscription died")
	}
}
