package mldsa65

import (
	stded25519 "crypto/ed25519"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"errors"

	"github.com/oasisprotocol/curve25519-voi/curve"

	"github.com/cometbft/cometbft/crypto"
	"github.com/cometbft/cometbft/crypto/ed25519"
	cmtjson "github.com/cometbft/cometbft/libs/json"
)

const (
	PairedKeyType     = "ml_dsa_65_ed25519"
	PairedPubKeyName  = "cometbft/PubKeyMlDsa65Ed25519"
	PairedPrivKeyName = "cometbft/PrivKeyMlDsa65Ed25519"
	PairedPubKeySize  = PubKeySize + ed25519.PubKeySize + 8
	PairedPrivKeySize = PrivKeySize + ed25519.PrivateKeySize + 8

	// Separate FIPS 204 contexts for consensus and key registration.
	consensusContext    = "cometbft/consensus/v1"
	registrationContext = "cometbft/registration/v1"
)

var (
	_ crypto.PrivKey = PairedPrivKey{}
	_ crypto.PubKey  = PairedPubKey{}
)

func init() {
	cmtjson.RegisterType(PairedPubKey{}, PairedPubKeyName)
	cmtjson.RegisterType(PairedPrivKey{}, PairedPrivKeyName)
}

// PairedPubKey retains an Ed25519 validator identity while using ML-DSA-65
// for consensus. The legacy key only verifies compatibility precommits.
type PairedPubKey struct {
	primary       PubKey
	legacy        [ed25519.PubKeySize]byte
	disableHeight int64
}

// NewPairedPubKey binds the ML-DSA-65 consensus key to a legacy validator identity.
func NewPairedPubKey(primary PubKey, legacy ed25519.PubKey, legacyCommitDisableHeight int64) (PairedPubKey, error) {
	if primary.pk == nil || [PubKeySize]byte(primary.Bytes()) == [PubKeySize]byte{} ||
		len(legacy) != ed25519.PubKeySize || legacyCommitDisableHeight < 0 {
		return PairedPubKey{}, errors.New("invalid paired public key or disable height")
	}
	// Only allow canonical validator identities with a non-trivial Ed25519 key.
	compressed := curve.CompressedEdwardsY(legacy)
	var point curve.EdwardsPoint
	if _, err := point.SetCompressedY(&compressed); err != nil || !compressed.IsCanonicalVartime() || point.IsSmallOrder() {
		return PairedPubKey{}, errors.New("invalid legacy Ed25519 public key")
	}
	return PairedPubKey{primary, [ed25519.PubKeySize]byte(legacy), legacyCommitDisableHeight}, nil
}

// Bytes encodes the packed ML-DSA key, Ed25519 key and big-endian disable height.
func (k PairedPubKey) Bytes() []byte {
	return binary.BigEndian.AppendUint64(append(k.primary.Bytes(), k.legacy[:]...), uint64(k.disableHeight))
}

func NewPairedPubKeyFromBytes(bz []byte) (PairedPubKey, error) {
	if len(bz) != PairedPubKeySize {
		return PairedPubKey{}, errors.New("invalid paired public key size")
	}
	primary, err := NewPubKeyFromBytes(bz[:PubKeySize])
	if err != nil {
		return PairedPubKey{}, err
	}
	height := int64(binary.BigEndian.Uint64(bz[PairedPubKeySize-8:]))
	return NewPairedPubKey(primary, bz[PubKeySize:PairedPubKeySize-8], height)
}

func (PairedPubKey) Type() string                       { return PairedKeyType }
func (k PairedPubKey) Address() crypto.Address          { return k.Legacy().Address() }
func (k PairedPubKey) Primary() PubKey                  { return k.primary }
func (k PairedPubKey) Legacy() ed25519.PubKey           { return k.legacy[:] }
func (k PairedPubKey) LegacyCommitDisableHeight() int64 { return k.disableHeight }

// LegacyEnabled returns true while the compatibility precommit is required.
// A zero disable height leaves compatibility enabled indefinitely.
func (k PairedPubKey) LegacyEnabled(height int64) bool {
	return k.disableHeight == 0 || height < k.disableHeight
}

func (k PairedPubKey) VerifySignature(msg, sig []byte) bool {
	return k.primary.verify(msg, sig, []byte(consensusContext))
}

// registrationBytes encodes the chain ID with a uvarint byte-length prefix,
// followed by the complete paired public key, including the disable height.
func (k PairedPubKey) registrationBytes(chainID string) []byte {
	msg := binary.AppendUvarint(nil, uint64(len(chainID)))
	msg = append(msg, chainID...)
	return append(msg, k.Bytes()...)
}

// VerifyProofOfPossession lets applications check possession of the ML-DSA
// key before registration. Applications must also authenticate the validator
// requesting the registration.
func (k PairedPubKey) VerifyProofOfPossession(chainID string, proof []byte) bool {
	return chainID != "" && k.primary.verify(k.registrationBytes(chainID), proof, []byte(registrationContext))
}

