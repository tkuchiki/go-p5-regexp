# Third-party notices

`go-p5-regexp` itself is licensed under the MIT License in `LICENSE`.
The repository also contains an embedded Perl runtime and code generated or
adapted from the projects below. Their copyright notices and license terms are
preserved in `LICENSES/`.

## Embedded Perl 5.42.2 runtime

The embedded runtime contains a translated build of Perl 5.42.2. Perl is free
software distributed under either the GNU General Public License, version 1 or
later, or the Artistic License included with Perl. See:

- `LICENSES/Artistic-1.0-Perl.txt`
- `LICENSES/GPL-1.0-or-later-Perl.txt`

This distribution elects to use Perl under the Artistic License. This is a
modified embedded build for `go-p5-regexp`, not a Standard Version of the Perl
executable. It differs from the Standard Version in the following ways:

- Perl is compiled for `wasm32-wasi` and translated into Pure Go code.
- It exposes a private regex-only bridge instead of the Perl command-line
  interface.
- The bridge returns capture byte offsets directly.
- Optional static XS extensions and general-purpose eval entry points are
  omitted from the embedded build.
- The generated WASI environment uses a deterministic locale and replaces or
  stubs unavailable host capabilities.

The Standard Version of Perl 5.42.2 is available from
<https://www.cpan.org/src/5.0/perl-5.42.2.tar.gz>. The exact source commit,
bridge modifications, and complete regeneration procedure for this embedded
build are recorded in `runtime-src/README.md`.

### Separately licensed code included by Perl

The linked Perl core also contains the following code and data with separate
permissive licenses:

- `time64.c`, by Michael G Schwern: `LICENSES/MIT-Perl-time64.txt`
- UTF-8 DFA tables and code adapted from Bjoern Hoehrmann's implementation:
  `LICENSES/MIT-Perl-UTF8-DFA.txt`
- Unicode 16.0 data-derived tables used by Perl's regex core:
  `LICENSES/Unicode-Data-Files-and-Software.txt`

Unmodified license texts for optional Perl extensions excluded from this
runtime remain in `LICENSES/` as conservative source-provenance records. Their
presence does not mean those extension implementations are linked into the
distributed runtime.

## WASI SDK and wasi-libc

The embedded runtime was compiled using WASI SDK 31 and contains linked
runtime portions from its LLVM toolchain and wasi-libc sysroot. WASI SDK and
wasi-libc are available under the Apache License 2.0 with LLVM Exceptions.
The LLVM exception specifically addresses portions embedded into object form
as a result of compilation.

- `LICENSES/Apache-2.0-with-LLVM-exception.txt`
- `LICENSES/WASI-libc-third-party-notices.txt`

The wasi-libc notice records its third-party origins, including dlmalloc,
cloudlibc, musl, and musl-fts. Build-only tools whose code is not included in
the generated runtime are not redistribution components of this repository.

## goccy projects

The bridge, generated runtime, and portions of the Go-side integration derive
from these MIT-licensed projects by Masaaki Goshima:

- `github.com/goccy/go-perl`
- `github.com/goccy/perl-wasm`
- `github.com/goccy/wasmify`
- `github.com/goccy/wasm2go`

The corresponding MIT notices are in `LICENSES/MIT-*.txt`. The files have been
modified for a private regex-only API, a repository-local import path, capture
offset results, a deterministic WASI locale, and correction of invalid arm64
assembly operands emitted by the pinned generator. These modifications are
made under the projects' MIT licenses; their copyright and license notices are
retained unchanged.
