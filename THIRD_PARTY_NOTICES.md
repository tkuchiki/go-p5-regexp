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
- The bridge returns capture byte offsets and supports host-side interruption.
- The generated WASI environment uses a deterministic locale and replaces or
  stubs unavailable host capabilities.

The Standard Version of Perl 5.42.2 is available from
<https://www.cpan.org/src/5.0/perl-5.42.2.tar.gz>. The exact source commit,
bridge modifications, and complete regeneration procedure for this embedded
build are recorded in `runtime-src/README.md`.

### Separately licensed code included by Perl

The statically linked Perl build also contains the following code with
separate permissive licenses:

- `ext/File-Glob/bsd_glob.c`, derived from Berkeley code contributed by Guido
  van Rossum: `LICENSES/BSD-3-Clause-Perl-File-Glob.txt`
- the `bsd_realpath` implementation in `dist/PathTools/Cwd.xs`, by Constantin
  S. Svintsoff: `LICENSES/BSD-3-Clause-Perl-Cwd.txt`
- the `strptime` implementation in `cpan/Time-Piece/Piece.xs`, by Powerdog
  Industries: `LICENSES/BSD-2-Clause-Perl-Time-Piece.txt`
- `time64.c`, by Michael G Schwern: `LICENSES/MIT-Perl-time64.txt`
- UTF-8 DFA tables and code adapted from Bjoern Hoehrmann's implementation:
  `LICENSES/MIT-Perl-UTF8-DFA.txt`
- libbzip2 1.0.8, statically linked through `Compress::Raw::Bzip2`:
  `LICENSES/bzip2-1.0.8.txt`
- zlib 1.3.2, statically linked through `Compress::Raw::Zlib`:
  `LICENSES/zlib-1.3.2.txt`
- the RFC 1321 reference implementation used by `Digest::MD5`, including its
  RSA Data Security, Inc. notice:
  `LICENSES/Perl-Digest-MD5-RSA-notice.txt`
- Unicode 16.0 data-derived tables used by Perl's regex and Encode support:
  `LICENSES/Unicode-Data-Files-and-Software.txt`
- the public-domain sdbm implementation linked through `SDBM_File`:
  `LICENSES/PUBLIC-DOMAIN-Perl-SDBM.txt`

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
offset results, and a deterministic WASI locale.
