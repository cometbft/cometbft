package core

import (
	"time"

	"github.com/cometbft/cometbft/crypto/mldsa65"
	cmtbytes "github.com/cometbft/cometbft/libs/bytes"
	"github.com/cometbft/cometbft/p2p"
	ctypes "github.com/cometbft/cometbft/rpc/core/types"
	rpctypes "github.com/cometbft/cometbft/rpc/jsonrpc/types"
	"github.com/cometbft/cometbft/types"
)

// Status returns CometBFT status including node info, pubkey, latest block
// hash, app hash, block height and time.
// More: https://docs.cometbft.com/v0.38/spec/rpc/#status
func (env *Environment) Status(*rpctypes.Context) (*ctypes.ResultStatus, error) {
	var (
		earliestBlockHeight   int64
		earliestBlockHash     cmtbytes.HexBytes
		earliestAppHash       cmtbytes.HexBytes
		earliestBlockTimeNano int64
	)

	if earliestBlockMeta := env.BlockStore.LoadBaseMeta(); earliestBlockMeta != nil {
		earliestBlockHeight = earliestBlockMeta.Header.Height
		earliestAppHash = earliestBlockMeta.Header.AppHash
		earliestBlockHash = earliestBlockMeta.BlockID.Hash
		earliestBlockTimeNano = earliestBlockMeta.Header.Time.UnixNano()
	}

	var (
		latestBlockHash     cmtbytes.HexBytes
		latestAppHash       cmtbytes.HexBytes
		latestBlockTimeNano int64

		latestHeight = env.BlockStore.Height()
	)

	if latestHeight != 0 {
		if latestBlockMeta := env.BlockStore.LoadBlockMeta(latestHeight); latestBlockMeta != nil {
			latestBlockHash = latestBlockMeta.BlockID.Hash
			latestAppHash = latestBlockMeta.Header.AppHash
			latestBlockTimeNano = latestBlockMeta.Header.Time.UnixNano()
		}
	}

	// Return the very last voting power, not the voting power of this validator
	// during the last block.
	var votingPower int64
	if val := env.validatorAtHeight(env.latestUncommittedHeight()); val != nil {
		votingPower = val.VotingPower
	}
	// Legacy relayers query status for the latest height before fetching commits.
	pubKey := env.PubKey
	if key, ok := pubKey.(mldsa65.PairedPubKey); ok && key.LegacyEnabled(latestHeight) {
		pubKey = key.Legacy()
	}

	catchingUp := env.ConsensusReactor.WaitSync()

	return &ctypes.ResultStatus{
		NodeInfo: env.P2PTransport.NodeInfo().(p2p.DefaultNodeInfo),
		SyncInfo: ctypes.SyncInfo{
			LatestBlockHash:     latestBlockHash,
			LatestAppHash:       latestAppHash,
			LatestBlockHeight:   latestHeight,
			LatestBlockTime:     time.Unix(0, latestBlockTimeNano),
			EarliestBlockHash:   earliestBlockHash,
			EarliestAppHash:     earliestAppHash,
			EarliestBlockHeight: earliestBlockHeight,
			EarliestBlockTime:   time.Unix(0, earliestBlockTimeNano),
			CatchingUp:          catchingUp,
		},
		ValidatorInfo: ctypes.ValidatorInfo{
			Address:     env.PubKey.Address(),
			PubKey:      pubKey,
			VotingPower: votingPower,
		},
	}, nil
}

// fastValidatorLoader is implemented by state stores that can return a
// ValidatorSet without advancing proposer priorities from the last stored
// checkpoint (see LoadValidatorsFast in state/store.go). It is not part of
// sm.Store, so other Store implementations fall back to LoadValidators.
type fastValidatorLoader interface {
	LoadValidatorsFast(int64) (*types.ValidatorSet, error)
}

// validatorAtHeight returns this node's validator entry at height h, or nil.
// Only the address and voting power are read, so proposer priorities are not
// needed: when the store supports it, skip the per-height priority replay
// that LoadValidators does for heights without a stored validator set.
func (env *Environment) validatorAtHeight(h int64) *types.Validator {
	var (
		valsWithH *types.ValidatorSet
		err       error
	)
	if fast, ok := env.StateStore.(fastValidatorLoader); ok {
		valsWithH, err = fast.LoadValidatorsFast(h)
	} else {
		valsWithH, err = env.StateStore.LoadValidators(h)
	}
	if err != nil {
		return nil
	}
	privValAddress := env.PubKey.Address()
	_, val := valsWithH.GetByAddress(privValAddress)
	return val
}
