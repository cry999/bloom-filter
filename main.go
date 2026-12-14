package main

import (
	"bufio"
	"crypto/md5"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"iter"
	"os"
)

type BloomFilter struct {
	k     int
	index []bool
}

func NewBloomFilter(numHashes, indexSize int) (*BloomFilter, error) {
	if numHashes <= 0 || indexSize <= 0 {
		return nil, fmt.Errorf("invalid parameters: numHashes and indexSize must be positive")
	}
	return &BloomFilter{
		k:     numHashes,
		index: make([]bool, indexSize),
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
		h := md5.New()
		var seed [8]byte
		var digest [md5.Size]byte

		for i := range bf.k {
			binary.LittleEndian.PutUint64(seed[:], uint64(i))

			h.Write(seed[:])
			h.Write(data)
			digest := h.Sum(digest[:0])

			s := int(binary.BigEndian.Uint64(digest[:8]) % uint64(len(bf.index)))
			if !yield(s) {
				return
			}
		}
	}
}

func (bf *BloomFilter) Add(data []byte) {
	for h := range bf.hash(data) {
		bf.index[h] = true
	}
}

func (bf *BloomFilter) MaybeContains(data []byte) bool {
	for h := range bf.hash(data) {
		if !bf.index[h] {
			return false
		}
	}
	return true
}

func (bf *BloomFilter) Reset() {
	bf.index = make([]bool, len(bf.index))
}

func main() {
	datafile := flag.String("datafile", "", "Comma-separated list of strings to build the bloom filter index")
	numHashes := flag.Int("k", 3, "Number of hash functions to use")
	indexSize := flag.Int("m", 256, "Size of the bloom filter index")

	flag.Parse()

	// build bloom filter index
	if *datafile == "" {
		fmt.Fprintln(os.Stderr, "Please provide a datafile using the -datafile flag.")
		os.Exit(1)
	}

	var datasrc io.Reader
	if *datafile == "-" {
		datasrc = os.Stdin
	} else {
		f, err := os.Open(*datafile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()

		datasrc = f
	}

	bf, err := NewBloomFilterWithData(*numHashes, *indexSize, datasrc)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// serach for strings in the bloom filter index
	for _, data := range flag.Args() {
		fmt.Printf("Checking for %q in the database...\n", data)
		if bf.MaybeContains([]byte(data)) {
			fmt.Println("  possibly in the database.")
		} else {
			fmt.Println("  definitely not in the database.")
		}
	}
}
