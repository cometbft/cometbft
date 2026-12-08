package client

import (
	"context"
	"errors"
	"testing"
	"time"

	ctypes "github.com/cometbft/cometbft/rpc/core/types"
)

type adaptiveHeightStatusFunc func(context.Context) (*ctypes.ResultStatus, error)

func (f adaptiveHeightStatusFunc) Status(ctx context.Context) (*ctypes.ResultStatus, error) {
	return f(ctx)
}

func TestWaitForHeightAdaptive(t *testing.T) {
	p := HeightPollingPolicy{MinInterval: time.Millisecond, MaxInterval: time.Millisecond, MaxPolls: 1}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	t.Run("target reported", func(t *testing.T) {
		c := adaptiveHeightStatusFunc(func(callCtx context.Context) (*ctypes.ResultStatus, error) {
			if callCtx != ctx {
				t.Fatal("caller context not propagated")
			}
			return &ctypes.ResultStatus{SyncInfo: ctypes.SyncInfo{LatestBlockHeight: 3}}, nil
		})
		if err := WaitForHeightAdaptive(ctx, c, 3, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("nil status", func(t *testing.T) {
		c := adaptiveHeightStatusFunc(func(context.Context) (*ctypes.ResultStatus, error) { return nil, nil })
		if err := WaitForHeightAdaptive(ctx, c, 3, p); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("deadline required", func(t *testing.T) {
		c := adaptiveHeightStatusFunc(func(context.Context) (*ctypes.ResultStatus, error) {
			t.Fatal("unexpected status call")
			return nil, nil
		})
		if err := WaitForHeightAdaptive(context.Background(), c, 3, p); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("RPC error propagated", func(t *testing.T) {
		failure := errors.New("RPC failure")
		c := adaptiveHeightStatusFunc(func(context.Context) (*ctypes.ResultStatus, error) { return nil, failure })
		if err := WaitForHeightAdaptive(ctx, c, 3, p); !errors.Is(err, failure) {
			t.Fatal(err)
		}
	})
}
