package client

import (
	"context"
	"errors"
)

// WaitForHeightAdaptive is an opt-in, context-aware alternative to WaitForHeight.
// It adapts the polling interval to observed progress, stops after MaxPolls,
// and uses the existing Status RPC without changing the default wait strategy.
// The context must carry a deadline, and the StatusClient must honor cancellation.
// A successful result indicates only that this node reported the target height.
func WaitForHeightAdaptive(ctx context.Context, c StatusClient, target int64, p HeightPollingPolicy) error {
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("height polling requires a deadline")
	}
	if c == nil {
		return errors.New("nil status client")
	}
	return waitForHeightAdaptive(ctx, target, p, func(ctx context.Context) (int64, error) {
		status, err := c.Status(ctx)
		if err != nil {
			return 0, err
		}
		if status == nil {
			return 0, errors.New("nil status response")
		}
		return status.SyncInfo.LatestBlockHeight, nil
	}, waitHeightInterval)
}
