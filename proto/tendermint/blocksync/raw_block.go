package blocksync

// RawBlock is a serialized tendermint.types.Block that is not decoded, so that it keeps every byte.
type RawBlock []byte

func (b RawBlock) Marshal() ([]byte, error)         { return b, nil }
func (b RawBlock) MarshalTo(bz []byte) (int, error) { return copy(bz, b), nil }
func (b RawBlock) MarshalToSizedBuffer(bz []byte) (int, error) {
	return copy(bz[len(bz)-len(b):], b), nil
}
func (b RawBlock) Size() int { return len(b) }

func (b *RawBlock) Unmarshal(bz []byte) error {
	*b = append((*b)[:0], bz...)
	return nil
}
