package state

import (
	mempl "github.com/cometbft/cometbft/mempool"
	"github.com/cometbft/cometbft/types"
)

// TxPreCheck returns a function to filter transactions before processing.
// The function limits the size of a transaction to the block's maximum data size.
func TxPreCheck(state State) mempl.PreCheckFunc {
	maxBytes := state.ConsensusParams.Block.MaxBytes
	if maxBytes == -1 {
		maxBytes = int64(types.MaxBlockSizeBytes)
	}
	maxDataBytes := types.MaxDataBytesNoEvidenceForCommit(maxBytes, maxNextCommitBytes(state))
	return mempl.PreCheckMaxBytes(maxDataBytes)
}

// maxNextCommitBytes returns the largest commit that a block built on state, or
// on one of the next states, can carry. The next block carries the commit of
// LastValidators; the blocks after it carry the commits of Validators and
// NextValidators. Each commit is sized by the key types its validators sign
// with. The mempool filter is rebuilt after every block, so these three sets
// cover a transaction that waits for a later block.
func maxNextCommitBytes(state State) int64 {
	var maxBytes int64
	for _, vals := range []*types.ValidatorSet{state.LastValidators, state.Validators, state.NextValidators} {
		maxBytes = max(maxBytes, types.MaxCommitBytesForValidators(vals))
	}
	return maxBytes
}

// TxPostCheck returns a function to filter transactions after processing.
// The function limits the gas wanted by a transaction to the block's maximum total gas.
func TxPostCheck(state State) mempl.PostCheckFunc {
	return mempl.PostCheckMaxGas(state.ConsensusParams.Block.MaxGas)
}
