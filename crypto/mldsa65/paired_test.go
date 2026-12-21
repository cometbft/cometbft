package mldsa65_test

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto"
	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	cmtjson "github.com/cometbft/cometbft/libs/json"
)

func TestPairedSignatures(t *testing.T) {
	primary, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	legacy := ed25519.GenPrivKey()
	key, err := mldsa65.NewPairedPrivKey(primary, legacy, 10)
	require.NoError(t, err)
	pub := key.PubKey().(mldsa65.PairedPubKey)
	require.Equal(t, legacy.PubKey().Address(), pub.Address())
	require.True(t, pub.Primary().Equals(primary.PubKey()))
	require.True(t, pub.Legacy().Equals(legacy.PubKey()))
	require.Equal(t, int64(10), pub.LegacyCommitDisableHeight())

	msg := []byte("test vote")
	sig, err := key.Sign(msg)
	require.NoError(t, err)
	require.Len(t, sig, mldsa65.SignatureSize)
	require.True(t, pub.VerifySignature(msg, sig))
	require.False(t, pub.VerifySignature([]byte("other vote"), sig))
	require.False(t, pub.VerifySignature(msg, sig[1:]))

	// The FIPS 204 contexts for paired and standalone validators differ.
	require.False(t, primary.PubKey().VerifySignature(msg, sig))
	standaloneSig, err := primary.Sign(msg)
	require.NoError(t, err)
	require.False(t, pub.VerifySignature(msg, standaloneSig))

	require.True(t, pub.LegacyEnabled(9))
	legacySig, err := key.SignLegacy(9, msg)
	require.NoError(t, err)
	require.True(t, legacy.PubKey().VerifySignature(msg, legacySig))
	require.False(t, pub.VerifySignature(msg, legacySig))
	for _, h := range []int64{10, 11} {
		require.False(t, pub.LegacyEnabled(h))
		legacySig, err = key.SignLegacy(h, msg)
		require.NoError(t, err)
		require.Nil(t, legacySig)
	}
	always, err := mldsa65.NewPairedPrivKey(primary, legacy, 0)
	require.NoError(t, err)
	require.True(t, always.PubKey().(mldsa65.PairedPubKey).LegacyEnabled(10))
	require.False(t, key.Equals(always))
	require.False(t, pub.Equals(always.PubKey()))
}

func TestPairedKeyEncoding(t *testing.T) {
	primary, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	legacy := ed25519.GenPrivKey()
	key, err := mldsa65.NewPairedPrivKey(primary, legacy, 1234)
	require.NoError(t, err)
	pub := key.PubKey().(mldsa65.PairedPubKey)

	want := append(primary.PubKey().Bytes(), legacy.PubKey().Bytes()...)
	want = binary.BigEndian.AppendUint64(want, 1234)
	require.Equal(t, want, pub.Bytes())
	decoded, err := mldsa65.NewPairedPubKeyFromBytes(want)
	require.NoError(t, err)
	require.True(t, decoded.Equals(pub))

	// Neither constructor inputs nor returned slices can mutate a validator.
	legacy[0] ^= 1
	legacy[32] ^= 1
	want[mldsa65.PubKeySize] ^= 1
	pub.Legacy()[0] ^= 1
	require.True(t, decoded.Equals(pub))
	require.True(t, key.PubKey().Equals(pub))

	bz, err := cmtjson.Marshal(key)
	require.NoError(t, err)
	var privRoundTrip crypto.PrivKey
	require.NoError(t, cmtjson.Unmarshal(bz, &privRoundTrip))
	require.True(t, key.Equals(privRoundTrip))
	bz, err = cmtjson.Marshal(pub)
	require.NoError(t, err)
	var pubRoundTrip crypto.PubKey
	require.NoError(t, cmtjson.Unmarshal(bz, &pubRoundTrip))
	require.True(t, pub.Equals(pubRoundTrip))
}

