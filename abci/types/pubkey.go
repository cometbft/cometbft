package types

import (
	fmt "fmt"

	"github.com/cometbft/cometbft/crypto/ed25519"
	cryptoenc "github.com/cometbft/cometbft/crypto/encoding"
	"github.com/cometbft/cometbft/crypto/secp256k1"
)

func Ed25519ValidatorUpdate(pk []byte, power int64) ValidatorUpdate {
	pke := ed25519.PubKey(pk)

	pkp, err := cryptoenc.PubKeyToProto(pke)
	if err != nil {
		panic(err)
	}

	return ValidatorUpdate{
		// Address:
		PubKey: pkp,
		Power:  power,
	}
}

// UpdateValidator returns a ValidatorUpdate for the public key bytes pk of the
// given key type. An empty key type means ed25519. The ed25519 and secp256k1
// paths do not validate pk. Any other key type is decoded through
// crypto/encoding, and UpdateValidator panics if the type is unsupported or pk
// is not a valid key of that type.
func UpdateValidator(pk []byte, power int64, keyType string) ValidatorUpdate {
	switch keyType {
	case "", ed25519.KeyType:
		return Ed25519ValidatorUpdate(pk, power)
	case secp256k1.KeyType:
		pke := secp256k1.PubKey(pk)
		pkp, err := cryptoenc.PubKeyToProto(pke)
		if err != nil {
			panic(err)
		}
		return ValidatorUpdate{
			// Address:
			PubKey: pkp,
			Power:  power,
		}
	default:
		pke, err := cryptoenc.PubKeyFromTypeAndBytes(keyType, pk)
		if err != nil {
			panic(fmt.Sprintf("validator update with key type %s: %v", keyType, err))
		}
		pkp, err := cryptoenc.PubKeyToProto(pke)
		if err != nil {
			panic(err)
		}
		return ValidatorUpdate{
			PubKey: pkp,
			Power:  power,
		}
	}
}
