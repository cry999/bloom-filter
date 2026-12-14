package bloomfilter

type bitset []uint64

const wordSize = 64

func newBitset(size int) bitset {
	n := (size-1)/wordSize + 1
	return make(bitset, n)
}

func (b bitset) Set(i int) {
	word, bit := i/wordSize, i%wordSize
	b[word] |= 1 << bit
}

func (b bitset) Contains(i int) bool {
	word, bit := i/wordSize, i%wordSize
	return b[word]&(1<<bit) != 0
}

func (b bitset) Clear() { clear(b) }
