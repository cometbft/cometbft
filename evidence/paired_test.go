package evidence_test

import (
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/evidence"
	"github.com/cometbft/cometbft/evidence/mocks"
	"github.com/cometbft/cometbft/internal/test"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sm "github.com/cometbft/cometbft/state"
	smmocks "github.com/cometbft/cometbft/state/mocks"
	"github.com/cometbft/cometbft/types"
)

func pairedValidator(t *testing.T, legacy ed25519.PrivKey) (types.MockPV, *types.ValidatorSet) {
	t.Helper()
	primary, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	key, err := mldsa65.NewPairedPrivKey(primary, legacy, 0)
	require.NoError(t, err)
	pv := types.NewMockPVWithParams(key, false, false)
	return pv, types.NewValidatorSet([]*types.Validator{pv.ExtractIntoValidator(defaultVotingPower)})
}

func TestPairedDuplicateVoteEvidence(t *testing.T) {
	pv, vals := pairedValidator(t, ed25519.GenPrivKey())
	block := makeBlockID([]byte("block"), 1, []byte("parts"))
	first := types.MakeVoteNoError(t, pv, evidenceChainID, 0, 10, 1, cmtproto.PrecommitType, types.BlockID{}, defaultEvidenceTime)
	second := types.MakeVoteNoError(t, pv, evidenceChainID, 0, 10, 1, cmtproto.PrecommitType, block, defaultEvidenceTime)
	ev, err := types.NewDuplicateVoteEvidence(first, second, defaultEvidenceTime, vals)
	require.NoError(t, err)
	require.NoError(t, ev.ValidateBasic())
	require.NoError(t, evidence.VerifyDuplicateVote(ev, evidenceChainID, vals))
	require.Empty(t, ev.VoteA.LegacySignature)
	require.Empty(t, ev.VoteB.LegacySignature)
	require.Len(t, first.LegacySignature, ed25519.SignatureSize)
	require.Len(t, second.LegacySignature, ed25519.SignatureSize)

	// Changing the compatibility attachments cannot change the evidence ID.
	second.LegacySignature[0] ^= 1
	again, err := types.NewDuplicateVoteEvidence(first, second, defaultEvidenceTime, vals)
	require.NoError(t, err)
	require.Equal(t, ev.Hash(), again.Hash())
	again.VoteA.LegacySignature = first.LegacySignature
	require.Error(t, again.ValidateBasic())
	require.Error(t, evidence.VerifyDuplicateVote(again, evidenceChainID, vals))

	// A valid legacy precommit cannot be submitted as a primary signature.
	ev.VoteA.Signature = first.LegacySignature
	require.ErrorIs(t, evidence.VerifyDuplicateVote(ev, evidenceChainID, vals), types.ErrVoteInvalidSignature)
}

func TestPairedLightClientAttackEvidence(t *testing.T) {
	const height = 10
	legacy := ed25519.GenPrivKey()
	pv, vals := pairedValidator(t, legacy)
	hp := types.DefaultConsensusParams().HashedParams(vals, vals)
	header := makeHeaderRandom(height)
	header.ValidatorsHash = vals.HashForHeight(height)
	header.NextValidatorsHash = vals.HashForHeight(height + 1)
	header.ConsensusHash = types.HashConsensusParams(hp)
	sign := func(h types.Header) *types.SignedHeader {
		id := makeBlockID(h.Hash(), 1, []byte("parts"))
		vote := types.MakeVoteNoError(t, pv, evidenceChainID, 0, h.Height, 1, cmtproto.PrecommitType, id, h.Time)
		return &types.SignedHeader{
			Header:       &h,
			HashedParams: hp,
			Commit:       &types.Commit{Height: h.Height, Round: vote.Round, BlockID: id, Signatures: []types.CommitSig{vote.CommitSig()}},
		}
	}
	trusted := sign(*header)
	header.DataHash = makeHeaderRandom(height).DataHash
	conflict := sign(*header)
	ev := &types.LightClientAttackEvidence{
		ConflictingBlock:    &types.LightBlock{SignedHeader: conflict, ValidatorSet: vals},
		CommonHeight:        height,
		ByzantineValidators: vals.Validators,
		TotalVotingPower:    vals.TotalVotingPower(),
		Timestamp:           header.Time,
	}
	verify := func() error {
		return evidence.VerifyLightClientAttack(ev, trusted, trusted, vals, header.Time, time.Hour)
	}

	require.NoError(t, ev.ValidateBasic())
	require.NoError(t, verify())
	legacyCommit := conflict.Commit.LegacyCommit()
	conflict.Commit.Signatures[0].LegacySignature = nil
	require.NoError(t, verify())
	conflict.Commit.Signatures[0].Signature[0] ^= 1
	require.Error(t, verify())
	conflict.Commit.Signatures[0].Signature[0] ^= 1

	// A different primary key can have the same legacy address.
	_, rotated := pairedValidator(t, legacy)
	ev.ByzantineValidators = rotated.Validators
	require.Error(t, verify())

	// A legacy projection is a valid signed header for old clients. It is
	// insufficient to establish misbehavior by the native validator.
	legacyVals := types.NewValidatorSet([]*types.Validator{vals.Validators[0].LegacyValidator(height)})
	conflict.HashedParams = nil
	conflict.Commit = legacyCommit
	ev.ConflictingBlock.ValidatorSet = legacyVals
	ev.ByzantineValidators = legacyVals.Validators
	require.NoError(t, ev.ValidateBasic())
	require.NoError(t, legacyVals.VerifyCommitLightAllSignatures(evidenceChainID, legacyCommit.BlockID, height, legacyCommit))
	require.Error(t, verify())
}

