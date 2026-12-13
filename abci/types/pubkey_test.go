package types_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/crypto"
	"github.com/cometbft/cometbft/crypto/ed25519"
	cryptoenc "github.com/cometbft/cometbft/crypto/encoding"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/crypto/secp256k1"
	"github.com/cometbft/cometbft/crypto/secp256k1eth"
)

func TestUpdateValidator(t *testing.T) {
	mldsaKey, err := mldsa65.GenPrivKey()
	require.NoError(t, err)

	testCases := []struct {
		keyType string
		pubKey  crypto.PubKey
	}{
		{"", ed25519.GenPrivKey().PubKey()},
		{ed25519.KeyType, ed25519.GenPrivKey().PubKey()},
		{secp256k1.KeyType, secp256k1.GenPrivKey().PubKey()},
		{secp256k1eth.KeyType, secp256k1eth.GenPrivKey().PubKey()},
		{mldsa65.KeyType, mldsaKey.PubKey()},
	}
	for _, tc := range testCases {
		t.Run(tc.keyType, func(t *testing.T) {
			update := abci.UpdateValidator(tc.pubKey.Bytes(), 10, tc.keyType)
			require.EqualValues(t, 10, update.Power)

			got, err := cryptoenc.PubKeyFromProto(update.PubKey)
			require.NoError(t, err)
			require.True(t, tc.pubKey.Equals(got))
		})
	}
}

func TestUpdateValidatorInvalid(t *testing.T) {
	require.Panics(t, func() { abci.UpdateValidator([]byte{1, 2, 3}, 10, "unknown") })
	require.Panics(t, func() { abci.UpdateValidator([]byte{1, 2, 3}, 10, mldsa65.KeyType) })
}
