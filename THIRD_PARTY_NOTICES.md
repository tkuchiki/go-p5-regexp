# Third-party notices

`go-p5-regexp` itself is licensed under the MIT License in `LICENSE`.
The repository also contains an embedded Perl runtime and code generated or
adapted from the projects below. Their copyright notices and license terms are
preserved in `LICENSES/`.

## Perl 5.42.2

The embedded runtime contains a translated build of Perl 5.42.2. Perl is free
software distributed under either the GNU General Public License, version 1 or
later, or the Artistic License included with Perl. See:

- `LICENSES/Artistic-1.0-Perl.txt`
- `LICENSES/GPL-1.0-or-later-Perl.txt`

This is a modified embedded build for `go-p5-regexp`, not a Standard Version
of the Perl executable. The source commit, bridge modifications, and complete
regeneration procedure are recorded in `runtime-src/README.md`.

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
