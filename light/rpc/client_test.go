package rpc

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	dbm "github.com/cometbft/cometbft-db"

	cmttest "github.com/cometbft/cometbft/internal/test"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/light"
	"github.com/cometbft/cometbft/light/provider"
	mockp "github.com/cometbft/cometbft/light/provider/mock"
	dbs "github.com/cometbft/cometbft/light/store/db"
	rpcmocks "github.com/cometbft/cometbft/rpc/client/mocks"
	ctypes "github.com/cometbft/cometbft/rpc/core/types"
	"github.com/cometbft/cometbft/types"
)

// fakeLightClient models light.Client's store behavior: TrustedLightBlock only
// succeeds for heights explicitly verified and stored, whereas
// VerifyLightBlockAtHeight verifies on demand and persists the requested height.
type fakeLightClient struct {
	blocks        map[int64]*types.LightBlock
	trusted       map[int64]*types.LightBlock
	latestTrusted int64
	verifiedOrder []int64
}

func newFakeLightClient(blocks map[int64]*types.LightBlock, initialTrusted ...int64) *fakeLightClient {
	flc := &fakeLightClient{
		blocks:  blocks,
		trusted: make(map[int64]*types.LightBlock),
	}
	for _, h := range initialTrusted {
		flc.trusted[h] = blocks[h]
		if h > flc.latestTrusted {
			flc.latestTrusted = h
		}
	}
	return flc
}

func (f *fakeLightClient) ChainID() string {
	return cmttest.DefaultTestChainID
}

func (f *fakeLightClient) Update(_ context.Context, _ time.Time) (*types.LightBlock, error) {
	return f.trusted[f.latestTrusted], nil
}

func (f *fakeLightClient) TrustedLightBlock(height int64) (*types.LightBlock, error) {
	if height > f.latestTrusted {
		return nil, fmt.Errorf("unverified header/valset requested (latest: %d)", f.latestTrusted)
	}
	lb, ok := f.trusted[height]
	if !ok {
		return nil, fmt.Errorf("light block not found at height %d", height)
	}
	return lb, nil
}

func (f *fakeLightClient) VerifyLightBlockAtHeight(_ context.Context, height int64, _ time.Time) (*types.LightBlock, error) {
	if height <= 0 {
		return nil, errors.New("negative or zero height")
	}
	f.verifiedOrder = append(f.verifiedOrder, height)
	if lb, ok := f.trusted[height]; ok {
		return lb, nil
	}
	lb, ok := f.blocks[height]
	if !ok {
		return nil, fmt.Errorf("light block not found at height %d", height)
	}
	f.trusted[height] = lb
	if height > f.latestTrusted {
		f.latestTrusted = height
	}
	return lb, nil
}

func makeSignedChain(t *testing.T, count int64, baseTime time.Time) (
	map[int64]*types.SignedHeader,
	map[int64]*types.ValidatorSet,
	map[int64]*types.LightBlock,
	map[int64]*types.BlockMeta,
) {
	t.Helper()
	ctx := context.Background()
	valSet, privVals := cmttest.ValidatorSet(ctx, t, 3, 10)

	headers := make(map[int64]*types.SignedHeader, count)
	valSets := make(map[int64]*types.ValidatorSet, count)
	lightBlocks := make(map[int64]*types.LightBlock, count)
	metas := make(map[int64]*types.BlockMeta, count)

	var lastBlockID types.BlockID
	for h := int64(1); h <= count; h++ {
		header := cmttest.MakeHeader(t, &types.Header{
			Height:             h,
			Time:               baseTime.Add(time.Duration(h) * time.Second),
			LastBlockID:        lastBlockID,
			ValidatorsHash:     valSet.Hash(),
			NextValidatorsHash: valSet.Hash(),
		})
		blockID := cmttest.MakeBlockIDWithHash(header.Hash())
		commit, err := cmttest.MakeCommit(blockID, h, 0, valSet, privVals, header.ChainID, header.Time)
		require.NoError(t, err)

		sh := &types.SignedHeader{Header: header, Commit: commit}
		lb := &types.LightBlock{SignedHeader: sh, ValidatorSet: valSet}
		require.NoError(t, lb.ValidateBasic(header.ChainID))

		meta := &types.BlockMeta{
			BlockID:   blockID,
			BlockSize: 1,
			Header:    *header,
			NumTxs:    0,
		}
		require.NoError(t, meta.ValidateBasic())

		headers[h] = sh
		valSets[h] = valSet
		lightBlocks[h] = lb
		metas[h] = meta
		lastBlockID = blockID
	}

	return headers, valSets, lightBlocks, metas
}

