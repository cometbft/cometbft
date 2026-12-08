package client

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestWaitForHeightAdaptivePolicy(t *testing.T) {
	p := HeightPollingPolicy{MinInterval: time.Second, MaxInterval: 2 * time.Second, MaxPolls: 5}
	for _, tc := range []struct {
		name    string
		heights []int64
		wantErr bool
		delays  []time.Duration
	}{
		{"progress", []int64{1, 1, 2, 2, 3}, false, []time.Duration{time.Second, 2 * time.Second, time.Second, 2 * time.Second}},
		{"already reached", []int64{3}, false, nil},
		{"budget", []int64{1, 1, 1, 1, 1}, true, []time.Duration{time.Second, 2 * time.Second, 2 * time.Second, 2 * time.Second}},
		{"invalid height", []int64{-1}, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := 0
			var delays []time.Duration
			err := waitForHeightAdaptive(context.Background(), 3, p, func(context.Context) (int64, error) { h := tc.heights[i]; i++; return h, nil }, func(_ context.Context, d time.Duration) error { delays = append(delays, d); return nil })
			if (err != nil) != tc.wantErr || !reflect.DeepEqual(delays, tc.delays) || i != len(tc.heights) {
				t.Fatalf("got %v %v %d", err, delays, i)
			}
		})
	}
	t.Run("cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		err := waitForHeightAdaptive(ctx, 3, p, func(context.Context) (int64, error) { return 1, nil }, func(ctx context.Context, _ time.Duration) error { cancel(); return ctx.Err() })
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	})
	t.Run("rpc error", func(t *testing.T) {
		failure := errors.New("rpc")
		err := waitForHeightAdaptive(context.Background(), 3, p, func(context.Context) (int64, error) { return 0, failure }, waitHeightInterval)
		if !errors.Is(err, failure) {
			t.Fatal(err)
		}
	})
	t.Run("invalid policy", func(t *testing.T) {
		err := waitForHeightAdaptive(context.Background(), 3, HeightPollingPolicy{}, nil, nil)
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
