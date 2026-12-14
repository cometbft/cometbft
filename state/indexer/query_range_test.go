package indexer_test

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/libs/pubsub/query"
	"github.com/cometbft/cometbft/state/indexer"
)

func TestLookForRangesWithHeightKeepsTightestBounds(t *testing.T) {
	testCases := []struct {
		q         string
		lower     int64
		inclLower bool
		upper     int64
		inclUpper bool
	}{
		{q: "account.number > 10 AND account.number > 3 AND account.number < 20", lower: 10, upper: 20},
		{q: "account.number > 3 AND account.number > 10 AND account.number < 20", lower: 10, upper: 20},
		{q: "account.number >= 5 AND account.number > 5 AND account.number <= 7", lower: 5, upper: 7, inclUpper: true},
		{q: "account.number > 5 AND account.number >= 5 AND account.number <= 7", lower: 5, upper: 7, inclUpper: true},
		{q: "account.number > 1 AND account.number < 3 AND account.number < 10", lower: 1, upper: 3},
		{q: "account.number > 1 AND account.number <= 7 AND account.number < 7", lower: 1, upper: 7},
		{q: "account.number >= 1 AND account.number <= 7 AND account.number <= 9", lower: 1, inclLower: true, upper: 7, inclUpper: true},
	}

	for _, tc := range testCases {
		t.Run(tc.q, func(t *testing.T) {
			q, err := query.New(tc.q)
			require.NoError(t, err)

			ranges, indexes, _ := indexer.LookForRangesWithHeight(q.Syntax())
			require.Len(t, indexes, 3)
			r, ok := ranges["account.number"]
			require.True(t, ok)

			require.Equal(t, 0, r.LowerBound.(*big.Float).Cmp(big.NewFloat(float64(tc.lower))), "lower bound: got %v", r.LowerBound)
			require.Equal(t, tc.inclLower, r.IncludeLowerBound)
			require.Equal(t, 0, r.UpperBound.(*big.Float).Cmp(big.NewFloat(float64(tc.upper))), "upper bound: got %v", r.UpperBound)
			require.Equal(t, tc.inclUpper, r.IncludeUpperBound)
		})
	}
}

func TestLookForRangesWithHeightKeepsTightestHeightBounds(t *testing.T) {
	q, err := query.New("tx.height > 10 AND tx.height > 3 AND tx.height <= 20 AND tx.height <= 30")
	require.NoError(t, err)

	_, _, heightRange := indexer.LookForRangesWithHeight(q.Syntax())
	require.Equal(t, 0, heightRange.LowerBound.(*big.Float).Cmp(big.NewFloat(10)), "lower bound: got %v", heightRange.LowerBound)
	require.False(t, heightRange.IncludeLowerBound)
	require.Equal(t, 0, heightRange.UpperBound.(*big.Float).Cmp(big.NewFloat(20)), "upper bound: got %v", heightRange.UpperBound)
	require.True(t, heightRange.IncludeUpperBound)
}
