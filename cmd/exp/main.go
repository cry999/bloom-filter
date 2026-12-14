package main

import (
	"flag"
	"fmt"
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

	f, err := initialData(*n, inputSrc)
	if err != nil {
		logger.Error("failed to initialize", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer f.Close()

	bf, err := bloomfilter.NewBloomFilterWithData(*k, *m, f)
	if err != nil {
		logger.Error(
			"failed to create bloom filter",
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	var total, failure int
	for range *queries {
		s, err := randomString(testSrc, defaultStringLength)
		if err != nil {
			logger.Error(
				"failed to generate random string",
				slog.String("error", err.Error()),
			)
			os.Exit(1)
		}
		if bf.MaybeContains([]byte("I-" + s)) {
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
		float64(failure)/float64(total),
		theoretical,
	)
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomString(src rand.Source, length int) (string, error) {
	b := make([]byte, length)
	r := rand.New(src)

	for i := range b {
		b[i] = charset[r.Intn(len(charset))]
	}
	return string(b), nil
}

func initialData(n int, src rand.Source) (*os.File, error) {
	filename := fmt.Sprintf("exp-n=%d.txt", n)
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		uniq := make(map[string]struct{})
		f, err := os.Create(filename)
		if err != nil {
			return nil, fmt.Errorf("failed to create initial data file: %w", err)
		}
		for len(uniq) < n {
			s, err := randomString(src, defaultStringLength)
			if err != nil {
				return nil, fmt.Errorf("failed to generate random string: %w", err)
			}
			if _, ok := uniq[s]; ok {
				continue
			}
			uniq[s] = struct{}{}
			f.WriteString("T-" + s + "\n")
		}
		if _, err := f.Seek(0, 0); err != nil {
			return nil, fmt.Errorf("failed to seek initial data file: %w", err)
		}
		return f, nil
	} else {
		f, err := os.Open(filename)
		if err != nil {
			return nil, fmt.Errorf("failed to open initial data file: %w", err)
		}
		return f, nil
	}
}
