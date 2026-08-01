# go-p5-regexp

[![Go Reference](https://pkg.go.dev/badge/github.com/tkuchiki/go-p5-regexp.svg)](https://pkg.go.dev/github.com/tkuchiki/go-p5-regexp)
[![Test](https://github.com/tkuchiki/go-p5-regexp/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/tkuchiki/go-p5-regexp/actions/workflows/test.yml)

Perl 5 regular expressions for Go—no cgo or external Perl required.

> [!WARNING]
> This project is experimental. Its API may change before the first stable release.

`go-p5-regexp` bundles a pure-Go translation of the actual Perl 5 regular
expression engine. It is intended for patterns that need Perl features
unavailable in Go's RE2-based [`regexp`](https://pkg.go.dev/regexp), such as
lookbehind and backreferences.

The goal is Perl 5 regex behavior through a familiar Go API. It does not aim
for drop-in compatibility with `regexp` or to outperform RE2.

> [!NOTE]
> This repository includes an approximately 48 MiB pure-Go translation of the
> Perl runtime. Bundling the runtime makes the library self-contained: it does
> not depend on a system Perl installation or cgo, uses a fixed Perl version,
> and supports normal Go cross-compilation. The trade-off is a larger repository
> and module download, as well as increased build time and build-cache usage.
> Applications that import this package also include the required runtime code
> and data in their compiled binaries; the exact binary-size increase depends
> on the Go toolchain, target platform, and build options.

The regex-only runtime introduced after v0.1.0 removes Perl's unused optional
XS extensions and unused bridge entry points. On darwin/arm64 with Go 1.26.5,
the checked-in runtime is 49,639,479 bytes and a stripped minimal consumer is
11,037,394 bytes. Run the size harness in `benchmarks/size` for the current
toolchain and target.

## Installation

```console
go get github.com/tkuchiki/go-p5-regexp
```

`go-p5-regexp` requires Go 1.25 or later.

## Usage

```go
package main

import (
	"fmt"
	"log"

	p5regexp "github.com/tkuchiki/go-p5-regexp"
)

func main() {
	re, err := p5regexp.Compile(`(?<=user-)([a-z]+)-\1`)
	if err != nil {
		log.Fatal(err)
	}
	defer re.Close()

	matched, err := re.MatchString("user-perl-perl")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(matched) // true

	matches, err := re.FindAllString("user-go-go user-p5-p5", -1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(matches) // [go-go p5-p5]
}
```

For explicit lifecycle management, create an `Engine`:

```go
engine, err := p5regexp.NewEngine()
if err != nil {
	return err
}
defer engine.Close()

re, err := engine.Compile(`(\w+)-\1`)
```

An `Engine` owns the compiled patterns created through it. Calls are safe for
concurrent use. All Engines share the private embedded Perl runtime, whose
typed bridge serializes entry into the interpreter.

## API and semantics

The initial API includes matching, the first match and submatches, byte-index
results, and the corresponding `FindAll*` operations for both `string` and
`[]byte` inputs.

- Matching methods return an `error` because Perl-level and interpreter errors
  can occur while running a pattern.
- `FindAll*` returns successive non-overlapping matches. After an empty match,
  the search advances by one byte to ensure progress.
- The `n` argument follows Go's convention: negative means all matches, zero
  means no matches, and a positive value limits the result count.
- Index methods return byte offsets into the original Go input.
- The initial implementation is byte-oriented. A separate Unicode mode is not
  implemented yet.
- A compiled `Regexp` belongs to its `Engine` and should be closed when it is
  no longer needed.

## Performance

Patterns are compiled once and matching calls use a typed bridge that returns
capture byte offsets directly; no Perl source is generated or evaluated on the
match path. The standard Go regexp package remains preferred when its syntax is
sufficient, especially when linear-time execution is required.

See [benchmarks](benchmarks/README.md) for the reproducible comparison with Go
`regexp` and native Perl, including input-scaling and backtracking-sensitive cases.

Representative typed-bridge results from Apple M2, Go 1.26.5, and embedded
Perl 5.42.2 are shown below. These rows are medians from five focused 500 ms
runs after the regex-only runtime reduction.

```text
goos: darwin
goarch: arm64
cpu: Apple M2

BenchmarkSimpleMatch/stdlib-8                                      209.3 ns/op
BenchmarkSimpleMatch/go-p5-regexp-8                               2667   ns/op
BenchmarkLinearMatch/bytes=1024/stdlib-8                          12076   ns/op
BenchmarkLinearMatch/bytes=1024/go-p5-regexp-8                     2255   ns/op
BenchmarkLinearMatch/bytes=32768/stdlib-8                         629172   ns/op
BenchmarkLinearMatch/bytes=32768/go-p5-regexp-8                    18869   ns/op
BenchmarkPerlFeatureBackreference-8                                2183   ns/op
BenchmarkPerlFeatureLookbehind-8                                   2809   ns/op
```

Reproduce the comparison with the matching native Perl version:

```console
P5REGEXP_GO_COUNT=5 \
P5REGEXP_GO_BENCHTIME=500ms \
P5REGEXP_BENCH_SECONDS=0.25 \
P5REGEXP_PERL=/opt/homebrew/bin/perl \
./benchmarks/run.sh
```

## Security

Perl regular expressions use backtracking and can take exponential time for
some pattern/input combinations. Do not accept untrusted patterns, limit input
sizes at the application boundary, and use Go's standard `regexp` when linear
time guarantees are required.

The embedded runtime does not currently expose cancellation. A pathological
regular expression can spend a long time inside the Perl regex engine, so a
goroutine or context timeout cannot guarantee that matching work has stopped.

## Embedded runtime and licenses

The generated runtime is checked into `internal/p5runtime` so normal Go builds
do not run Docker, a C compiler, or Perl. Its exact inputs and regeneration
instructions are in [`runtime-src`](runtime-src/README.md). Third-party
copyright and license information is recorded in
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) and [`LICENSES`](LICENSES/).
