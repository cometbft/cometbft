package types

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
)

func TestPairedValidatorUpdates(t *testing.T) {
	ed1, ed2 := ed25519.GenPrivKey(), ed25519.GenPrivKey()
	pq1, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	pq2, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	val := func(ed ed25519.PrivKey, pq mldsa65.PrivKey, sunset int64) *Validator {
		pair, err := mldsa65.NewPairedPrivKey(pq, ed, sunset)
		require.NoError(t, err)
		return NewValidator(pair.PubKey(), 1)
	}
	legacy := []*Validator{NewValidator(ed1.PubKey(), 1), NewValidator(ed2.PubKey(), 1)}
	set := NewValidatorSet(legacy)
	edRoot := set.Hash()
	for _, invalid := range [][]*Validator{
		{val(ed1, pq1, 0)},
		{val(ed1, pq1, 0), val(ed2, pq1, 0)},
		{val(ed1, pq1, 0), val(ed2, pq2, 9)},
	} {
		require.Error(t, set.UpdateWithChangeSet(invalid))
		require.Equal(t, edRoot, set.Hash())
	}
	require.NoError(t, set.UpdateWithChangeSet([]*Validator{val(ed1, pq1, 0), val(ed2, pq2, 0)}))
	require.NoError(t, set.ValidateBasic())
	require.Equal(t, edRoot, set.HashForHeight(1))
	require.NotEqual(t, edRoot, set.Hash())
	require.Error(t, set.UpdateWithChangeSet(legacy))
	bad := set.Copy()
	bad.Proposer = bad.Proposer.LegacyValidator(1)
	require.Error(t, bad.ValidateBasic())
}
