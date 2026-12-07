// Package diagnostics is an opt-in example for operator-facing RPC observations.
// It deliberately exposes only three read operations and no remediation actions.
package diagnostics

import (
	"context"
	"time"

	ctypes "github.com/cometbft/cometbft/rpc/core/types"
)

// Reader is the minimal read-only interface implemented by the RPC client.
type Reader interface {
	Status(context.Context) (*ctypes.ResultStatus, error)
	Health(context.Context) (*ctypes.ResultHealth, error)
	NumUnconfirmedTxs(context.Context) (*ctypes.ResultUnconfirmedTxs, error)
}

// Observation records the outcome and time of one query, not a common snapshot.
type Observation[T any] struct {
	ObservedAt time.Time `json:"observed_at"`
	Value *T `json:"value,omitempty"`
	Error string `json:"error,omitempty"`
}

type Status struct {
	LatestHeight int64 `json:"latest_height"`
	CatchingUp bool `json:"catching_up"`
}

type Report struct {
	Status Observation[Status] `json:"status"`
	Health Observation[bool] `json:"health"`
	Mempool Observation[int] `json:"mempool"`
}

func observe[T any](ctx context.Context, read func(context.Context) (*T, error)) Observation[T] {
	if err := ctx.Err(); err != nil {
		return Observation[T]{ObservedAt: time.Now().UTC(), Error: err.Error()}
	}
	value, err := read(ctx)
	result := Observation[T]{ObservedAt: time.Now().UTC()}
	if err != nil {
		// Avoid exposing arbitrary remote error strings in exported diagnostics.
		if ctx.Err() != nil { result.Error = ctx.Err().Error() } else { result.Error = "rpc failed" }
	} else if value == nil {
		result.Error = "empty response"
	} else {
		result.Value = value
	}
	return result
}

// Collect gathers at most three observations under a caller deadline. A client
// must honor the context; the example does not spawn background RPC goroutines.
// This report cannot establish network-wide health or consensus safety.
func Collect(ctx context.Context, reader Reader) Report {
	return Report{
		Status: observe(ctx, func(ctx context.Context) (*Status, error) {
			res, err := reader.Status(ctx)
			if err != nil || res == nil { return nil, err }
			return &Status{LatestHeight: res.SyncInfo.LatestBlockHeight, CatchingUp: res.SyncInfo.CatchingUp}, nil
		}),
		Health: observe(ctx, func(ctx context.Context) (*bool, error) {
			res, err := reader.Health(ctx)
			if err != nil || res == nil { return nil, err }
			healthy := true
			return &healthy, nil
		}),
		Mempool: observe(ctx, func(ctx context.Context) (*int, error) {
			res, err := reader.NumUnconfirmedTxs(ctx)
			if err != nil || res == nil { return nil, err }
			return &res.Total, nil
		}),
	}
}
