package light_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	dbm "github.com/cometbft/cometbft-db"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/internal/test"
	"github.com/cometbft/cometbft/light"
	"github.com/cometbft/cometbft/light/provider"
	mockp "github.com/cometbft/cometbft/light/provider/mock"
	dbs "github.com/cometbft/cometbft/light/store/db"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

func pairKey(t *testing.T, legacy ed25519.PrivKey) mldsa65.PairedPrivKey {
	t.Helper()
	pq, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	key, err := mldsa65.NewPairedPrivKey(pq, legacy, 0)
	require.NoError(t, err)
	return key
}

func pairedBlock(t *testing.T, h int64, current, next privKeys, last types.BlockID) *types.LightBlock {
	t.Helper()
	vs, nextVS := current.ToValidators(1, 0), next.ToValidators(1, 0)
	hp := types.DefaultConsensusParams().HashedParams(vs, nextVS)
	header := genHeader(chainID, h, bTime.Add(time.Duration(h)*time.Minute), nil,
		vs, nextVS, nil, types.HashConsensusParams(hp), nil)
	header.ValidatorsHash = vs.HashForHeight(h)
	header.NextValidatorsHash = nextVS.HashForHeight(h + 1)
	header.LastBlockID = last
	id := test.MakeBlockIDWithHash(header.Hash())
	commit := &types.Commit{Height: h, BlockID: id, Signatures: make([]types.CommitSig, len(current))}
	for _, key := range current {
		idx, _ := vs.GetByAddress(key.PubKey().Address())
		pv := types.NewMockPVWithParams(key, false, false)
		vote := types.MakeVoteNoError(t, pv, chainID, idx, h, 0, cmtproto.PrecommitType, id, header.Time)
		commit.Signatures[idx] = vote.CommitSig()
	}
	return &types.LightBlock{
		SignedHeader: &types.SignedHeader{Header: header, Commit: commit, HashedParams: hp},
		ValidatorSet: vs,
	}
}

func TestVerifyPairedHeaders(t *testing.T) {
	ed := genPrivKeys(3)
	a := make(privKeys, len(ed))
	for i := range ed {
		a[i] = pairKey(t, ed[i].(ed25519.PrivKey))
	}
	// Rotate the primary while retaining the legacy key and voting power.
	b := privKeys{pairKey(t, ed[0].(ed25519.PrivKey)), a[1], a[2]}
	c := privKeys{b[0], pairKey(t, ed[1].(ed25519.PrivKey)), a[2]}
	first := pairedBlock(t, 1, ed, a, types.BlockID{})
	second := pairedBlock(t, 2, a, b, first.Commit.BlockID)
	third := pairedBlock(t, 3, b, c, second.Commit.BlockID)
	fourth := pairedBlock(t, 4, c, c, third.Commit.BlockID)
	now := fourth.Time
	verify := func(old *types.SignedHeader, trusted *types.ValidatorSet, newHeader *types.SignedHeader, newSet *types.ValidatorSet) error {
		return light.Verify(old, trusted, newHeader, newSet, trustPeriod, now, maxClockDrift, light.DefaultTrustLevel)
	}
	require.Equal(t, second.ValidatorsHash, third.ValidatorsHash)
	require.NotEqual(t, second.ValidatorSet.Hash(), third.ValidatorSet.Hash())
	require.NoError(t, verify(first.SignedHeader, first.ValidatorSet, second.SignedHeader, second.ValidatorSet))
	require.NoError(t, verify(second.SignedHeader, second.ValidatorSet, third.SignedHeader, third.ValidatorSet))
	require.NoError(t, verify(first.SignedHeader, second.ValidatorSet, third.SignedHeader, third.ValidatorSet))

	// A different primary set can sign a self-consistent header with exactly the same legacy root.
	replacement := pairedBlock(t, 3, c, c, second.Commit.BlockID)
	require.Error(t, verify(second.SignedHeader, second.ValidatorSet, replacement.SignedHeader, replacement.ValidatorSet))
	require.Error(t, verify(second.SignedHeader, second.ValidatorSet, third.SignedHeader, replacement.ValidatorSet))
	stripped := *third.SignedHeader
	stripped.HashedParams = nil
	require.Error(t, verify(second.SignedHeader, second.ValidatorSet, &stripped, third.ValidatorSet))
	stripped.Commit = stripped.Commit.LegacyCommit()
	require.NoError(t, first.ValidatorSet.VerifyCommitLight(chainID, stripped.Commit.BlockID, 3, stripped.Commit))
	require.Error(t, verify(second.SignedHeader, second.ValidatorSet, &stripped, first.ValidatorSet))
	missingTrustedProof := *second.SignedHeader
	missingTrustedProof.HashedParams = nil
	require.Error(t, verify(&missingTrustedProof, second.ValidatorSet, &stripped, first.ValidatorSet))

	// Exactly one third overlap with the trusted current set is insufficient.
	// The trusted next set has two thirds overlap and authenticates the same update.
	require.ErrorAs(t, verify(second.SignedHeader, second.ValidatorSet, fourth.SignedHeader, fourth.ValidatorSet),
		&light.ErrNewValSetCantBeTrusted{})
	require.NoError(t, verify(second.SignedHeader, third.ValidatorSet, fourth.SignedHeader, fourth.ValidatorSet))
	require.Error(t, verify(second.SignedHeader, fourth.ValidatorSet, fourth.SignedHeader, fourth.ValidatorSet))
	fake := *second.SignedHeader
	fake.HashedParams = fourth.HashedParams
	require.Error(t, verify(&fake, fourth.ValidatorSet, fourth.SignedHeader, fourth.ValidatorSet))
	fake.HashedParams = nil
	require.Error(t, verify(&fake, third.ValidatorSet, fourth.SignedHeader, fourth.ValidatorSet))

	// A legacy projection cannot seed a new trust path from a paired checkpoint.
	stripped = *fourth.SignedHeader
	stripped.HashedParams = nil
	stripped.Commit = stripped.Commit.LegacyCommit()
	require.Error(t, verify(second.SignedHeader, first.ValidatorSet, &stripped, first.ValidatorSet))
}

