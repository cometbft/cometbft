package state

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/crypto/tmhash"
	"github.com/cometbft/cometbft/internal/test"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

func TestPairedActivation(t *testing.T) {
	ed := ed25519.GenPrivKey()
	pq, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	paired, err := mldsa65.NewPairedPrivKey(pq, ed, 5)
	require.NoError(t, err)
	params := types.DefaultConsensusParams()
	params.Validator.PubKeyTypes = []string{ed25519.KeyType, mldsa65.PairedKeyType}
	doc := &types.GenesisDoc{
		ChainID: "migration", ConsensusParams: params, GenesisTime: test.DefaultTestTime,
		Validators: []types.GenesisValidator{{PubKey: ed.PubKey(), Power: 10}},
	}
	state, err := MakeGenesisState(doc)
	require.NoError(t, err)
	oldRoot := state.Validators.Hash()
	newRoot := types.NewValidatorSet([]*types.Validator{types.NewValidator(paired.PubKey(), 10)}).Hash()
	commit := &types.Commit{}
	for h := int64(1); h <= 6; h++ {
		block, err := state.MakeBlock(h, nil, commit, nil, ed.PubKey().Address())
		require.NoError(t, err)
		require.NoError(t, state.ValidateBlock(block))
		require.Equal(t, h >= 3, state.Validators.IsPaired())
		require.Equal(t, h >= 2, state.NextValidators.IsPaired())

		want := &cmtproto.HashedParams{BlockMaxBytes: params.Block.MaxBytes, BlockMaxGas: params.Block.MaxGas}
		if h >= 2 {
			want.PQValidatorsHash = newRoot
			if h == 2 {
				want.PQValidatorsHash = oldRoot
			}
			want.PQNextValidatorsHash = newRoot
		}
		data, err := want.Marshal()
		require.NoError(t, err)
		require.EqualValues(t, tmhash.Sum(data), block.ConsensusHash)
		if h < 5 {
			require.EqualValues(t, oldRoot, block.ValidatorsHash)
		} else {
			require.EqualValues(t, newRoot, block.ValidatorsHash)
		}
		if h < 4 {
			require.EqualValues(t, oldRoot, block.NextValidatorsHash)
		} else {
			require.EqualValues(t, newRoot, block.NextValidatorsHash)
		}

		if h >= 2 {
			root := block.ConsensusHash
			block.ConsensusHash = params.Hash()
			require.ErrorContains(t, state.ValidateBlock(block), "ConsensusHash")
			block.ConsensusHash = root
		}
		id := test.MakeBlockIDWithHash(block.Hash())
		signer := types.NewMockPVWithParams(ed, false, false)
		if h >= 3 {
			signer = types.NewMockPVWithParams(paired, false, false)
		}
		vote := types.MakeVoteNoError(t, signer, doc.ChainID, 0, h, 0, cmtproto.PrecommitType, id, block.Time.Add(time.Second))
		commit = &types.Commit{Height: h, BlockID: id, Signatures: []types.CommitSig{vote.CommitSig()}}
		resp := &abci.ResponseFinalizeBlock{}
		if h == 1 {
			resp.ValidatorUpdates = []abci.ValidatorUpdate{types.TM2PB.NewValidatorUpdate(paired.PubKey(), 10)}
			require.NoError(t, validateValidatorUpdates(resp.ValidatorUpdates, params.Validator))
			require.Error(t, validateValidatorUpdates(resp.ValidatorUpdates, types.DefaultValidatorParams()))
		}
		if h == 4 {
			restarted, err := mldsa65.NewPairedPrivKey(pq, ed, 0)
			require.NoError(t, err)
			_, err = updateState(state, id, &block.Header, resp, []*types.Validator{types.NewValidator(restarted.PubKey(), 10)})
			require.ErrorContains(t, err, "cannot re-enable")
		}
		updates, err := types.PB2TM.ValidatorUpdates(resp.ValidatorUpdates)
		require.NoError(t, err)
		state, err = updateState(state, id, &block.Header, resp, updates)
		require.NoError(t, err)
		pb, err := state.ToProto()
		require.NoError(t, err)
		restored, err := FromProto(pb)
		require.NoError(t, err)
		state = *restored
	}
}
