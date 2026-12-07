package client

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	ctypes "github.com/cometbft/cometbft/rpc/core/types"
	"github.com/cometbft/cometbft/types"
)

type continuityReader map[int64]*types.Header

func (r continuityReader) Header(_ context.Context, height *int64) (*ctypes.ResultHeader, error) {
	header := r[*height]
	if header == nil {
		return nil, errors.New("unavailable")
	}
	return &ctypes.ResultHeader{Header: header}, nil
}

func TestCheckHeaderContinuity(t *testing.T) {
	h1 := &types.Header{ChainID: "review-chain", Height: 10, Time: time.Unix(1, 0), ValidatorsHash: []byte{1}, NextValidatorsHash: []byte{2}}
	h2 := &types.Header{ChainID: "review-chain", Height: 11, Time: time.Unix(2, 0), ValidatorsHash: []byte{2}, NextValidatorsHash: []byte{3}, LastBlockID: types.BlockID{Hash: h1.Hash()}}
	r := continuityReader{10: h1, 11: h2}
	ctx := context.Background()
	if err := CheckHeaderContinuity(ctx, r, "review-chain", 10, 11); err != nil {
		t.Fatal(err)
	}
	broken := *h2
	broken.LastBlockID.Hash = []byte{9}
	r[11] = &broken
	if err := CheckHeaderContinuity(ctx, r, "review-chain", 10, 11); err == nil || !strings.Contains(err.Error(), "parent hash mismatch") {
		t.Fatalf("unexpected parent mismatch result: %v", err)
	}
	broken = *h2
	broken.ValidatorsHash = []byte{9}
	r[11] = &broken
	if err := CheckHeaderContinuity(ctx, r, "review-chain", 10, 11); err == nil || !strings.Contains(err.Error(), "validator-set hash mismatch") {
		t.Fatalf("unexpected validator mismatch result: %v", err)
	}
	if err := CheckHeaderContinuity(ctx, r, "review-chain", 10, 138); err == nil {
		t.Fatal("accepted range above limit")
	}
	if err := CheckHeaderContinuity(ctx, r, "wrong-chain", 10, 10); err == nil {
		t.Fatal("accepted wrong chain")
	}
	if err := CheckHeaderContinuity(ctx, r, "review-chain", 9, 9); err == nil {
		t.Fatal("accepted missing header")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := CheckHeaderContinuity(cancelled, r, "review-chain", 10, 11); !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected cancellation result: %v", err)
	}
}