func TestInvalidPairedKeys(t *testing.T) {
	primary, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	legacy := ed25519.GenPrivKey()
	pq := primary.PubKey().(mldsa65.PubKey)
	ed := legacy.PubKey().(ed25519.PubKey)
	_, err = mldsa65.NewPairedPrivKey(mldsa65.PrivKey{}, legacy, 0)
	require.Error(t, err)
	zeroPriv, err := mldsa65.NewPrivKeyFromBytes(make([]byte, mldsa65.PrivKeySize))
	require.NoError(t, err)
	_, err = mldsa65.NewPairedPrivKey(zeroPriv, legacy, 0)
	require.Error(t, err)
	_, err = mldsa65.NewPairedPrivKey(primary, legacy[1:], 0)
	require.Error(t, err)
	_, err = mldsa65.NewPairedPrivKey(primary, legacy, -1)
	require.Error(t, err)
	legacy[0] ^= 1
	_, err = mldsa65.NewPairedPrivKey(primary, legacy, 0)
	require.Error(t, err)

	_, err = mldsa65.NewPairedPubKey(mldsa65.PubKey{}, ed, 0)
	require.Error(t, err)
	zeroPub, err := mldsa65.NewPubKeyFromBytes(make([]byte, mldsa65.PubKeySize))
	require.NoError(t, err)
	_, err = mldsa65.NewPairedPubKey(zeroPub, ed, 0)
	require.Error(t, err)
	_, err = mldsa65.NewPairedPubKey(pq, ed[1:], 0)
	require.Error(t, err)
	_, err = mldsa65.NewPairedPubKey(pq, make(ed25519.PubKey, ed25519.PubKeySize), 0)
	require.Error(t, err)
	_, err = mldsa65.NewPairedPubKey(pq, ed, -1)
	require.Error(t, err)

	pair, err := mldsa65.NewPairedPubKey(pq, ed, 0)
	require.NoError(t, err)
	bz := pair.Bytes()
	_, err = mldsa65.NewPairedPubKeyFromBytes(bz[1:])
	require.Error(t, err)
	bz[len(bz)-8] = 0x80
	_, err = mldsa65.NewPairedPubKeyFromBytes(bz)
	require.Error(t, err)
}

func TestPairedProofOfPossession(t *testing.T) {
	const chainID = "paired-test"
	primary, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	legacy := ed25519.GenPrivKey()
	key, err := mldsa65.NewPairedPrivKey(primary, legacy, 99)
	require.NoError(t, err)
	pub := key.PubKey().(mldsa65.PairedPubKey)

	proof, err := key.ProofOfPossession(chainID)
	require.NoError(t, err)
	require.Len(t, proof, mldsa65.SignatureSize)
	require.True(t, pub.VerifyProofOfPossession(chainID, proof))
	require.False(t, pub.VerifyProofOfPossession("another-chain", proof))
	require.False(t, pub.VerifyProofOfPossession(chainID, proof[1:]))
	require.False(t, pub.VerifyProofOfPossession("", proof))
	_, err = key.ProofOfPossession("")
	require.Error(t, err)

	// The same ML-DSA key cannot register another legacy identity or sunset
	// height by replaying an existing proof.
	otherKey, err := mldsa65.NewPairedPrivKey(primary, ed25519.GenPrivKey(), 99)
	require.NoError(t, err)
	require.False(t, otherKey.PubKey().(mldsa65.PairedPubKey).VerifyProofOfPossession(chainID, proof))
	otherHeight, err := mldsa65.NewPairedPrivKey(primary, legacy, 100)
	require.NoError(t, err)
	require.False(t, otherHeight.PubKey().(mldsa65.PairedPubKey).VerifyProofOfPossession(chainID, proof))

	// Exercise domain separation with byte-for-byte identical messages.
	msg := binary.AppendUvarint(nil, uint64(len(chainID)))
	msg = append(msg, chainID...)
	msg = append(msg, pub.Bytes()...)
	require.False(t, pub.VerifySignature(msg, proof))
	sig, err := key.Sign(msg)
	require.NoError(t, err)
	require.False(t, pub.VerifyProofOfPossession(chainID, sig))
}