func (k PairedPubKey) Equals(other crypto.PubKey) bool {
	o, ok := other.(PairedPubKey)
	return ok && k.disableHeight == o.disableHeight && k.legacy == o.legacy && k.primary.Equals(o.primary)
}

func (k PairedPubKey) MarshalJSON() ([]byte, error) {
	return json.Marshal(k.Bytes())
}

func (k *PairedPubKey) UnmarshalJSON(bz []byte) error {
	var raw []byte
	if err := json.Unmarshal(bz, &raw); err != nil {
		return err
	}
	key, err := NewPairedPubKeyFromBytes(raw)
	if err != nil {
		return err
	}
	*k = key
	return nil
}

// PairedPrivKey keeps both signing keys and the precommit sunset together.
type PairedPrivKey struct {
	primary       PrivKey
	legacy        [ed25519.PrivateKeySize]byte
	disableHeight int64
}

// NewPairedPrivKey combines independent signing keys. A zero disable height
// leaves Ed25519 precommits enabled indefinitely.
func NewPairedPrivKey(primary PrivKey, legacy ed25519.PrivKey, legacyCommitDisableHeight int64) (PairedPrivKey, error) {
	if primary.sk == nil || subtle.ConstantTimeCompare(primary.Bytes(), make([]byte, PrivKeySize)) == 1 ||
		len(legacy) != ed25519.PrivateKeySize || legacyCommitDisableHeight < 0 {
		return PairedPrivKey{}, errors.New("invalid paired private key or disable height")
	}
	// The stored public suffix must match the seed used by the signer.
	if subtle.ConstantTimeCompare(stded25519.NewKeyFromSeed(legacy[:ed25519.SeedSize]), legacy) != 1 {
		return PairedPrivKey{}, errors.New("invalid legacy Ed25519 private key")
	}
	return PairedPrivKey{primary, [ed25519.PrivateKeySize]byte(legacy), legacyCommitDisableHeight}, nil
}

func (PairedPrivKey) Type() string { return PairedKeyType }

func (k PairedPrivKey) PubKey() crypto.PubKey {
	return PairedPubKey{
		primary:       k.primary.PubKey().(PubKey),
		legacy:        [ed25519.PubKeySize]byte(k.legacy[ed25519.SeedSize:]),
		disableHeight: k.disableHeight,
	}
}

func (k PairedPrivKey) Bytes() []byte {
	return binary.BigEndian.AppendUint64(append(k.primary.Bytes(), k.legacy[:]...), uint64(k.disableHeight))
}

func NewPairedPrivKeyFromBytes(bz []byte) (PairedPrivKey, error) {
	if len(bz) != PairedPrivKeySize {
		return PairedPrivKey{}, errors.New("invalid paired private key size")
	}
	primary, err := NewPrivKeyFromBytes(bz[:PrivKeySize])
	if err != nil {
		return PairedPrivKey{}, err
	}
	height := int64(binary.BigEndian.Uint64(bz[PairedPrivKeySize-8:]))
	return NewPairedPrivKey(primary, bz[PrivKeySize:PairedPrivKeySize-8], height)
}

func (k PairedPrivKey) Equals(other crypto.PrivKey) bool {
	o, ok := other.(PairedPrivKey)
	return ok && subtle.ConstantTimeCompare(k.Bytes(), o.Bytes()) == 1
}

// Sign produces only the ML-DSA-65 consensus signature.
func (k PairedPrivKey) Sign(msg []byte) ([]byte, error) {
	return k.primary.sign(msg, []byte(consensusContext))
}

// ProofOfPossession proves control of the ML-DSA key for this pairing and chain.
func (k PairedPrivKey) ProofOfPossession(chainID string) ([]byte, error) {
	if chainID == "" || k.primary.sk == nil {
		return nil, errors.New("registration requires a chain ID and initialized paired private key")
	}
	msg := k.PubKey().(PairedPubKey).registrationBytes(chainID)
	return k.primary.sign(msg, []byte(registrationContext))
}

// SignLegacy signs the canonical precommit bytes without altering them.
func (k PairedPrivKey) SignLegacy(height int64, msg []byte) ([]byte, error) {
	if k.primary.sk == nil || height <= 0 {
		return nil, errors.New("invalid paired private key or precommit height")
	}
	if k.disableHeight != 0 && height >= k.disableHeight {
		return nil, nil
	}
	return ed25519.PrivKey(k.legacy[:]).Sign(msg)
}

func (k PairedPrivKey) MarshalJSON() ([]byte, error) {
	return json.Marshal(k.Bytes())
}

func (k *PairedPrivKey) UnmarshalJSON(bz []byte) error {
	var raw []byte
	if err := json.Unmarshal(bz, &raw); err != nil {
		return err
	}
	key, err := NewPairedPrivKeyFromBytes(raw)
	if err != nil {
		return err
	}
	*k = key
	return nil
}
