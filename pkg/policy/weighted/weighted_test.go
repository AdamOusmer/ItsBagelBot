// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package weighted

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestRoutinePoolReserveSurvivesSmallPool(t *testing.T) {
	for _, tc := range []struct {
		name         string
		capacity     int
		wantPremium  int
		wantStandard int
	}{
		{"cap 1", 1, 1, 1},
		{"cap 2", 2, 2, 1},
		{"cap 3", 3, 3, 2},
		{"TestRoutinePoolLaneLimitReserve", 4, 4, 3},
		{"cap 8", 8, 8, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newRoutinePool([]int{25, 0}, tc.capacity)

			if got := p.laneLimit(0); got != tc.wantPremium {
				t.Fatalf("premium laneLimit = %d, want %d (premium may use the whole pool)", got, tc.wantPremium)
			}
			if got := p.laneLimit(1); got != tc.wantStandard {
				t.Fatalf("standard laneLimit = %d, want %d (standard gets the pool minus the premium reserve)", got, tc.wantStandard)
			}
		})
	}
}

func TestRoutinePoolStandardCannotTakeReservedSlots(t *testing.T) {
	p := newRoutinePool([]int{25, 0}, 4)
	for i := range 3 {
		if !p.acquire(1) {
			t.Fatalf("standard acquire %d should succeed", i)
		}
	}
	blocked := make(chan struct{})
	go func() {
		p.acquire(1)
		close(blocked)
	}()
	select {
	case <-blocked:
		t.Fatal("standard acquired a reserved slot")
	case <-time.After(50 * time.Millisecond):
	}

	if !p.acquire(0) {
		t.Fatal("premium acquire should succeed into its reserved slot")
	}

	p.release(1)
	select {
	case <-blocked:
	case <-time.After(2 * time.Second):
		t.Fatal("standard acquire did not unblock after release")
	}
}

func TestStartCleansUpStartedUnitsOnSubscribeError(t *testing.T) {
	var calls atomic.Int32
	firstCanceled := make(chan struct{})
	subscribeErr := errors.New("subscribe failed")

	_, err := Start(t.Context(), []Lane[int]{
		{
			Subscribe: func(ctx context.Context) (<-chan int, error) {
				if calls.Add(1) == 2 {
					return nil, subscribeErr
				}
				ch := make(chan int)
				go func() {
					<-ctx.Done()
					close(firstCanceled)
					close(ch)
				}()
				return ch, nil
			},
			Process: func(int) {},
		},
	}, ScalePolicy{MinConsumers: 2, MaxConsumers: 2, MinRoutines: 1, MaxRoutines: 1}, nil)

	if !errors.Is(err, subscribeErr) {
		t.Fatalf("Start error = %v, want %v", err, subscribeErr)
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("first consumer unit context was not canceled after startup error")
	}
}
