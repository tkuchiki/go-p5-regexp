# Embedded runtime source

`internal/p5runtime` is generated from Perl 5.42.2 and checked in so users do
not need Docker, Perl, a C compiler, cgo, or an external runtime. Normal
`go build` and `go test` never use this directory.

## Pinned inputs

- `goccy/perl-wasm`: commit `ce6dd6c`
- Perl: commit `b62845c7186b0b6a8e4e83419e6b5ef64ceef3ed` (5.42.2)
- `goccy/wasmify`: v0.4.10, commit `3031adcb58810d2c8fe39b53946de86023200e51`
- `goccy/wasm2go`: v0.4.4
- Docker image: `ghcr.io/goccy/wasmify:v0.4.10`
- WASI SDK: 31.0 (installed by the pinned wasmify image)
- LLVM: commit `4434dabb69916856b824f68a64b029c67175e532`
- wasi-libc: commit `2fc32bc81b9f07f8d9525edea59bfbaf760c06d6`

The local changes are the regex-specific functions in `bridge/pl.h` and
`bridge/perl.cc`, the package and generator configuration, the extended buf
timeout, and the deterministic WASI locale patch. `perl_regex_exec` accepts a
start byte offset and returns byte-offset pairs for the complete match and
every capture.

## Regeneration

On Apple Silicon, the published wasmify image runs as `linux/amd64`.

```console
git clone https://github.com/goccy/perl-wasm.git /tmp/go-p5-regexp-runtime
cd /tmp/go-p5-regexp-runtime
git checkout ce6dd6c
git submodule update --init --recursive

cp /path/to/go-p5-regexp/runtime-src/bridge/pl.h pl.h
cp /path/to/go-p5-regexp/runtime-src/bridge/perl.cc perl.cc
cp /path/to/go-p5-regexp/runtime-src/wasmify.json wasmify.json
cp /path/to/go-p5-regexp/runtime-src/buf.gen.yaml buf.gen.yaml
patch -p1 < /path/to/go-p5-regexp/runtime-src/Makefile.patch

make wasm DOCKER_PLATFORM=linux/amd64
```

Omit `DOCKER_PLATFORM` on an `amd64` host. The Makefile patch changes the
generation command to `buf generate --timeout 30m`; buf's default two-minute
local-plugin timeout is too short for the full wasm2go conversion.

Then install the generated files into this repository:

```console
repo=/path/to/go-p5-regexp
rm -rf "$repo/internal/p5runtime/wasm2go"
cp -R build/wasm2go/internal/wasm2go "$repo/internal/p5runtime/wasm2go"
rm "$repo/internal/p5runtime/wasm2go/go.mod"
cp build/wasm2go/perl.go "$repo/internal/p5runtime/generated.go"
patch "$repo/internal/p5runtime/generated.go" \
  < "$repo/runtime-src/generated-wasi.patch"
gofmt -w "$repo/internal/p5runtime"
cd "$repo"
go test ./...
```

`LC_ALL=C` is deliberately installed through the generated WASI environment.
Without it, a host composite locale can leak into Perl initialization and make
the embedded runtime terminate before the first pattern is compiled.

The generated tree is roughly 76 MiB. `.wasmify`, the Perl checkout, object
files, and the intermediate `perl.wasm` are build artifacts and are not part of
the Go module.
