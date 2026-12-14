package bloomfilter

import (
	"encoding/binary"
	"testing"
)

var benchmarkContainsResult bool

func BenchmarkBloomFilterOptimalParameters(b *testing.B) {
	const numItems = 100_000

	tests := []struct {
		name      string
		indexSize int
		numHashes int
	}{
		{name: "r=0.05/k=14", indexSize: 2_000_000, numHashes: 14},
		{name: "r=0.1/k=7", indexSize: 1_000_000, numHashes: 7},
		{name: "r=0.2/k=3", indexSize: 500_000, numHashes: 3},
		{name: "r=0.5/k=1", indexSize: 200_000, numHashes: 1},
		{name: "r=1/k=1", indexSize: 100_000, numHashes: 1},
		{name: "r=2/k=1", indexSize: 50_000, numHashes: 1},
		{name: "r=5/k=1", indexSize: 20_000, numHashes: 1},
	}

	inserted := benchmarkValues(numItems, 0)
	absent := benchmarkValues(numItems, 1)

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			populated, err := NewBloomFilter(tt.numHashes, tt.indexSize)
			if err != nil {
				b.Fatal(err)
			}
			for _, value := range inserted {
				populated.Add(value)
			}

			b.Run("Add", func(b *testing.B) {
				bf, err := NewBloomFilter(tt.numHashes, tt.indexSize)
				if err != nil {
					b.Fatal(err)
				}

				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					bf.Add(inserted[i%len(inserted)])
				}
			})

			b.Run("MaybeContains/Present", func(b *testing.B) {
				var found bool
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					found = populated.MaybeContains(inserted[i%len(inserted)])
				}
				benchmarkContainsResult = found
			})

			b.Run("MaybeContains/Absent", func(b *testing.B) {
				var found bool
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					found = populated.MaybeContains(absent[i%len(absent)])
				}
				benchmarkContainsResult = found
			})
		})
	}
}

func benchmarkValues(count int, namespace byte) [][]byte {
	values := make([][]byte, count)
	for i := range values {
		value := make([]byte, 9)
		value[0] = namespace
		binary.LittleEndian.PutUint64(value[1:], uint64(i))
		values[i] = value
	}
	return values
}
