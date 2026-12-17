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
	return mempl.PreCheckMaxBytes(state.maxDataBytes(maxBytes, 0))
}

// The last commit is signed at the preceding height. Account for its
// attachments even in the first block after the compatibility window closes.
func (state State) maxDataBytes(maxBytes, evidenceBytes int64) int64 {
	if state.LastValidators.IsPaired() {
		return state.LastValidators.MaxDataBytes(maxBytes, evidenceBytes, state.LastBlockHeight)
	}
	return types.MaxDataBytes(maxBytes, evidenceBytes, state.Validators.Size())
}

// TxPostCheck returns a function to filter transactions after processing.
// The function limits the gas wanted by a transaction to the block's maximum total gas.
func TxPostCheck(state State) mempl.PostCheckFunc {
	return mempl.PostCheckMaxGas(state.ConsensusParams.Block.MaxGas)
}