func TestLunaticEvidenceCannotSkipPairedActivation(t *testing.T) {
	const height, commonHeight int64 = 10, 4
	ev, trusted, common := makeLunaticEvidence(t, height, commonHeight, 4, 2, 2,
		defaultEvidenceTime, defaultEvidenceTime.Add(time.Hour))
	_, paired := pairedValidator(t, ed25519.GenPrivKey())
	state := sm.State{
		LastBlockTime:   defaultEvidenceTime.Add(2 * time.Hour),
		LastBlockHeight: height + 1,
		Validators:      paired,
		LastValidators:  paired,
		ConsensusParams: *types.DefaultConsensusParams(),
	}
	store := &smmocks.Store{}
	store.On("Load").Return(state, nil)
	store.On("LoadValidators", commonHeight).Return(common.ValidatorSet, nil)
	store.On("LoadValidators", height).Return(paired, nil)
	blocks := &mocks.BlockStore{}
	blocks.On("LoadBlockMeta", commonHeight).Return(&types.BlockMeta{Header: *common.Header})
	blocks.On("LoadBlockMeta", height).Return(&types.BlockMeta{Header: *trusted.Header})
	blocks.On("LoadBlockCommit", commonHeight).Return(common.Commit)
	blocks.On("LoadBlockCommit", height).Return(trusted.Commit)
	pool, err := evidence.NewPool(dbm.NewMemDB(), store, blocks)
	require.NoError(t, err)
	require.NoError(t, ev.ValidateBasic())
	require.Error(t, pool.AddEvidence(ev))
}

// Only keys present in both sets can implicate validators at the common
// height. A rotated key still has to verify against the conflicting set.
func TestPairedLunaticEvidenceWithRotatedKey(t *testing.T) {
	const height, commonHeight = 10, 4
	stable, _ := pairedValidator(t, ed25519.GenPrivKey())
	legacy := ed25519.GenPrivKey()
	oldKey, _ := pairedValidator(t, legacy)
	newKey, _ := pairedValidator(t, legacy)
	commonVals := types.NewValidatorSet([]*types.Validator{
		stable.ExtractIntoValidator(10), oldKey.ExtractIntoValidator(10),
	})
	vals := types.NewValidatorSet([]*types.Validator{
		stable.ExtractIntoValidator(10), newKey.ExtractIntoValidator(10),
	})
	hp := types.DefaultConsensusParams().HashedParams(vals, vals)
	h := makeHeaderRandom(height)
	h.ValidatorsHash = vals.HashForHeight(height)
	h.NextValidatorsHash = vals.HashForHeight(height + 1)
	h.ConsensusHash = types.HashConsensusParams(hp)
	id := makeBlockID(h.Hash(), 1, []byte("parts"))
	commit, err := test.MakeCommit(id, height, 1, vals, []types.PrivValidator{stable, newKey}, evidenceChainID, h.Time)
	require.NoError(t, err)
	ev := &types.LightClientAttackEvidence{
		ConflictingBlock: &types.LightBlock{
			SignedHeader: &types.SignedHeader{Header: h, Commit: commit, HashedParams: hp},
			ValidatorSet: vals,
		},
		CommonHeight:     commonHeight,
		TotalVotingPower: commonVals.TotalVotingPower(),
		Timestamp:        h.Time,
	}
	common := &types.SignedHeader{Header: makeHeaderRandom(commonHeight)}
	trusted := &types.SignedHeader{Header: makeHeaderRandom(height)}
	ev.ByzantineValidators = ev.GetByzantineValidators(commonVals, trusted)
	require.Len(t, ev.ByzantineValidators, 1)
	require.Equal(t, stable.PrivKey.PubKey().Address(), ev.ByzantineValidators[0].Address)
	require.NoError(t, ev.ValidateBasic())
	require.NoError(t, evidence.VerifyLightClientAttack(ev, common, trusted, commonVals, h.Time, time.Hour))

	i, _ := vals.GetByAddress(legacy.PubKey().Address())
	commit.Signatures[i].Signature[0] ^= 1
	require.Error(t, evidence.VerifyLightClientAttack(ev, common, trusted, commonVals, h.Time, time.Hour))
	commit.Signatures[i].Signature[0] ^= 1

	// Exactly 1/3 of trusted power with an unchanged signing key is insufficient.
	commonVals = types.NewValidatorSet([]*types.Validator{
		stable.ExtractIntoValidator(10), oldKey.ExtractIntoValidator(20),
	})
	ev.TotalVotingPower = commonVals.TotalVotingPower()
	require.ErrorAs(t, evidence.VerifyLightClientAttack(ev, common, trusted, commonVals, h.Time, time.Hour), &types.ErrNotEnoughVotingPowerSigned{})
}