func TestClient_BlockchainInfo(t *testing.T) {
	baseTime := time.Now().Add(-10 * time.Minute)
	headers, valSets, lightBlocks, metas := makeSignedChain(t, 8, baseTime)

	descendingMetas := func(minH, maxH int64) []*types.BlockMeta {
		out := make([]*types.BlockMeta, 0, maxH-minH+1)
		for h := maxH; h >= minH; h-- {
			out = append(out, metas[h])
		}
		return out
	}

	t.Run("verifies heights above latest trusted height in ascending order", func(t *testing.T) {
		flc := newFakeLightClient(lightBlocks, 1)
		next := &rpcmocks.Client{}
		next.On("BlockchainInfo", mock.Anything, int64(2), int64(4)).Return(&ctypes.ResultBlockchainInfo{
			LastHeight: 4,
			BlockMetas: descendingMetas(2, 4),
		}, nil)

		c := NewClient(next, flc)
		res, err := c.BlockchainInfo(context.Background(), 2, 4)
		require.NoError(t, err)
		require.Len(t, res.BlockMetas, 3)
		require.Equal(t, []int64{2, 3, 4}, flc.verifiedOrder)
	})

	t.Run("verifies intermediate skipped heights not present in trusted store", func(t *testing.T) {
		// Trusted store holds 1 and 4 (height 3 was skipped by bisection).
		flc := newFakeLightClient(lightBlocks, 1, 4)
		next := &rpcmocks.Client{}
		next.On("BlockchainInfo", mock.Anything, int64(2), int64(4)).Return(&ctypes.ResultBlockchainInfo{
			LastHeight: 4,
			BlockMetas: descendingMetas(2, 4),
		}, nil)

		c := NewClient(next, flc)
		res, err := c.BlockchainInfo(context.Background(), 2, 4)
		require.NoError(t, err)
		require.Len(t, res.BlockMetas, 3)
		require.Equal(t, []int64{2, 3, 4}, flc.verifiedOrder)
	})

	t.Run("empty block metas succeeds", func(t *testing.T) {
		flc := newFakeLightClient(lightBlocks, 1)
		next := &rpcmocks.Client{}
		next.On("BlockchainInfo", mock.Anything, int64(1), int64(1)).Return(&ctypes.ResultBlockchainInfo{
			LastHeight: 1,
			BlockMetas: nil,
		}, nil)

		c := NewClient(next, flc)
		res, err := c.BlockchainInfo(context.Background(), 1, 1)
		require.NoError(t, err)
		require.Empty(t, res.BlockMetas)
		require.Empty(t, flc.verifiedOrder)
	})

	t.Run("rejects mismatched block meta header hash", func(t *testing.T) {
		flc := newFakeLightClient(lightBlocks, 1)
		forgedHeader := cmttest.MakeHeader(t, &types.Header{
			Height:             2,
			Time:               baseTime.Add(2 * time.Second),
			ValidatorsHash:     valSets[2].Hash(),
			NextValidatorsHash: valSets[2].Hash(),
		})
		forgedMeta := &types.BlockMeta{
			BlockID:   cmttest.MakeBlockIDWithHash(forgedHeader.Hash()),
			BlockSize: 1,
			Header:    *forgedHeader,
		}
		require.NoError(t, forgedMeta.ValidateBasic())

		next := &rpcmocks.Client{}
		next.On("BlockchainInfo", mock.Anything, int64(2), int64(2)).Return(&ctypes.ResultBlockchainInfo{
			LastHeight: 2,
			BlockMetas: []*types.BlockMeta{forgedMeta},
		}, nil)

		c := NewClient(next, flc)
		_, err := c.BlockchainInfo(context.Background(), 2, 2)
		require.ErrorContains(t, err, "does not match with trusted header")
	})

	t.Run("real skipping light client handles skipped and newer heights", func(t *testing.T) {
		ctx := context.Background()
		primary := mockp.New(cmttest.DefaultTestChainID, headers, valSets)
		lc, err := light.NewClient(
			ctx,
			cmttest.DefaultTestChainID,
			light.TrustOptions{
				Period: 24 * time.Hour,
				Height: 1,
				Hash:   lightBlocks[1].Hash(),
			},
			primary,
			[]provider.Provider{primary},
			dbs.New(dbm.NewMemDB(), cmttest.DefaultTestChainID),
			light.SkippingVerification(light.DefaultTrustLevel),
			light.Logger(log.TestingLogger()),
		)
		require.NoError(t, err)

		// Jump to height 5 via skipping verification; heights 2..4 are not stored.
		_, err = lc.VerifyLightBlockAtHeight(ctx, 5, time.Now())
		require.NoError(t, err)
		_, err = lc.TrustedLightBlock(3)
		require.Error(t, err)

		next := &rpcmocks.Client{}
		next.On("BlockchainInfo", mock.Anything, int64(2), int64(7)).Return(&ctypes.ResultBlockchainInfo{
			LastHeight: 7,
			BlockMetas: descendingMetas(2, 7),
		}, nil)

		c := NewClient(next, lc)
		res, err := c.BlockchainInfo(ctx, 2, 7)
		require.NoError(t, err)
		require.Len(t, res.BlockMetas, 6)
		require.Equal(t, int64(7), res.BlockMetas[0].Header.Height)
		require.Equal(t, int64(2), res.BlockMetas[len(res.BlockMetas)-1].Header.Height)
	})
}
