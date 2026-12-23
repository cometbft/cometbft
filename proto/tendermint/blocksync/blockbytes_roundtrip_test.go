package blocksync

import (
	"testing"

	"github.com/cosmos/gogoproto/proto"
	"github.com/stretchr/testify/require"
)

// TestBlockResponseBlockBytesRoundTrip checks that the block_bytes field
// survives a marshal/unmarshal round trip and that a legacy BlockResponse with
// only the block field still decodes with no block_bytes.
func TestBlockResponseBlockBytesRoundTrip(t *testing.T) {
	raw := []byte{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01, 0x02}
	bz, err := proto.Marshal(&BlockResponse{BlockBytes: raw})
	require.NoError(t, err)

	var got BlockResponse
	require.NoError(t, proto.Unmarshal(bz, &got))
	require.Equal(t, raw, got.BlockBytes)
	require.Nil(t, got.Block)
	require.Nil(t, got.ExtCommit)

	var legacy BlockResponse
	legacyBz, err := proto.Marshal(&BlockResponse{})
	require.NoError(t, err)
	require.NoError(t, proto.Unmarshal(legacyBz, &legacy))
	require.Nil(t, legacy.BlockBytes)
}
