package client

import (
	"context"
	"errors"
	"time"
)

// HeightPollingPolicy bounds adaptive status polling. It increases the delay
// when the head is unchanged and resets it after forward progress.
type HeightPollingPolicy struct {
	MinInterval, MaxInterval time.Duration
	MaxPolls                 int
}

// waitForHeightAdaptive is kept independent of RPC transport for deterministic tests.
func waitForHeightAdaptive(ctx context.Context, target int64, p HeightPollingPolicy, read func(context.Context) (int64, error), wait func(context.Context, time.Duration) error) error {
	if target <= 0 || p.MinInterval <= 0 || p.MaxInterval < p.MinInterval || p.MaxInterval > time.Minute || p.MaxPolls < 1 || p.MaxPolls > 10000 {
		return errors.New("invalid height polling policy")
	}
	delay := p.MinInterval
	var previous int64
	for i := 0; i < p.MaxPolls; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		height, err := read(ctx)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if height < 0 {
			return errors.New("invalid observed height")
		}
		if height >= target {
			return nil
		}
		if i > 0 {
			if height > previous {
				delay = p.MinInterval
			} else {
				delay = min(delay*2, p.MaxInterval)
			}
		}
		previous = height
		if i+1 < p.MaxPolls {
			if err := wait(ctx, delay); err != nil {
				return err
			}
		}
	}
	return errors.New("height polling budget exhausted")
}

func waitHeightInterval(ctx context.Context, interval time.Duration) error {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
