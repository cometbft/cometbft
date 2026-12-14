package rpc_test

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/internal/test"
	"github.com/cometbft/cometbft/light/rpc"
	"github.com/cometbft/cometbft/light/rpc/mocks"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	rpcmocks "github.com/cometbft/cometbft/rpc/client/mocks"
	ctypes "github.com/cometbft/cometbft/rpc/core/types"
	"github.com/cometbft/cometbft/types"
)

func TestPairedLightRPC(t *testing.T) {
	ctx := t.Context()
	key, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	ed := ed25519.GenPrivKey()
	pair, err := mldsa65.NewPairedPrivKey(key, ed, 0)
	require.NoError(t, err)
	vals := types.NewValidatorSet([]*types.Validator{types.NewValidator(pair.PubKey(), 1)})
	legacy := types.NewValidatorSet([]*types.Validator{types.NewValidator(ed.PubKey(), 1)})
	h := int64(9)
	params := types.DefaultConsensusParams()
	hp := params.HashedParams(vals, vals)
	header := test.MakeHeader(t, &types.Header{Height: h, ValidatorsHash: legacy.Hash(), NextValidatorsHash: legacy.Hash(),
		ConsensusHash: types.HashConsensusParams(hp)})
	id := test.MakeBlockIDWithHash(header.Hash())
	pv := types.NewMockPVWithParams(pair, false, false)
	vote := types.MakeVoteNoError(t, pv, header.ChainID, 0, h, 0, cmtproto.PrecommitType, id, header.Time)
	commit := &types.Commit{Height: h, BlockID: id, Signatures: []types.CommitSig{vote.CommitSig()}}
	block := &types.LightBlock{
		SignedHeader: &types.SignedHeader{Header: header, Commit: commit, HashedParams: hp},
		ValidatorSet: vals,
	}
	lc := mocks.NewLightClient(t)
	lc.On("VerifyLightBlockAtHeight", ctx, h, mock.Anything).Return(block, nil)
	next := new(rpcmocks.Client)
	result := &ctypes.ResultConsensusParams{BlockHeight: h, ConsensusParams: *params}
	next.On("ConsensusParams", ctx, &h).Return(result, nil)
	client := rpc.NewClient(next, lc)
	_, err = client.ConsensusParams(ctx, &h)
	require.NoError(t, err)
	result.ConsensusParams.Block.MaxGas++
	_, err = client.ConsensusParams(ctx, &h)
	require.ErrorContains(t, err, "params hash")
	require.Equal(t, params.Block.MaxGas, hp.BlockMaxGas)

	projected, err := client.Commit(ctx, &h)
	require.NoError(t, err)
	require.Nil(t, projected.HashedParams)
	require.NoError(t, legacy.VerifyCommit(header.ChainID, id, h, projected.Commit))
	projectedVals, err := client.Validators(ctx, &h, nil, nil)
	require.NoError(t, err)
	require.True(t, ed.PubKey().Equals(projectedVals.Validators[0].PubKey))
	lc.On("Update", ctx, mock.Anything).Return(nil, nil)
	lc.On("TrustedLightBlock", int64(0)).Return(block, nil)
	native, err := client.PQCommit(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, hp, native.HashedParams)
	require.NoError(t, vals.VerifyCommit(header.ChainID, id, h, native.Commit))
	nativeVals, err := client.PQValidators(ctx, &h, nil, nil)
	require.NoError(t, err)
	require.True(t, pair.PubKey().Equals(nativeVals.Validators[0].PubKey))

	// The primary quorum alone does not prove that the legacy attachment is valid.
	block.Commit.Signatures[0].LegacySignature = nil
	_, err = client.Commit(ctx, &h)
	require.Error(t, err)
	// A legacy provider cannot supply a PQ certificate.
	block.ValidatorSet = legacy
	block.SignedHeader = &projected.SignedHeader
	_, err = client.PQCommit(ctx, &h)
	require.Error(t, err)
	_, err = client.PQValidators(ctx, &h, nil, nil)
	require.Error(t, err)
}
