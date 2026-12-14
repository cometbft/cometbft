package privval

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/internal/test"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

func newPairedFilePV(t *testing.T, disableHeight int64) *FilePV {
	t.Helper()
	primary, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	key, err := mldsa65.NewPairedPrivKey(primary, ed25519.GenPrivKey(), disableHeight)
	require.NoError(t, err)
	dir := t.TempDir()
	pv := NewFilePV(key, filepath.Join(dir, "key.json"), filepath.Join(dir, "state.json"))
	pv.Save()
	return pv
}

func TestPairedVoteSigning(t *testing.T) {
	const chainID = "paired"
	filePV := newPairedFilePV(t, 3)
	pub := filePV.Key.PubKey.(mldsa65.PairedPubKey)
	block := test.MakeBlockID()
	for _, signer := range []types.PrivValidator{filePV, types.NewMockPVWithParams(filePV.Key.PrivKey, false, false)} {
		for _, tc := range []struct {
			height int64
			typ    cmtproto.SignedMsgType
			id     types.BlockID
			legacy bool
		}{
			{1, cmtproto.PrevoteType, block, false},
			{1, cmtproto.PrecommitType, types.BlockID{}, true},
			{2, cmtproto.PrecommitType, block, true},
			{3, cmtproto.PrecommitType, block, false},
		} {
			vote := newVote(pub.Address(), 0, tc.height, 0, tc.typ, tc.id, nil).ToProto()
			vote.LegacySignature = []byte("untrusted input")
			require.NoError(t, signer.SignVote(chainID, vote))
			msg := types.VoteSignBytes(chainID, vote)
			require.True(t, pub.VerifySignature(msg, vote.Signature))
			if tc.legacy {
				require.True(t, pub.Legacy().VerifySignature(msg, vote.LegacySignature))
			} else {
				require.Empty(t, vote.LegacySignature)
			}
			if tc.typ == cmtproto.PrecommitType && !tc.id.IsZero() {
				require.True(t, pub.VerifySignature(types.VoteExtensionSignBytes(chainID, vote), vote.ExtensionSignature))
			} else {
				require.Empty(t, vote.ExtensionSignature)
			}
		}
	}
}

func TestPairedFilePVRestart(t *testing.T) {
	const chainID = "paired"
	pv := newPairedFilePV(t, 0)
	block := test.MakeBlockID()
	vote := newVote(pv.GetAddress(), 0, 9, 1, cmtproto.PrecommitType, block, []byte("first"))
	original := vote.ToProto()
	require.NoError(t, pv.SignVote(chainID, original))
	require.Len(t, original.LegacySignature, ed25519.SignatureSize)
	pv = LoadFilePV(pv.Key.filePath, pv.LastSignState.filePath)
	require.Equal(t, original.LegacySignature, pv.LastSignState.LegacySignature)

	retry := vote.ToProto()
	retry.Timestamp = retry.Timestamp.Add(time.Second)
	retry.Extension = []byte("second")
	require.NoError(t, pv.SignVote(chainID, retry))
	require.Equal(t, original.Timestamp, retry.Timestamp)
	require.Equal(t, original.Signature, retry.Signature)
	require.Equal(t, original.LegacySignature, retry.LegacySignature)
	require.NotEqual(t, original.ExtensionSignature, retry.ExtensionSignature)
	require.True(t, pv.Key.PubKey.VerifySignature(types.VoteExtensionSignBytes(chainID, retry), retry.ExtensionSignature))

	conflict := newVote(pv.GetAddress(), 0, 9, 1, cmtproto.PrecommitType, types.BlockID{}, nil).ToProto()
	require.ErrorContains(t, pv.SignVote(chainID, conflict), "conflicting data")
	require.Empty(t, conflict.Signature)
	require.Empty(t, conflict.LegacySignature)

	proposal := newProposal(10, 0, block).ToProto()
	require.NoError(t, pv.SignProposal(chainID, proposal))
	require.True(t, pv.Key.PubKey.VerifySignature(types.ProposalSignBytes(chainID, proposal), proposal.Signature))
	require.Empty(t, pv.LastSignState.LegacySignature)
}

func TestPairedConcurrentPrecommits(t *testing.T) {
	pv := newPairedFilePV(t, 0)
	results := make(chan error, 2)
	for range 2 {
		vote := newVote(pv.GetAddress(), 0, 9, 1, cmtproto.PrecommitType, test.MakeBlockID(), nil).ToProto()
		go func() { results <- pv.SignVote("paired", vote) }()
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	require.ErrorContains(t, second, "conflicting data")
}

func TestPairedVotePersistenceFailure(t *testing.T) {
	pv := newPairedFilePV(t, 0)
	// Renaming the state file onto a directory fails after both keys sign.
	pv.LastSignState.filePath = t.TempDir()
	vote := newVote(pv.GetAddress(), 0, 9, 1, cmtproto.PrecommitType, types.BlockID{}, nil).ToProto()
	require.Panics(t, func() { _ = pv.SignVote("paired", vote) })
	require.Empty(t, vote.Signature)
	require.Empty(t, vote.LegacySignature)
	require.Zero(t, pv.LastSignState.Height)
}

func TestPairedRemoteSigner(t *testing.T) {
	const chainID = "paired"
	for _, tc := range getDialerTestCases(t) {
		pv := newPairedFilePV(t, 0)
		client := newLargeVoteSigner(t, tc, chainID, pv)

		pub, err := client.GetPubKey()
		require.NoError(t, err)
		require.True(t, pv.Key.PubKey.Equals(pub))
		extension := make([]byte, types.MaxVoteExtensionSize)
		vote := newVote(pv.GetAddress(), 0, 1, 0, cmtproto.PrecommitType, test.MakeBlockID(), extension).ToProto()
		require.NoError(t, client.SignVote(chainID, vote))
		msg := types.VoteSignBytes(chainID, vote)
		require.True(t, pub.VerifySignature(msg, vote.Signature))
		require.True(t, pub.(mldsa65.PairedPubKey).Legacy().VerifySignature(msg, vote.LegacySignature))
		require.True(t, pub.VerifySignature(types.VoteExtensionSignBytes(chainID, vote), vote.ExtensionSignature))
	}
}
