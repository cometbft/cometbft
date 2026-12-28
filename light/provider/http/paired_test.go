package http_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/abci/example/kvstore"
	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/light"
	lighthttp "github.com/cometbft/cometbft/light/provider/http"
	"github.com/cometbft/cometbft/privval"
	rpchttp "github.com/cometbft/cometbft/rpc/client/http"
	rpctest "github.com/cometbft/cometbft/rpc/test"
	"github.com/cometbft/cometbft/state"
	"github.com/cometbft/cometbft/statesync"
	"github.com/cometbft/cometbft/types"
)

// Exercise a real signing node, the persisted commits and both RPC views
// across the last dual-signed height and the first ML-DSA-only height.
func TestPairedProvider(t *testing.T) {
	cfg := rpctest.GetConfig(true)
	doc, err := types.GenesisDocFromFile(cfg.GenesisFile())
	require.NoError(t, err)
	pq, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	key, err := mldsa65.NewPairedPrivKey(pq, ed25519.GenPrivKey(), 4)
	require.NoError(t, err)
	privval.NewFilePV(key, cfg.PrivValidatorKeyFile(), cfg.PrivValidatorStateFile()).Save()
	doc.ConsensusParams.Validator.PubKeyTypes = []string{mldsa65.PairedKeyType}
	doc.ConsensusParams.ABCI.VoteExtensionsEnableHeight = 1
	doc.Validators = []types.GenesisValidator{{PubKey: key.PubKey(), Power: 10}}
	require.NoError(t, doc.SaveAs(cfg.GenesisFile()))

	node := rpctest.StartTendermint(kvstore.NewInMemoryApplication(), rpctest.SuppressStdout)
	defer rpctest.StopTendermint(node)
	ctx := t.Context()
	rpc, err := rpchttp.New(cfg.RPC.ListenAddress, "/websocket")
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		status, err := rpc.Status(ctx)
		return err == nil && status.SyncInfo.LatestBlockHeight >= 5
	}, 15*time.Second, 100*time.Millisecond)
	native, err := lighthttp.NewPaired(doc.ChainID, cfg.RPC.ListenAddress)
	require.NoError(t, err)
	legacy := lighthttp.NewWithClient(doc.ChainID, rpc)
	var prev *types.LightBlock
	for h := int64(2); h <= 4; h++ {
		lb, err := native.LightBlock(ctx, h)
		require.NoError(t, err)
		require.NoError(t, lb.ValidatorSet.VerifyCommit(doc.ChainID, lb.Commit.BlockID, h, lb.Commit))
		require.Len(t, lb.Commit.Signatures[0].Signature, mldsa65.SignatureSize)
		if prev != nil {
			require.NoError(t, light.VerifyAdjacent(prev.SignedHeader, lb.SignedHeader, lb.ValidatorSet, time.Hour, time.Now(), time.Minute))
		}
		prev = lb
		if h < 4 {
			ed, err := legacy.LightBlock(ctx, h)
			require.NoError(t, err)
			require.Equal(t, ed.Hash(), lb.Hash())
			require.Nil(t, ed.HashedParams)
			require.Len(t, ed.Commit.Signatures[0].Signature, ed25519.SignatureSize)
			require.NoError(t, ed.ValidatorSet.VerifyCommit(doc.ChainID, ed.Commit.BlockID, h, ed.Commit))
		} else {
			require.Empty(t, lb.Commit.Signatures[0].LegacySignature)
		}
	}

	// Use the same local node for both connections to test state reconstruction
	// without relying on any external providers.
	checkpoint, err := native.LightBlock(ctx, 2)
	require.NoError(t, err)
	syncer, err := statesync.NewLightClientStateProvider(ctx, doc.ChainID, state.InitStateVersion,
		doc.InitialHeight, []string{cfg.RPC.ListenAddress, cfg.RPC.ListenAddress},
		light.TrustOptions{Period: time.Hour, Height: 2, Hash: checkpoint.Hash(), RequirePaired: true}, log.NewNopLogger())
	require.NoError(t, err)
	restored, err := syncer.State(ctx, 2)
	require.NoError(t, err)
	require.True(t, restored.LastValidators.IsPaired())
	require.True(t, restored.Validators.IsPaired())
	require.True(t, restored.NextValidators.IsPaired())
	commit, err := syncer.Commit(ctx, 2)
	require.NoError(t, err)
	require.Equal(t, checkpoint.Commit.Hash(), commit.Hash())
}
