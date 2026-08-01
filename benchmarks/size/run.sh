#!/bin/sh

set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo=$(CDPATH= cd -- "$script_dir/../.." && pwd)
target_goos=${P5REGEXP_SIZE_GOOS:-$(go env GOOS)}
target_goarch=${P5REGEXP_SIZE_GOARCH:-$(go env GOARCH)}
work=$(mktemp -d "${TMPDIR:-/tmp}/go-p5-regexp-size.XXXXXX")
trap 'rm -rf "$work"' EXIT HUP INT TERM

sum_files() {
	find "$@" -type f -exec wc -c {} \; | awk '{ total += $1 } END { print total + 0 }'
}

runtime_dir="$repo/internal/p5runtime"
generated_dir="$runtime_dir/wasm2go"
consumer="$repo/benchmarks/size/testdata/consumer"
cache="$work/gocache"
modcache="$work/gomodcache"

mkdir -p "$cache" "$modcache"

GOOS="$target_goos" GOARCH="$target_goarch" GOCACHE="$cache" GOMODCACHE="$modcache" \
	go build -o "$work/consumer" "$consumer"
GOOS="$target_goos" GOARCH="$target_goarch" GOCACHE="$cache" GOMODCACHE="$modcache" \
	go build -ldflags='-s -w' -o "$work/consumer-stripped" "$consumer"

printf 'goos: %s\n' "$target_goos"
printf 'goarch: %s\n' "$target_goarch"
printf 'go: %s\n' "$(go version)"
printf '\n'
printf '%-34s %12s bytes\n' 'runtime tree' "$(sum_files "$runtime_dir")"
printf '%-34s %12s bytes\n' 'wasm2go tree' "$(sum_files "$generated_dir")"
printf '%-34s %12s bytes\n' 'wasm2go Pure Go source' \
	"$(find "$generated_dir" -type f -name '*_pure.go' -exec wc -c {} \; | awk '{ total += $1 } END { print total + 0 }')"
printf '%-34s %12s bytes\n' 'wasm2go amd64 source' \
	"$(find "$generated_dir" -type f \( -name 'amd64.s' -o -name 'decls_amd64.go' \) -exec wc -c {} \; | awk '{ total += $1 } END { print total + 0 }')"
printf '%-34s %12s bytes\n' 'wasm2go arm64 source' \
	"$(find "$generated_dir" -type f \( -name 'arm64.s' -o -name 'decls_arm64.go' \) -exec wc -c {} \; | awk '{ total += $1 } END { print total + 0 }')"
printf '%-34s %12s bytes\n' 'runtime data.bin' "$(wc -c < "$generated_dir/data.bin" | tr -d ' ')"
printf '%-34s %12s bytes\n' 'consumer binary' "$(wc -c < "$work/consumer" | tr -d ' ')"
printf '%-34s %12s bytes\n' 'consumer binary (-s -w)' "$(wc -c < "$work/consumer-stripped" | tr -d ' ')"
printf '%-34s %12s KiB\n' 'isolated Go build cache' "$(du -sk "$cache" | awk '{ print $1 }')"
