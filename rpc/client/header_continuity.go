package client

import (
	"bytes"
	"context"
	"fmt"

	ctypes "github.com/cometbft/cometbft/rpc/core/types"
)

// HeaderReader is the read-only portion of SignClient used by CheckHeaderContinuity.
type HeaderReader interface {
	Header(context.Context, *int64) (*ctypes.ResultHeader, error)
}

// CheckHeaderContinuity checks a bounded, explicitly requested range of headers
// for chain ID, height, parent hash and validator-set hash continuity. It is a
// diagnostic for operator tooling, not light-client verification or evidence of
// consensus misbehavior. The RPC provider is not independently authenticated.
// A successful check does not guarantee that the observed headers are final.
func CheckHeaderContinuity(ctx context.Context, reader HeaderReader, chainID string, first, last int64) error {
	if reader == nil || chainID == "" || first <= 0 || last < first || last-first >= 128 {
		return fmt.Errorf("invalid header review range or chain ID (maximum 128 headers)")
	}
	var previousHash, nextValidatorsHash []byte
	for height := first; ; height++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		requested := height
		result, err := reader.Header(ctx, &requested)
		if err != nil {
			return fmt.Errorf("header %d: %w", height, err)
		}
		if result == nil || result.Header == nil {
			return fmt.Errorf("missing header at height %d", height)
		}
		header := result.Header
		if header.Height != height || header.ChainID != chainID {
			return fmt.Errorf("unexpected header height or chain ID at %d", height)
		}
		hash := header.Hash()
		if len(hash) == 0 || len(header.NextValidatorsHash) == 0 {
			return fmt.Errorf("missing header or next validator hash at %d", height)
		}
		if height != first {
			if !bytes.Equal(header.LastBlockID.Hash, previousHash) {
				return fmt.Errorf("parent hash mismatch at height %d", height)
			}
			if !bytes.Equal(header.ValidatorsHash, nextValidatorsHash) {
				return fmt.Errorf("validator-set hash mismatch at height %d", height)
			}
		}
		previousHash = bytes.Clone(hash)
		nextValidatorsHash = bytes.Clone(header.NextValidatorsHash)
		if height == last {
			return nil
		}
	}
}
