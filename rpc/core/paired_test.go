package core

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/internal/test"
	cmtjson "github.com/cometbft/cometbft/libs/json"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/mempool"
	"github.com/cometbft/cometbft/p2p"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	rpchttp "github.com/cometbft/cometbft/rpc/client/http"
	"github.com/cometbft/cometbft/rpc/jsonrpc/server"
	"github.com/cometbft/cometbft/state/mocks"
	"github.com/cometbft/cometbft/types"
)

type statusTransport struct{ transport }

func (statusTransport) NodeInfo() p2p.NodeInfo { return p2p.DefaultNodeInfo{} }

func TestPairedRPC(t *testing.T) {
	const disableHeight int64 = 10
	var paired, legacy []*types.Validator
	signers := make(map[string]types.MockPV)
	edSigners := make(map[string]types.MockPV)
	for _, power := range []int64{8, 1, 1} {
		pq, err := mldsa65.GenPrivKey()
		require.NoError(t, err)
		ed := ed25519.GenPrivKey()
		key, err := mldsa65.NewPairedPrivKey(pq, ed, disableHeight)
		require.NoError(t, err)
		address := key.PubKey().Address().String()
		signers[address] = types.NewMockPVWithParams(key, false, false)
		edSigners[address] = types.NewMockPVWithParams(ed, false, false)
		paired = append(paired, types.NewValidator(key.PubKey(), power))
		legacy = append(legacy, types.NewValidator(ed.PubKey(), power))
	}
	pqVals, edVals := types.NewValidatorSet(paired), types.NewValidatorSet(legacy)
	params := types.DefaultConsensusParams()
	for _, tc := range []struct {
		name          string
		height        int64
		current, next *types.ValidatorSet
		signers       map[string]types.MockPV
	}{
		{"before activation", 8, edVals, pqVals, edSigners},
		{"paired", 9, pqVals, pqVals, signers},
		{"disabled", 10, pqVals, pqVals, signers},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := tc.height
			hp := params.HashedParams(tc.current, tc.next)
			require.NotNil(t, hp)
			header := test.MakeHeader(t, &types.Header{
				Height:             h,
				Time:               test.DefaultTestTime.Add(time.Duration(h) * time.Second),
				ValidatorsHash:     tc.current.HashForHeight(h),
				NextValidatorsHash: tc.next.HashForHeight(h + 1),
				ConsensusHash:      types.HashConsensusParams(hp),
			})
			blockID := test.MakeBlockIDWithHash(header.Hash())
			// Include one vote for the block, one nil vote and one absent signer.
			makeCommit := func(pvs map[string]types.MockPV) *types.Commit {
				sigs := []types.CommitSig{{}, {}, types.NewCommitSigAbsent()}
				for i, id := range []types.BlockID{blockID, {}} {
					signer := pvs[tc.current.Validators[i].Address.String()]
					vote := types.MakeVoteNoError(t, signer, header.ChainID, int32(i), h, 1, cmtproto.PrecommitType, id, header.Time)
					sigs[i] = vote.CommitSig()
				}
				return &types.Commit{Height: h, Round: 1, BlockID: blockID, Signatures: sigs}
			}
			native := makeCommit(tc.signers)
			expectedCommit, expectedVals := native, pqVals
			if h < disableHeight {
				expectedCommit, expectedVals = makeCommit(edSigners), edVals
			}
			nativeHash := native.Hash()
			blocks, states := new(mocks.BlockStore), new(mocks.Store)
			blocks.On("Base").Return(int64(1))
			latest := blocks.On("Height").Return(disableHeight)
			meta := blocks.On("LoadBlockMeta", h).Return(&types.BlockMeta{Header: *header})
			if h == disableHeight {
				blocks.On("LoadSeenCommit", h).Return(native)
			} else {
				blocks.On("LoadBlockCommit", h).Return(native)
			}
			states.On("LoadValidators", h).Return(tc.current, nil)
			states.On("LoadValidators", h+1).Return(tc.next, nil)
			states.On("LoadConsensusParams", h).Return(*params, nil)
			env := Environment{
				BlockStore: blocks, StateStore: states, ConsensusReactor: &mempool.NopMempoolReactor{},
				P2PTransport: statusTransport{}, PubKey: tc.current.Validators[0].PubKey,
			}
			result, err := env.Commit(nil, &h)
			require.NoError(t, err)
			require.Equal(t, expectedCommit.Hash(), result.Commit.Hash(), "must not reuse a cached native hash")
			require.Equal(t, nativeHash, native.Hash())

			mux := http.NewServeMux()
			server.RegisterRPCFuncs(mux, env.GetRoutes(), log.NewNopLogger())
			srv := httptest.NewServer(mux)
			defer srv.Close()
			client, err := rpchttp.New(srv.URL, "/websocket")
			require.NoError(t, err)

			view, err := client.Commit(t.Context(), &h)
			require.NoError(t, err)
			require.Equal(t, h < disableHeight, view.CanonicalCommit)
			require.Equal(t, header.Hash(), view.Hash())
			require.Nil(t, view.HashedParams)
			expected := types.SignedHeader{Header: header, Commit: expectedCommit}
			want, err := expected.ToProto().Marshal()
			require.NoError(t, err)
			got, err := view.ToProto().Marshal()
			require.NoError(t, err)
			require.Equal(t, want, got)
			require.NoError(t, expectedVals.VerifyCommit(header.ChainID, blockID, h, view.Commit))
			bz, err := cmtjson.Marshal(view)
			require.NoError(t, err)
			require.NotContains(t, string(bz), "legacy_signature")
			require.NotContains(t, string(bz), "hashed_params")

			pqView, err := client.PQCommit(t.Context(), &h)
			require.NoError(t, err)
			require.Equal(t, view.CanonicalCommit, pqView.CanonicalCommit)
			require.Equal(t, header.Hash(), pqView.Hash())
			require.Equal(t, hp, pqView.HashedParams)
			require.Equal(t, nativeHash, pqView.Commit.Hash())
			require.NoError(t, pqView.ValidateValidatorSet(tc.current))
			require.NoError(t, tc.current.VerifyCommit(header.ChainID, blockID, h, pqView.Commit))

			page, size := 2, 1
			vals, err := client.Validators(t.Context(), &h, &page, &size)
			require.NoError(t, err)
			pq, err := client.PQValidators(t.Context(), &h, &page, &size)
			require.NoError(t, err)
			require.Equal(t, 1, vals.Count)
			require.Equal(t, 3, vals.Total)
			require.Equal(t, 1, pq.Count)
			require.Equal(t, 3, pq.Total)
			require.Equal(t, vals.Validators[0].Address, pq.Validators[0].Address)
			require.True(t, expectedVals.Validators[1].PubKey.Equals(vals.Validators[0].PubKey))
			require.True(t, tc.current.Validators[1].PubKey.Equals(pq.Validators[0].PubKey))

			latest.Return(h)
			blocks.On("LoadBaseMeta").Return(nil)
			status, err := client.Status(t.Context())
			require.NoError(t, err)
			require.True(t, expectedVals.Validators[0].PubKey.Equals(status.ValidatorInfo.PubKey))

			latest.Return(disableHeight)
			meta.Return(&types.BlockMeta{Header: types.Header{Height: h}})
			_, err = env.PQCommit(nil, &h)
			require.ErrorContains(t, err, "consensus hash")
		})
	}
}
