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

The optimized intermediate `perl.wasm` produced by these inputs has SHA-256
`c0095803caf1d237c8132872566d67db92e3cfe76ec2c270fd51ea1ea14af603`.
The checked-in `internal/p5runtime/wasm2go/data.bin` has SHA-256
`3a20f7d827d97d3a9f7f4b65addfbc9e036d61f65bab78a1841f8c8459a75206`.

The local changes are the regex-only functions in `bridge/pl.h` and
`bridge/perl.cc`, removal of optional static XS extensions, the package and
generator configuration, the extended buf timeout, the deterministic WASI
locale patch, and a narrow workaround for invalid generated arm64 frame
operands. `perl_regex_exec` accepts a start byte offset and returns byte-offset
pairs for the complete match and every capture.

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
patch -p1 < /path/to/go-p5-regexp/runtime-src/minimal-extensions.patch

make wasm DOCKER_PLATFORM=linux/amd64
```

The Pure-Perl preparation phase intentionally runs serially. Several of
Perl's extension targets update shared generated files, so running those
targets concurrently can make an otherwise valid build fail nondeterministically.

Omit `DOCKER_PLATFORM` on an `amd64` host. The Makefile patch changes the
generation command to `buf generate --timeout 30m`; buf's default two-minute
local-plugin timeout is too short for the full wasm2go conversion.

Then install the generated files into this repository:

```console
repo=/path/to/go-p5-regexp
rm -rf "$repo/internal/p5runtime/wasm2go"
cp -R build/wasm2go/internal/wasm2go "$repo/internal/p5runtime/wasm2go"
rm "$repo/internal/p5runtime/wasm2go/go.mod"
"$repo/runtime-src/fix-generated-arm64.sh" \
  "$repo/internal/p5runtime/wasm2go"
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

The arm64 post-processing step works around a wasm2go v0.4.10 code-generation
bug: a local-name substitution can rewrite the `regexp` substring in this
module's import path and leave invalid qualified frame operands in generated
assembly. The script removes only that invalid generated prefix and fails if
any occurrence remains.

The generated tree is roughly 48 MiB. `.wasmify`, the Perl checkout, object
files, and the intermediate `perl.wasm` are build artifacts and are not part of
the Go module.
