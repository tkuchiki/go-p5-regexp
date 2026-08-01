#!/bin/sh

set -eu

count="${P5REGEXP_GO_COUNT:-3}"
benchtime="${P5REGEXP_GO_BENCHTIME:-1s}"
perl_bin="${P5REGEXP_PERL:-perl}"

echo "# Go benchmarks"
go version
go test -run '^$' -bench . -benchmem -count "$count" -benchtime "$benchtime" .

echo
echo "# Native Perl benchmarks"
"$perl_bin" benchmarks/native_perl.pl
