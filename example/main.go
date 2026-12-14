package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	bloomfilter "github.com/cry999/bloom-filter"
)

func main() {
	datafile := flag.String("datafile", "", "List of strings to build the bloom filter index")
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

	bf, err := bloomfilter.NewBloomFilterWithData(*numHashes, *indexSize, datasrc)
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
