package types

import (
	"github.com/cometbft/cometbft/crypto/bls12381"
	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/crypto/secp256k1"
	"github.com/cometbft/cometbft/crypto/secp256k1eth"
	cmtmath "github.com/cometbft/cometbft/libs/math"
)

// MaxSignatureSize is a maximum allowed signature size for the Proposal
// and Vote.
// XXX: secp256k1 does not have max signature size defined.
var MaxSignatureSize = cmtmath.MaxInt(
	cmtmath.MaxInt(ed25519.SignatureSize, bls12381.SignatureLength),
	mldsa65.SignatureSize,
)

// signatureSizes maps the ABCI pub key types to the size of their signatures.
var signatureSizes = map[string]int{
	ed25519.KeyType:      ed25519.SignatureSize,
	secp256k1.KeyType:    64, // R || S, see secp256k1.PubKey.VerifySignature
	secp256k1eth.KeyType: secp256k1eth.SignatureSize,
	bls12381.KeyType:     bls12381.SignatureLength,
	mldsa65.KeyType:      mldsa65.SignatureSize,
}

// signatureSizeOf returns the size of the signatures of the given ABCI pub key
// type, or MaxSignatureSize for an unknown type.
func signatureSizeOf(keyType string) int {
	if size, ok := signatureSizes[keyType]; ok {
		return size
	}
	return MaxSignatureSize
}

// Signable is an interface for all signable things.
// It typically removes signatures before serializing.
// SignBytes returns the bytes to be signed
// NOTE: chainIDs are part of the SignBytes but not
// necessarily the object themselves.
// NOTE: Expected to panic if there is an error marshaling.
type Signable interface {
	SignBytes(chainID string) []byte
}
