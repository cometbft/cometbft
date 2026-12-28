package encoding

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto/bls12381"
	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/crypto/secp256k1"
	"github.com/cometbft/cometbft/crypto/secp256k1eth"
)

func TestPubKeyToFromProto(t *testing.T) {
	// ed25519
	pk := ed25519.GenPrivKey().PubKey()
	proto, err := PubKeyToProto(pk)
	require.NoError(t, err)

	pubkey, err := PubKeyFromProto(proto)
	require.NoError(t, err)
	assert.Equal(t, pk.Type(), pubkey.Type())
	assert.Equal(t, pk.Bytes(), pubkey.Bytes())
	assert.Equal(t, pk.Address(), pubkey.Address())
	assert.Equal(t, pk.VerifySignature([]byte("msg"), []byte("sig")), pubkey.VerifySignature([]byte("msg"), []byte("sig")))

	// secp256k1
	pk = secp256k1.GenPrivKey().PubKey()
	proto, err = PubKeyToProto(pk)
	require.NoError(t, err)

	pubkey, err = PubKeyFromProto(proto)
	require.NoError(t, err)
	assert.Equal(t, pk.Type(), pubkey.Type())
	assert.Equal(t, pk.Bytes(), pubkey.Bytes())
	assert.Equal(t, pk.Address(), pubkey.Address())
	assert.Equal(t, pk.VerifySignature([]byte("msg"), []byte("sig")), pubkey.VerifySignature([]byte("msg"), []byte("sig")))

	// bls12381
	if bls12381.Enabled {
		privKey, err := bls12381.GenPrivKey()
		require.NoError(t, err)
		defer privKey.Zeroize()
		pk = privKey.PubKey()
		proto, err := PubKeyToProto(pk)
		require.NoError(t, err)

		pubkey, err := PubKeyFromProto(proto)
		require.NoError(t, err)
		assert.Equal(t, pk.Type(), pubkey.Type())
		assert.Equal(t, pk.Bytes(), pubkey.Bytes())
		assert.Equal(t, pk.Address(), pubkey.Address())
		assert.Equal(t, pk.VerifySignature([]byte("msg"), []byte("sig")), pubkey.VerifySignature([]byte("msg"), []byte("sig")))

		// a decoded key encodes again to the same proto
		reencoded, err := PubKeyToProto(pubkey)
		require.NoError(t, err)
		assert.Equal(t, proto, reencoded)

		var nilKey *bls12381.PubKey
		_, err = PubKeyToProto(nilKey)
		assert.Error(t, err)
	} else {
		_, err = PubKeyToProto(bls12381.PubKey{})
		assert.Error(t, err)
	}
}

func TestPairedKeyProtoRoundTrip(t *testing.T) {
	primary, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	private, err := mldsa65.NewPairedPrivKey(primary, ed25519.GenPrivKey(), 20)
	require.NoError(t, err)
	pub := private.PubKey()
	pb, err := PubKeyToProto(pub)
	require.NoError(t, err)
	require.Equal(t, pub.Bytes(), pb.GetMldsa65Ed25519())

	bz, err := pb.Marshal()
	require.NoError(t, err)
	pb.Reset()
	require.NoError(t, pb.Unmarshal(bz))
	got, err := PubKeyFromProto(pb)
	require.NoError(t, err)
	require.True(t, pub.Equals(got))

	got, err = PubKeyFromTypeAndBytes(pub.Type(), pub.Bytes())
	require.NoError(t, err)
	require.True(t, pub.Equals(got))
	_, err = PubKeyFromTypeAndBytes(pub.Type(), pub.Bytes()[1:])
	require.ErrorAs(t, err, &ErrInvalidKeyLen{})
}

func TestSecp256k1EthProtoRoundTrip(t *testing.T) {
	pub := secp256k1eth.GenPrivKey().PubKey()

	pb, err := PubKeyToProto(pub)
	require.NoError(t, err)

	got, err := PubKeyFromProto(pb)
	require.NoError(t, err)
	require.True(t, pub.Equals(got))

	got2, err := PubKeyFromTypeAndBytes(secp256k1eth.KeyType, pub.Bytes())
	require.NoError(t, err)
	require.True(t, pub.Equals(got2))
}

func TestPubKeyFromTypeAndBytes(t *testing.T) {
	// ed25519
	pk := ed25519.GenPrivKey().PubKey()
	pubkey, err := PubKeyFromTypeAndBytes(pk.Type(), pk.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, pk.Type(), pubkey.Type())
	assert.Equal(t, pk.Bytes(), pubkey.Bytes())
	assert.Equal(t, pk.Address(), pubkey.Address())
	assert.Equal(t, pk.VerifySignature([]byte("msg"), []byte("sig")), pubkey.VerifySignature([]byte("msg"), []byte("sig")))

	// ed25519 invalid size
	_, err = PubKeyFromTypeAndBytes(pk.Type(), pk.Bytes()[:10])
	assert.Error(t, err)

	// secp256k1
	pk = secp256k1.GenPrivKey().PubKey()
	pubkey, err = PubKeyFromTypeAndBytes(pk.Type(), pk.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, pk.Type(), pubkey.Type())
	assert.Equal(t, pk.Bytes(), pubkey.Bytes())
	assert.Equal(t, pk.Address(), pubkey.Address())
	assert.Equal(t, pk.VerifySignature([]byte("msg"), []byte("sig")), pubkey.VerifySignature([]byte("msg"), []byte("sig")))

	// secp256k1 invalid size
	_, err = PubKeyFromTypeAndBytes(pk.Type(), pk.Bytes()[:10])
	assert.Error(t, err)

	// bls12381
	if bls12381.Enabled {
		privKey, err := bls12381.GenPrivKey()
		require.NoError(t, err)
		pk := privKey.PubKey()
		pubkey, err = PubKeyFromTypeAndBytes(pk.Type(), pk.Bytes())
		assert.NoError(t, err)
		assert.Equal(t, pk.Type(), pubkey.Type())
		assert.Equal(t, pk.Bytes(), pubkey.Bytes())
		assert.Equal(t, pk.Address(), pubkey.Address())
		assert.Equal(t, pk.VerifySignature([]byte("msg"), []byte("sig")), pubkey.VerifySignature([]byte("msg"), []byte("sig")))

		// a decoded key encodes to proto
		_, err = PubKeyToProto(pubkey)
		require.NoError(t, err)

		// bls12381 invalid size
		_, err = PubKeyFromTypeAndBytes(pk.Type(), pk.Bytes()[:10])
		assert.Error(t, err)
	} else {
		_, err = PubKeyFromTypeAndBytes(bls12381.KeyType, []byte{})
		assert.Error(t, err)
	}
}
