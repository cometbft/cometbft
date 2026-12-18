package state_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dbm "github.com/cometbft/cometbft-db"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	cmtrand "github.com/cometbft/cometbft/libs/rand"
	mempl "github.com/cometbft/cometbft/mempool"
	sm "github.com/cometbft/cometbft/state"
	"github.com/cometbft/cometbft/types"
)

func TestTxFilter(t *testing.T) {
	genDoc := randomGenesisDoc()
	genDoc.ConsensusParams.Block.MaxBytes = 3000
	genDoc.ConsensusParams.Evidence.MaxBytes = 1500

	// Max size of Txs is much smaller than size of block,
	// since we need to account for commits and evidence.
	testCases := []struct {
		tx    types.Tx
		isErr bool
	}{
		{types.Tx(cmtrand.Bytes(2153)), false},
		{types.Tx(cmtrand.Bytes(2154)), true},
		{types.Tx(cmtrand.Bytes(3000)), true},
	}

	for i, tc := range testCases {
		stateDB, err := dbm.NewDB("state", "memdb", os.TempDir())
		require.NoError(t, err)
		stateStore := sm.NewStore(stateDB, sm.StoreOptions{
			DiscardABCIResponses: false,
		})
		state, err := stateStore.LoadFromDBOrGenesisDoc(genDoc)
		require.NoError(t, err)

		f := sm.TxPreCheck(state)
		if tc.isErr {
			assert.NotNil(t, f(tc.tx), "#%v", i)
		} else {
			assert.Nil(t, f(tc.tx), "#%v", i)
		}
	}
}

// genesisWithValidators returns a genesis doc with n ed25519 validators and the
// given Block.MaxBytes.
func genesisWithValidators(n int, maxBytes int64) *types.GenesisDoc {
	genDoc := randomGenesisDoc()
	genDoc.Validators = make([]types.GenesisValidator, n)
	for i := range genDoc.Validators {
		pubKey := ed25519.GenPrivKey().PubKey()
		genDoc.Validators[i] = types.GenesisValidator{Address: pubKey.Address(), PubKey: pubKey, Power: 10}
	}
	genDoc.ConsensusParams.Block.MaxBytes = maxBytes
	genDoc.ConsensusParams.Evidence.MaxBytes = 50000 // as in the cosmoshub-4 genesis
	return genDoc
}

// requireTxLimit checks that f accepts the largest tx whose encoding fits
// maxDataBytes and rejects one byte more.
func requireTxLimit(t *testing.T, f mempl.PreCheckFunc, maxDataBytes int64) {
	t.Helper()
	n := maxDataBytes
	for types.ComputeProtoSizeForTxs([]types.Tx{make([]byte, n)}) > maxDataBytes {
		n--
	}
	require.NoError(t, f(types.Tx(make([]byte, n))))
	require.Error(t, f(types.Tx(make([]byte, n+1))))
}

// Regression for #6180: a chain whose validators use ed25519 keys, with the
// cosmoshub-4 genesis values (125 validators, Block.MaxBytes 200000), must not
// reserve ML-DSA-65-sized signatures for its commit. TxPreCheck used to panic
// with "Negative MaxDataBytesNoEvidence" when a node started from such a
// genesis.
func TestTxPreCheckReservesCommitForValidatorKeyTypes(t *testing.T) {
	genDoc := genesisWithValidators(125, 200000)
	genDoc.ConsensusParams.Validator.PubKeyTypes = []string{types.ABCIPubKeyTypeEd25519}
	state, err := sm.MakeGenesisState(genDoc)
	require.NoError(t, err)

	var f mempl.PreCheckFunc
	require.NotPanics(t, func() { f = sm.TxPreCheck(state) })

	requireTxLimit(t, f, 200000-types.MaxOverheadForBlock-types.MaxHeaderBytes-types.MaxCommitOverheadBytes-125*ed25519CommitSigReserve)
}

// Allowing ml_dsa_65 in the params does not change the reserve while no
// validator uses it, so a governance proposal that allows it does not halt a
// chain whose Block.MaxBytes only fits ed25519 commits.
func TestTxPreCheckIgnoresAllowedKeyTypesNoValidatorUses(t *testing.T) {
	genDoc := genesisWithValidators(125, 200000)
	genDoc.ConsensusParams.Validator.PubKeyTypes = []string{types.ABCIPubKeyTypeEd25519, types.ABCIPubKeyTypeMlDsa65}
	state, err := sm.MakeGenesisState(genDoc)
	require.NoError(t, err)

	var f mempl.PreCheckFunc
	require.NotPanics(t, func() { f = sm.TxPreCheck(state) })
	requireTxLimit(t, f, 200000-types.MaxOverheadForBlock-types.MaxHeaderBytes-types.MaxCommitOverheadBytes-125*ed25519CommitSigReserve)
}

// Each validator's signature is reserved at the size of its own key type. A
// set whose actual commit does not fit Block.MaxBytes still panics, as
// documented on MaxDataBytes.
func TestTxPreCheckReservesEachValidatorsKeyType(t *testing.T) {
	addMlDsaValidator := func(genDoc *types.GenesisDoc) {
		mlPriv, err := mldsa65.GenPrivKey()
		require.NoError(t, err)
		mlKey := mlPriv.PubKey()
		genDoc.Validators = append(genDoc.Validators, types.GenesisValidator{Address: mlKey.Address(), PubKey: mlKey, Power: 10})
		genDoc.ConsensusParams.Validator.PubKeyTypes = []string{types.ABCIPubKeyTypeEd25519, types.ABCIPubKeyTypeMlDsa65}
	}
	mlDsaCommitSigReserve := mldsa65.SignatureSize + 46 + 3

	genDoc := genesisWithValidators(1, 1000000)
	addMlDsaValidator(genDoc)
	state, err := sm.MakeGenesisState(genDoc)
	require.NoError(t, err)
	requireTxLimit(t, sm.TxPreCheck(state),
		1000000-types.MaxOverheadForBlock-types.MaxHeaderBytes-types.MaxCommitOverheadBytes-ed25519CommitSigReserve-int64(mlDsaCommitSigReserve))

	// 60 ML-DSA-65 validators need about 200 KB for their commit.
	genDoc = genesisWithValidators(0, 200000)
	for range 60 {
		addMlDsaValidator(genDoc)
	}
	state, err = sm.MakeGenesisState(genDoc)
	require.NoError(t, err)
	require.Panics(t, func() { sm.TxPreCheck(state) })
}

// The next block carries the commit of LastValidators, which can be larger than
// the current set when the set shrinks.
func TestTxPreCheckReservesCommitOfLargestValidatorSet(t *testing.T) {
	genDoc := genesisWithValidators(10, 1000000)
	state, err := sm.MakeGenesisState(genDoc)
	require.NoError(t, err)
	state.LastValidators = state.Validators.Copy()
	state.Validators = types.NewValidatorSet(state.LastValidators.Copy().Validators[:4])
	state.NextValidators = state.Validators.Copy()

	requireTxLimit(t, sm.TxPreCheck(state),
		1000000-types.MaxOverheadForBlock-types.MaxHeaderBytes-types.MaxCommitOverheadBytes-10*ed25519CommitSigReserve)
}
