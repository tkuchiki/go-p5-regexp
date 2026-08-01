// Package p5regexp provides Perl 5 regular expressions through a bundled,
// pure-Go translation of the Perl runtime. It requires neither cgo nor an
// external Perl installation.
//
// Its API is inspired by Go's regexp package, while matching behavior follows
// Perl 5. Matching methods return errors because interpreter and Perl-level
// failures can occur at run time.
//
// Perl regular expressions may exhibit catastrophic backtracking. Callers
// should use trusted patterns, enforce input limits, and prefer the standard
// regexp package whenever a linear-time guarantee is required.
package p5regexp
