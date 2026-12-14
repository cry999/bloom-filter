# Repository Guidelines

## Project Structure & Module Organization

This repository contains a compact Go command-line Bloom filter implementation. `main.go` defines the `BloomFilter` type, constructors, hashing and lookup behavior, and the CLI entry point. `datafile.txt` is a small newline-delimited sample dataset for local runs. Module metadata is in `go.mod` (`github.com/cry999/bloom-filter`). Keep reusable Bloom filter logic separate from argument parsing inside `main.go`; if the project grows, move library code into a dedicated package and commands under `cmd/`.

## Build, Test, and Development Commands

- `go run . -datafile datafile.txt apple grape` builds the filter from the sample file and checks the supplied values.
- `go run . -datafile - apple` reads newline-delimited filter entries from standard input.
- `go build ./...` compiles every package and catches build errors.
- `go test ./...` runs all package tests; currently the repository has no `_test.go` files.
- `go vet ./...` reports suspicious Go constructs.
- `gofmt -w .` formats Go source before review.

The CLI accepts `-k` for the number of hashes and `-m` for the index size. Both must be positive.

## Coding Style & Naming Conventions

Follow standard Go conventions and let `gofmt` determine tabs, spacing, and import grouping. Use exported PascalCase names only for public APIs (`NewBloomFilter`, `MaybeContains`) and short camelCase names for local variables. Keep methods focused and return errors rather than printing outside `main`. Comments on exported identifiers should begin with the identifier when documentation is added.

## Testing Guidelines

Use Go's `testing` package and place tests beside the source in files ending `_test.go`. Prefer table-driven tests named for behavior, such as `TestNewBloomFilterRejectsInvalidSizes` and `TestBloomFilterMaybeContains`. Cover constructor validation, loading from an `io.Reader`, reset behavior, known insertions, and definite misses. Because Bloom filters permit false positives, do not assert that every uninserted value must miss unless the test parameters make that outcome deterministic.

## Commit & Pull Request Guidelines

History currently contains only `first commit`, so no established commit convention exists. Use concise, imperative subjects such as `Add table-driven BloomFilter tests`. Keep commits scoped to one logical change. Pull requests should explain the behavior changed, list verification commands, and call out CLI or data-format changes. Link relevant issues; include terminal output when it helps demonstrate user-visible CLI behavior. Screenshots are unnecessary for this text-only tool.
