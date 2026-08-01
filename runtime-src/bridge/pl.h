/* pl.h — thin Perl embedding API exported to wasm / Go.
 *
 * Named pl.h, NOT perl.h, so it does not collide with Perl's own <perl.h>,
 * which the bridge (perl.cc) includes alongside this. `wasmify parse-headers
 * --header pl.h` feeds this surface to the generator.
 *
 * This is the ONLY surface wasmify exports from libperl. Perl's full C API
 * (the perlapi / XS surface) stays internal; Go callers see just these
 * functions. Pinned against Perl v5.42.2.
 *
 * It is a C++ header (compiled into the wasmify bridge as C++): string OUTPUTS
 * use `std::string*`, matching the bridge generator's string-output handling,
 * and string INPUTS use `const char*` (the bridge passes `.c_str()`). The
 * interpreter handle is an opaque integer token (uint64), which keeps the
 * generator unambiguous (a pointer-to-opaque-struct parameter is otherwise
 * misread as an output param) and is the conventional FFI handle idiom.
 *
 * Threading model: one wasm instance == one PerlInterpreter == one handle.
 * Multiple interpreters == multiple wasm2go module instances, each with its
 * own linear memory. Perl is built -Dusemultiplicity (implicit interpreter
 * context, pTHX) but WITHOUT ithreads — the wasm target is single-threaded.
 */
#ifndef PERLEMBED_H
#define PERLEMBED_H

#include <cstdint>
#include <string>

/* Initialize the process-wide Perl interpreter and return an opaque handle
 * (0 on failure). Call once per wasm instance. */
uint64_t perl_new();

/* Compile a byte-oriented Perl regular expression and return an opaque handle.
 * On failure, returns 0 and writes the Perl exception to error. */
uint64_t perl_regex_compile(uint64_t h, const char *pattern,
                            uint64_t pattern_len, std::string *error);

/* Search from start_offset and return byte-offset pairs for the complete
 * match and every capture as comma-separated integers. Unmatched captures
 * are encoded as -1,-1. Returns 1 for a match, 0 for no match, and -1 on an
 * invalid argument or Perl exception. */
int32_t perl_regex_exec(uint64_t h, uint64_t regex_h,
                        const char *subject, uint64_t subject_len,
                        uint64_t start_offset, std::string *offsets,
                        std::string *error);

/* Release a handle returned by perl_regex_compile. */
void perl_regex_free(uint64_t h, uint64_t regex_h);

#endif /* PERLEMBED_H */
