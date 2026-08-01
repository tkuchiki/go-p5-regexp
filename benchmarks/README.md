# Benchmarks

The benchmark suite compares three execution paths:

1. Go's standard `regexp` package, backed by RE2-style linear-time matching.
2. `go-p5-regexp`, including its bridge into the embedded runtime and result
   decoding.
3. Native Perl running its benchmark loop in a persistent process.

Run the complete suite from the repository root:

```console
./benchmarks/run.sh
```

The default Go benchmark runs each case three times for one second. The native
Perl harness calibrates each case to at least 250 ms. These can be changed with:

```console
P5REGEXP_GO_COUNT=5 \
P5REGEXP_GO_BENCHTIME=2s \
P5REGEXP_BENCH_SECONDS=0.5 \
P5REGEXP_PERL=/opt/homebrew/bin/perl \
./benchmarks/run.sh
```

## Cases

- `SimpleMatch` measures fixed overhead on a small, ordinary pattern.
- `LinearMatch` and `LinearNoMatch` show total cost as the input grows.
- `AdversarialNoMatch` uses `\A(a|aa)+\z` on a failing input. RE2 evaluates
  this in linear time, while a backtracking engine may explore many paths.
  Inputs are intentionally small because pathological regexes cannot currently
  be interrupted reliably inside the embedded Perl engine.
- `PerlFeatureBackreference` and `PerlFeatureLookbehind` exercise syntax that
  Go's standard `regexp` does not support, so only `go-p5-regexp` and native
  Perl have corresponding results.
- `CompileAndRelease` measures pattern lifecycle cost. For `go-p5-regexp` this
  includes the typed bridge and runtime handle release.

## Interpreting results

The Go standard and `go-p5-regexp` numbers use the same Go benchmark process.
The native Perl numbers come from a separate Perl-native timing loop so process
startup is not included. They are useful as an engine baseline, but should not
be treated as a perfectly controlled cross-language microbenchmark.

`go-p5-regexp` compiles patterns once and invokes the embedded Perl regex
engine through a typed bridge. Each match copies the subject into the private
runtime and decodes capture byte offsets; it does not evaluate generated Perl
source.

Go's `regexp` guarantees linear-time execution with respect to input size.
Perl provides a richer grammar, including backreferences and lookbehind, but
uses backtracking and does not provide that guarantee. Compare both absolute
cost and the growth trend across input sizes.

For the closest native comparison, use the same Perl version recorded in
`runtime-src/README.md` and record both versions alongside any published result.

## Result snapshots

Detailed result snapshots are maintained in the
[project Wiki](https://github.com/tkuchiki/go-p5-regexp/wiki/Benchmarks).
