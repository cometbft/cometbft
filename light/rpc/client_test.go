package rpc_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto/tmhash"
	lrpc "github.com/cometbft/cometbft/light/rpc"
	lcmock "github.com/cometbft/cometbft/light/rpc/mocks"
	rpcmock "github.com/cometbft/cometbft/rpc/client/mocks"
	ctypes "github.com/cometbft/cometbft/rpc/core/types"
	"github.com/cometbft/cometbft/types"
)

func testHeader(height int64) types.Header {
	return types.Header{
		ChainID: "test-chain",
		Height:  height,
		Time:    time.Unix(1_700_000_000+height, 0).UTC(),
		// Header.Hash is nil without a validators hash.
		ValidatorsHash: tmhash.Sum([]byte("validators")),
	}
}

func testBlockMeta(h types.Header) *types.BlockMeta {
	return &types.BlockMeta{
		BlockID: types.BlockID{
			Hash: h.Hash(),
			PartSetHeader: types.PartSetHeader{
				Total: 1,
				Hash:  tmhash.Sum([]byte("parts")),
			},
		},
		Header: h,
	}
}

func testLightBlock(h types.Header) *types.LightBlock {
	return &types.LightBlock{SignedHeader: &types.SignedHeader{Header: &h}}
}

// The RPC returns block metas in descending height order. The light client
// must verify every returned height, including the ones it has not stored
// yet, instead of only the lowest one.
func TestBlockchainInfoVerifiesEveryHeight(t *testing.T) {
	headers := []types.Header{testHeader(3), testHeader(2), testHeader(1)}

	next := &rpcmock.Client{}
	next.On("BlockchainInfo", mock.Anything, int64(1), int64(3)).Return(&ctypes.ResultBlockchainInfo{
		LastHeight: 3,
		BlockMetas: []*types.BlockMeta{
			testBlockMeta(headers[0]),
			testBlockMeta(headers[1]),
			testBlockMeta(headers[2]),
		},
	}, nil)

	// The light client verifies (and stores) only the heights it is asked
	// for; TrustedLightBlock fails for any height it has not stored.
	lc := &lcmock.LightClient{}
	var verified []int64
	for _, h := range headers {
		lc.On("VerifyLightBlockAtHeight", mock.Anything, h.Height, mock.Anything).
			Run(func(args mock.Arguments) { verified = append(verified, args.Get(1).(int64)) }).
			Return(testLightBlock(h), nil)
	}
	lc.On("TrustedLightBlock", mock.Anything).Return(nil, assert.AnError).Maybe()

	c := lrpc.NewClient(next, lc)
	res, err := c.BlockchainInfo(context.Background(), 1, 3)
	require.NoError(t, err)
	require.Len(t, res.BlockMetas, 3)
	assert.Equal(t, []int64{1, 2, 3}, verified)
	lc.AssertExpectations(t)
}

func TestBlockchainInfoRejectsMismatchedHeader(t *testing.T) {
	h := testHeader(1)
	other := testHeader(1)
	other.ChainID = "other-chain"

	next := &rpcmock.Client{}
	next.On("BlockchainInfo", mock.Anything, int64(1), int64(1)).Return(&ctypes.ResultBlockchainInfo{
		LastHeight: 1,
		BlockMetas: []*types.BlockMeta{testBlockMeta(h)},
	}, nil)
	lc := &lcmock.LightClient{}
	lc.On("VerifyLightBlockAtHeight", mock.Anything, int64(1), mock.Anything).Return(testLightBlock(other), nil)

	_, err := lrpc.NewClient(next, lc).BlockchainInfo(context.Background(), 1, 1)
	require.ErrorContains(t, err, "does not match with trusted header")
}
