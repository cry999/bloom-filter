package main

import (
	"flag"
	"fmt"
	"iter"
	"log"
	"log/slog"
	"math"
	"math/rand"
	"os"
	"strings"

	bloomfilter "github.com/cry999/bloom-filter"
)

const defaultStringLength = 10

func main() {
	n := flag.Int("n", 10, "number of elements to add to the bloom filter")
	k := flag.Int("k", 3, "number of hash functions to use")
	m := flag.Int("m", 100, "size of the bloom filter index")
	queries := flag.Int("q", 0, "number of queries to test for false positives")

	seed := flag.Int64("seed", 42, "seed for random string generator")

	withHeader := flag.Bool("header", false, "print header row for CSV output")

	v := flag.Bool("v", false, "verbose output")
	vv := flag.Bool("vv", false, "more verbose output")

	flag.Parse()

	level := slog.LevelError
	if *vv {
		level = slog.LevelDebug
	} else if *v {
		level = slog.LevelInfo
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	}))

	if *n <= 0 || *k <= 0 || *m <= 0 {
		log.Fatalf("Invalid parameters: n, k and m must be positive")
	}
	theoretical := math.Pow(1-math.Exp(float64(-*k**n)/float64(*m)), float64(*k))
	if *queries <= 0 {
		*queries = min(
			10_000_000,
			int(math.Ceil(1_000/theoretical)),
		)
	}
	logger.Info(
		"settings",
		slog.Int("n", *n),
		slog.Int("k", *k),
		slog.Int("m", *m),
		slog.Int("queries", *queries),
		slog.Float64("theoretical_false_positive_rate", theoretical*100),
		slog.Int("seed", int(*seed)),
	)

	inputSrc := rand.NewSource(*seed)
	testSrc := rand.NewSource(*seed + 1)

	bf, err := bloomfilter.NewBloomFilter(*k, *m)
	if err != nil {
		logger.Error(
			"failed to create bloom filter",
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}
	for data := range initialData(*n, inputSrc) {
		bf.Add([]byte(data))
	}

	var total, failure int
	for range *queries {
		s, err := randBytes(testSrc, defaultStringLength)
		if err != nil {
			logger.Error(
				"failed to generate random string",
				slog.String("error", err.Error()),
			)
			os.Exit(1)
		}
		if bf.MaybeContains(append([]byte("I-"), s...)) {
			failure++
		}
		total++

		if total%100_000 == 0 {
			logger.Info(
				"progress",
				slog.Int("total", total),
				slog.Int("failures", failure),
				slog.Float64("progress", float64(total)/float64(*queries)*100),
			)
		}
	}

	if *withHeader {
		headers := []string{
			"k",
			"m",
			"n",
			"seed",
			"total_failures",
			"total_queries",
			"observed_false_positive_rate",
			"theoretical_false_positive_rate",
		}
		fmt.Println(strings.Join(headers, ","))
	}
	fmt.Printf("%d,%d,%d,%d,%d,%d,%.8f,%.8f\n",
		*k, *m, *n, *seed,
		total,
		failure,
		float64(failure)/float64(total)*100,
		theoretical*100,
	)
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randBytes(src rand.Source, length int) ([]byte, error) {
	b := make([]byte, length)
	r := rand.New(src)

	for i := range b {
		b[i] = charset[r.Intn(len(charset))]
	}
	return b, nil
}

func initialData(n int, src rand.Source) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for range n {
			b, err := randBytes(src, defaultStringLength)
			if err != nil {
				return
			}

			if !yield(b) {
				return
			}
		}
	}
}
