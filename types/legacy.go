package types

import (
	"slices"

	"github.com/cometbft/cometbft/crypto/mldsa65"
)

// LegacyValidator returns the validator as represented in the header at height.
// Its address, voting power and position in the validator set do not change.
func (v *Validator) LegacyValidator(height int64) *Validator {
	key, ok := v.PubKey.(mldsa65.PairedPubKey)
	if !ok || !key.LegacyEnabled(height) {
		return v
	}
	legacy := v.Copy()
	legacy.PubKey = key.Legacy()
	return legacy
}

// LegacyCommit projects a verified commit for Ed25519 light clients. Consensus
// requires an attachment for every non-absent paired precommit during the
// compatibility window. Outside that window the original commit is returned.
func (commit *Commit) LegacyCommit() *Commit {
	if commit == nil {
		return nil
	}
	view := commit
	for i, sig := range commit.Signatures {
		if len(sig.LegacySignature) == 0 {
			continue
		}
		if view == commit {
			// The signatures change, so don't copy the memoized native hash.
			view = &Commit{
				Height:     commit.Height,
				Round:      commit.Round,
				BlockID:    commit.BlockID,
				Signatures: slices.Clone(commit.Signatures),
			}
		}
		view.Signatures[i].Signature = sig.LegacySignature
		view.Signatures[i].LegacySignature = nil
	}
	return view
}
