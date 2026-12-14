// Package bloomfilter implements a simple Bloom filter data structure in Go.
package bloomfilter

import (
	"bufio"
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"io"
	"iter"
)

type BloomFilter struct {
	k     int // number of hash functions
	m     int // number of bits in the filter
	index bitset
}

func NewBloomFilter(numHashes, indexSize int) (*BloomFilter, error) {
	if numHashes <= 0 || indexSize <= 0 {
		return nil, fmt.Errorf("invalid parameters: numHashes and indexSize must be positive")
	}
	return &BloomFilter{
		k:     numHashes,
		m:     indexSize,
		index: newBitset(indexSize),
	}, nil
}

func NewBloomFilterWithData(numHashes, indexSize int, data io.Reader) (*BloomFilter, error) {
	bf, err := NewBloomFilter(numHashes, indexSize)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		bf.Add(scanner.Bytes())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return bf, nil
}

func (bf *BloomFilter) hash(data []byte) iter.Seq[int] {
	return func(yield func(int) bool) {
		const half = md5.Size / 2

		d := md5.Sum(data)
		h1 := binary.BigEndian.Uint64(d[:half])
		h2 := binary.BigEndian.Uint64(d[half:])

		i, s := h1%uint64(bf.m), h2%uint64(bf.m)|1

		for range bf.k {
			if !yield(int(i)) {
				return
			}
			i = (i + s) % uint64(bf.m)
		}
	}
}

func (bf *BloomFilter) Add(data []byte) {
	for h := range bf.hash(data) {
		bf.index.Set(h)
	}
}

func (bf *BloomFilter) MaybeContains(data []byte) bool {
	for h := range bf.hash(data) {
		if !bf.index.Contains(h) {
			return false
		}
	}
	return true
}

func (bf *BloomFilter) Reset() {
	bf.index.Clear()
}
