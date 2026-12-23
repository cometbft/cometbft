package store

import (
	"testing"

	"github.com/cosmos/gogoproto/proto"
	"github.com/stretchr/testify/require"

	dbm "github.com/cometbft/cometbft-db"

	"github.com/cometbft/cometbft/types"
)

// TestLoadBlockBytesReproducesNonCanonicalPartSet proves the serving half of
// the block-sync fix for cometbft/cometbft#5446: a block committed with a
// non-canonical encoding is stored as its original parts, so LoadBlockBytes
// returns the exact signed bytes and a part set rebuilt from them matches the
// committed PartSetHeader. Re-encoding the decoded block (the pre-fix path)
// does not.
func TestLoadBlockBytesReproducesNonCanonicalPartSet(t *testing.T) {
	bs := NewBlockStore(dbm.NewMemDB())

	block := types.MakeBlock(1, []types.Tx{types.Tx("hello world")}, &types.Commit{}, nil)
	block.ProposerAddress = make([]byte, 20)

	pbb, err := block.ToProto()
	require.NoError(t, err)
	canonical, err := proto.Marshal(pbb)
	require.NoError(t, err)

	// The bytes the proposer gossiped and the validators signed over, carrying a
	// field the current Block proto does not define.
	signed := append(append([]byte{}, canonical...), 0x9a, 0x06, 0x00)
	require.NotEqual(t, canonical, signed)

	// The committed parts are the parts of the signed bytes, exactly as a
	// validator held them during consensus.
	parts := types.NewPartSetFromData(signed, types.BlockPartSizeBytes)
	seenCommit := &types.Commit{
		Height:  block.Height,
		BlockID: types.BlockID{Hash: block.Hash(), PartSetHeader: parts.Header()},
	}
	bs.SaveBlock(block, parts, seenCommit)

	// The fix: the raw bytes come back verbatim, and a part set rebuilt from
	// them reproduces the committed PartSetHeader.
	raw := bs.LoadBlockBytes(block.Height)
	require.Equal(t, signed, raw)
	require.True(t,
		types.NewPartSetFromData(raw, types.BlockPartSizeBytes).Header().Equals(parts.Header()))

	// The pre-fix path: re-encoding the decoded block diverges, so it cannot
	// reproduce the committed PartSetHeader that the commit signed.
	remade, err := bs.LoadBlock(block.Height).MakePartSet(types.BlockPartSizeBytes)
	require.NoError(t, err)
	require.False(t, remade.Header().Equals(parts.Header()))
}
