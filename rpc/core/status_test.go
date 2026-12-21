package core

import (
	"testing"

	"github.com/stretchr/testify/require"

	dbm "github.com/cometbft/cometbft-db"

	"github.com/cometbft/cometbft/crypto/ed25519"
	sm "github.com/cometbft/cometbft/state"
	"github.com/cometbft/cometbft/state/mocks"
	"github.com/cometbft/cometbft/types"
)

// fastLoaderStore is a state store that implements LoadValidatorsFast. Its
// embedded mock has no expectations, so a call to LoadValidators fails the
// test.
type fastLoaderStore struct {
	sm.Store
	valSet    *types.ValidatorSet
	fastLoads int
}

func (s *fastLoaderStore) LoadValidatorsFast(int64) (*types.ValidatorSet, error) {
	s.fastLoads++
	return s.valSet, nil
}

func TestValidatorAtHeightUsesFastLoader(t *testing.T) {
	pk := ed25519.GenPrivKey().PubKey()
	valSet := types.NewValidatorSet([]*types.Validator{types.NewValidator(pk, 42)})

	store := &fastLoaderStore{Store: mocks.NewStore(t), valSet: valSet}
	env := &Environment{StateStore: store, PubKey: pk}

	val := env.validatorAtHeight(7)
	require.NotNil(t, val)
	require.Equal(t, int64(42), val.VotingPower)
	require.Equal(t, 1, store.fastLoads)
}

// The default state store must keep providing the fast path, or /status
// silently goes back to replaying proposer priorities on every call.
func TestDefaultStateStoreImplementsFastValidatorLoader(t *testing.T) {
	store := sm.NewStore(dbm.NewMemDB(), sm.StoreOptions{})
	_, ok := store.(fastValidatorLoader)
	require.True(t, ok)
}

func TestValidatorAtHeightFallsBackToLoadValidators(t *testing.T) {
	pk := ed25519.GenPrivKey().PubKey()
	valSet := types.NewValidatorSet([]*types.Validator{types.NewValidator(pk, 42)})

	store := mocks.NewStore(t)
	store.On("LoadValidators", int64(7)).Return(valSet, nil).Once()
	env := &Environment{StateStore: store, PubKey: pk}

	val := env.validatorAtHeight(7)
	require.NotNil(t, val)
	require.Equal(t, int64(42), val.VotingPower)
}