func TestPairedClientBackwards(t *testing.T) {
	ed := ed25519.GenPrivKey()
	keys := privKeys{pairKey(t, ed)}
	first := pairedBlock(t, 1, keys, keys, types.BlockID{})
	second := pairedBlock(t, 2, keys, keys, first.Commit.BlockID)
	for _, older := range []*types.LightBlock{
		first,
		{SignedHeader: &types.SignedHeader{Header: first.Header, Commit: first.Commit.LegacyCommit()},
			ValidatorSet: privKeys{ed}.ToValidators(1, 0)},
		{SignedHeader: &types.SignedHeader{Header: first.Header, Commit: first.Commit.LegacyCommit(), HashedParams: first.HashedParams},
			ValidatorSet: first.ValidatorSet},
	} {
		node := mockp.New(chainID, map[int64]*types.SignedHeader{1: older.SignedHeader, 2: second.SignedHeader},
			map[int64]*types.ValidatorSet{1: older.ValidatorSet, 2: second.ValidatorSet})
		client, err := light.NewClient(t.Context(), chainID,
			light.TrustOptions{Period: trustPeriod, Height: 2, Hash: second.Hash(), RequirePaired: true},
			node, []provider.Provider{node}, dbs.New(dbm.NewMemDB(), chainID))
		require.NoError(t, err)
		block, err := client.VerifyLightBlockAtHeight(t.Context(), 1, second.Time)
		if older != first {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
			require.Equal(t, first.HashedParams, block.HashedParams)
		}
	}
}

func TestPairedClientActivationAndCheckpoint(t *testing.T) {
	ed := ed25519.GenPrivKey()
	legacy, paired := privKeys{ed}, privKeys{pairKey(t, ed)}
	first := pairedBlock(t, 1, legacy, paired, types.BlockID{})
	second := pairedBlock(t, 2, paired, paired, first.Commit.BlockID)
	third := pairedBlock(t, 3, paired, paired, second.Commit.BlockID)
	native := mockp.New(chainID,
		map[int64]*types.SignedHeader{1: first.SignedHeader, 2: second.SignedHeader, 3: third.SignedHeader},
		map[int64]*types.ValidatorSet{1: first.ValidatorSet, 2: second.ValidatorSet, 3: third.ValidatorSet})
	projected := mockp.New(chainID,
		map[int64]*types.SignedHeader{2: {Header: second.Header, Commit: second.Commit.LegacyCommit()}},
		map[int64]*types.ValidatorSet{2: first.ValidatorSet})
	store := dbs.New(dbm.NewMemDB(), chainID)
	opts := light.TrustOptions{Period: trustPeriod, Height: 2, Hash: second.Hash(), RequirePaired: true}
	_, err := light.NewClient(t.Context(), chainID, opts, projected, []provider.Provider{projected}, store)
	require.ErrorContains(t, err, "paired")

	// Bisection must visit the first paired height before it can skip forward.
	client, err := light.NewClient(t.Context(), chainID,
		light.TrustOptions{Period: trustPeriod, Height: 1, Hash: first.Hash()},
		native, []provider.Provider{native}, store)
	require.NoError(t, err)
	_, err = client.VerifyLightBlockAtHeight(t.Context(), 3, third.Time)
	require.NoError(t, err)
	opts.Height, opts.Hash = 3, third.Hash()
	resumed, err := light.NewClient(t.Context(), chainID, opts, native, []provider.Provider{native}, store)
	require.NoError(t, err)
	block, err := resumed.TrustedLightBlock(3)
	require.NoError(t, err)
	require.Equal(t, third.HashedParams, block.HashedParams)
	require.NoError(t, block.ValidateBasic(chainID))

	// Refreshing the checkpoint must preserve the stored mode even if the
	// caller omits RequirePaired and the provider can supply both header hashes.
	fourth := pairedBlock(t, 4, paired, paired, third.Commit.BlockID)
	for _, nativeBlock := range []*types.LightBlock{third, fourth} {
		projected.AddLightBlock(&types.LightBlock{
			SignedHeader: &types.SignedHeader{Header: nativeBlock.Header, Commit: nativeBlock.Commit.LegacyCommit()},
			ValidatorSet: first.ValidatorSet,
		})
	}
	_, err = light.NewClient(t.Context(), chainID,
		light.TrustOptions{Period: trustPeriod, Height: 4, Hash: fourth.Hash()},
		projected, []provider.Provider{projected}, store)
	require.ErrorContains(t, err, "paired")
}
