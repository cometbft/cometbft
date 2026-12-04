package slhdsasha2128s

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/cloudflare/circl/sign/slhdsa"
	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto"
	cmtjson "github.com/cometbft/cometbft/libs/json"
)

func TestAccountKey(t *testing.T) {
	// CIRCL v1.6.5 SLH-DSA ACVP keyGen test case 1.
	seed, err := hex.DecodeString("AC379F047FAAB2004F3AE32350AC9A3D829FFF0AA59E956A87F3971C4D58E7100566D240CC519834322EAFBCC73C79F5")
	require.NoError(t, err)
	wantPub, err := hex.DecodeString("0566D240CC519834322EAFBCC73C79F5A4B84F02E8BF0CBD54017B2D3C494B57")
	require.NoError(t, err)
	key, err := GenPrivKeyFromSeed(seed)
	require.NoError(t, err)
	pub := key.PubKey()
	require.Equal(t, wantPub, pub.Bytes())
	require.Equal(t, crypto.AddressHash(wantPub), pub.Address())

	var decodedPriv crypto.PrivKey
	var decodedPub crypto.PubKey
	b, err := cmtjson.Marshal(key)
	require.NoError(t, err)
	require.NoError(t, cmtjson.Unmarshal(b, &decodedPriv))
	b, err = cmtjson.Marshal(pub)
	require.NoError(t, err)
	require.NoError(t, cmtjson.Unmarshal(b, &decodedPub))
	require.True(t, key.Equals(decodedPriv))
	require.True(t, pub.Equals(decodedPub))

	msg := []byte("account sign bytes")
	sig, err := decodedPriv.Sign(msg)
	require.NoError(t, err)
	require.Len(t, sig, SignatureSize)
	reference := slhdsa.PublicKey{ID: slhdsa.SHA2_128s}
	require.NoError(t, reference.UnmarshalBinary(wantPub))
	require.True(t, slhdsa.Verify(&reference, slhdsa.NewMessage(msg), sig, nil))
	require.True(t, decodedPub.VerifySignature(msg, sig))
	require.False(t, decodedPub.VerifySignature(nil, sig))
	require.False(t, decodedPub.VerifySignature(msg, sig[:SignatureSize-1]))
	require.False(t, decodedPub.VerifySignature(msg, append(bytes.Clone(sig), 0)))
	sig[0] ^= 1
	require.False(t, decodedPub.VerifySignature(msg, sig))
}

func TestKeyImport(t *testing.T) {
	key, err := GenPrivKey()
	require.NoError(t, err)
	raw := key.Bytes()
	imported, err := NewPrivKeyFromBytes(raw)
	require.NoError(t, err)
	require.True(t, key.Equals(imported))
	raw[PrivKeySize-1] ^= 1
	_, err = NewPrivKeyFromBytes(raw)
	require.Error(t, err)
	for _, size := range []int{SeedSize - 1, SeedSize + 1} {
		_, err := GenPrivKeyFromSeed(make([]byte, size))
		require.Error(t, err)
	}
	for _, size := range []int{PrivKeySize - 1, PrivKeySize + 1} {
		_, err := NewPrivKeyFromBytes(make([]byte, size))
		require.Error(t, err)
	}
	for _, size := range []int{PubKeySize - 1, PubKeySize + 1} {
		_, err := NewPubKeyFromBytes(make([]byte, size))
		require.Error(t, err)
	}
}
