package store

import (
	"errors"
	"fmt"
)

var (
	// ErrPruneInvalidHeight is returned when PruneBlocks is called with a
	// non-positive height.
	ErrPruneInvalidHeight = errors.New("height must be greater than 0")

	// ErrIncompletePartSet is returned when saving a block with an incomplete
	// part set.
	ErrIncompletePartSet = errors.New("BlockStore can only save complete block part sets")
)

// ErrNonContiguousBlock is returned when saving a block whose height is not
// the height following the latest block in the store.
type ErrNonContiguousBlock struct {
	Wanted int64
	Got    int64
}

func (e ErrNonContiguousBlock) Error() string {
	return fmt.Sprintf("BlockStore can only save contiguous blocks. Wanted %v, got %v", e.Wanted, e.Got)
}

// ErrSeenCommitHeightMismatch is returned when saving a block and a seen
// commit of a different height.
type ErrSeenCommitHeightMismatch struct {
	BlockHeight  int64
	CommitHeight int64
}

func (e ErrSeenCommitHeightMismatch) Error() string {
	return fmt.Sprintf("BlockStore cannot save seen commit of a different height (block: %d, commit: %d)",
		e.BlockHeight, e.CommitHeight)
}

// ErrPruneBeyondLatestHeight is returned when pruning beyond the latest
// height in the store.
type ErrPruneBeyondLatestHeight struct {
	Latest int64
}

func (e ErrPruneBeyondLatestHeight) Error() string {
	return fmt.Sprintf("cannot prune beyond the latest height %v", e.Latest)
}

// ErrPruneBelowBaseHeight is returned when pruning to a height lower than the
// base height of the store.
type ErrPruneBelowBaseHeight struct {
	Height int64
	Base   int64
}

func (e ErrPruneBelowBaseHeight) Error() string {
	return fmt.Sprintf("cannot prune to height %v, it is lower than base height %v", e.Height, e.Base)
}
