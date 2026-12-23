package types

import (
	"testing"

	"github.com/cosmos/gogoproto/proto"
	"github.com/stretchr/testify/require"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
)

// TestNonCanonicalBlockPartSetDivergence documents the mechanism behind
// cometbft/cometbft#5446 for block sync. Validators build the PartSetHeader
// over the exact bytes the proposer gossiped. Once those bytes carry something
// the Go Block type cannot hold (here, an unknown protobuf field), decoding and
// re-encoding the block, as Block.MakePartSet does, yields a different part set,
// so a node that rebuilds the part set that way cannot reproduce the signed
// PartSetHeader. Rebuilding it from the original bytes (NewPartSetFromData) can.
func TestNonCanonicalBlockPartSetDivergence(t *testing.T) {
	block := MakeBlock(1, []Tx{Tx("hello world")}, &Commit{}, nil)
	block.ProposerAddress = make([]byte, 20)

	pbb, err := block.ToProto()
	require.NoError(t, err)
	canonical, err := proto.Marshal(pbb)
	require.NoError(t, err)

	// The bytes the proposer gossiped and the validators signed over: the
	// canonical encoding plus one field the current Block proto does not define
	// (field 99, wire type 2, empty value). A proposer on a newer version, or a
	// non-canonical encoder, can produce such bytes.
	signed := append(append([]byte{}, canonical...), 0x9a, 0x06, 0x00)
	require.NotEqual(t, canonical, signed)

	signedPSH := NewPartSetFromData(signed, BlockPartSizeBytes).Header()
	canonicalPSH := NewPartSetFromData(canonical, BlockPartSizeBytes).Header()
	require.False(t, signedPSH.Equals(canonicalPSH),
		"the signed and canonical encodings must differ, else there is nothing to prove")

	// A block-syncing node decodes the bytes. gogofaster drops the unknown
	// field, so re-encoding yields the canonical bytes: the signed bytes are
	// unrecoverable from the decoded block.
	decoded := new(cmtproto.Block)
	require.NoError(t, proto.Unmarshal(signed, decoded))
	reencoded, err := proto.Marshal(decoded)
	require.NoError(t, err)
	require.Equal(t, canonical, reencoded, "the decoder must drop the unknown field")

	fromProto, err := BlockFromProto(decoded)
	require.NoError(t, err)

	// MakePartSet (the pre-fix block-sync path) reproduces the canonical header,
	// not the signed one, so VerifyCommit against the signed commit would fail.
	remade, err := fromProto.MakePartSet(BlockPartSizeBytes)
	require.NoError(t, err)
	require.True(t, remade.Header().Equals(canonicalPSH))
	require.False(t, remade.Header().Equals(signedPSH),
		"re-encoding cannot reproduce the signed PartSetHeader")

	// Rebuilding the part set from the original bytes does reproduce it.
	require.True(t, NewPartSetFromData(signed, BlockPartSizeBytes).Header().Equals(signedPSH))
}
