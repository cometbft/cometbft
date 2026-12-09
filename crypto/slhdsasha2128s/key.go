// Package slhdsasha2128s implements SLH-DSA-SHA2-128s (FIPS 205).
// It signs the caller's message in pure mode with an empty context.
package slhdsasha2128s

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"

	"github.com/cloudflare/circl/sign/slhdsa"

	"github.com/cometbft/cometbft/crypto"
	cmtjson "github.com/cometbft/cometbft/libs/json"
)

const (
	KeyType = "slh_dsa_sha2_128s"
	// SeedSize covers the three 16-byte KeyGen inputs SK.seed, SK.prf and PK.seed.
	SeedSize      = 48
	PrivKeySize   = 64
	PubKeySize    = 32
	SignatureSize = 7856
	PrivKeyName   = "cometbft/PrivKeySlhDsaSha2128s"
	PubKeyName    = "cometbft/PubKeySlhDsaSha2128s"
)

var (
	_ crypto.PrivKey = (*PrivKey)(nil)
	_ crypto.PubKey  = (*PubKey)(nil)
)

func init() {
	cmtjson.RegisterType((*PrivKey)(nil), PrivKeyName)
	cmtjson.RegisterType((*PubKey)(nil), PubKeyName)
}

// PrivKey retains a validated private key for repeated signing.
type PrivKey struct{ key *slhdsa.PrivateKey }

// PubKey retains a decoded public key for repeated verification.
type PubKey struct{ key *slhdsa.PublicKey }

func GenPrivKey() (*PrivKey, error) {
	_, key, err := slhdsa.GenerateKey(crypto.CReader(), slhdsa.SHA2_128s)
	if err != nil {
		return nil, err
	}
	return &PrivKey{&key}, nil
}

func GenPrivKeyFromSeed(seed []byte) (*PrivKey, error) {
	if len(seed) != SeedSize {
		return nil, errors.New("slhdsasha2128s: expected 48-byte seed")
	}
	_, key, err := slhdsa.GenerateKey(bytes.NewReader(seed), slhdsa.SHA2_128s)
	if err != nil {
		return nil, err
	}
	return &PrivKey{&key}, nil
}

// NewPrivKeyFromBytes reconstructs the tree root and checks it against the packed key.
func NewPrivKeyFromBytes(raw []byte) (*PrivKey, error) {
	if len(raw) != PrivKeySize {
		return nil, errors.New("slhdsasha2128s: expected 64-byte private key")
	}
	key, err := GenPrivKeyFromSeed(raw[:SeedSize])
	if err != nil {
		return nil, err
	}
	if subtle.ConstantTimeCompare(key.Bytes(), raw) != 1 {
		return nil, errors.New("slhdsasha2128s: inconsistent private key root")
	}
	return key, nil
}

func NewPubKeyFromBytes(raw []byte) (*PubKey, error) {
	if len(raw) != PubKeySize {
		return nil, errors.New("slhdsasha2128s: expected 32-byte public key")
	}
	key := slhdsa.PublicKey{ID: slhdsa.SHA2_128s}
	if err := key.UnmarshalBinary(bytes.Clone(raw)); err != nil {
		return nil, err
	}
	return &PubKey{&key}, nil
}

func (*PrivKey) Type() string { return KeyType }
func (*PubKey) Type() string  { return KeyType }

func (k *PrivKey) Bytes() []byte {
	if k == nil || k.key == nil {
		return nil
	}
	b, err := k.key.MarshalBinary()
	if err != nil {
		panic(err)
	}
	return b
}

func (k *PubKey) Bytes() []byte {
	if k == nil || k.key == nil {
		return nil
	}
	b, err := k.key.MarshalBinary()
	if err != nil {
		panic(err)
	}
	return b
}

func (k *PrivKey) PubKey() crypto.PubKey {
	if k == nil || k.key == nil {
		return nil
	}
	pub := k.key.PublicKey()
	return &PubKey{&pub}
}

func (k *PubKey) Address() crypto.Address {
	if k == nil || k.key == nil {
		return nil
	}
	return crypto.AddressHash(k.Bytes())
}

func (k *PrivKey) Equals(other crypto.PrivKey) bool {
	o, ok := other.(*PrivKey)
	return ok && k != nil && k.key != nil && o != nil && o.key != nil && k.key.Equal(*o.key)
}

func (k *PubKey) Equals(other crypto.PubKey) bool {
	o, ok := other.(*PubKey)
	return ok && k != nil && k.key != nil && o != nil && o.key != nil && k.key.Equal(*o.key)
}

// Sign generates a deterministic pure SLH-DSA signature.
func (k *PrivKey) Sign(msg []byte) ([]byte, error) {
	if k == nil || k.key == nil {
		return nil, errors.New("slhdsasha2128s: missing private key")
	}
	return slhdsa.SignDeterministic(k.key, slhdsa.NewMessage(msg), nil)
}

func (k *PubKey) VerifySignature(msg, sig []byte) bool {
	return k != nil && k.key != nil && len(sig) == SignatureSize &&
		slhdsa.Verify(k.key, slhdsa.NewMessage(msg), sig, nil)
}

// Use value receivers so the CometBFT JSON encoder can marshal non-addressable values.
func (k PrivKey) MarshalJSON() ([]byte, error) { return json.Marshal(k.Bytes()) }
func (k PubKey) MarshalJSON() ([]byte, error)  { return json.Marshal(k.Bytes()) }

func (k *PrivKey) UnmarshalJSON(data []byte) error {
	var raw []byte
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	key, err := NewPrivKeyFromBytes(raw)
	if err != nil {
		return err
	}
	*k = *key
	return nil
}

func (k *PubKey) UnmarshalJSON(data []byte) error {
	var raw []byte
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	key, err := NewPubKeyFromBytes(raw)
	if err != nil {
		return err
	}
	*k = *key
	return nil
}
