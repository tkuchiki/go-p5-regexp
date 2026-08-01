#!/usr/bin/env perl

use strict;
use warnings;
use Time::HiRes qw(clock_gettime CLOCK_MONOTONIC);

my $minimum_seconds = $ENV{P5REGEXP_BENCH_SECONDS} // 0.25;
my $sink = 0;
my $compiled_sink;

print "# perl=$^V executable=$^X minimum_seconds=$minimum_seconds\n";
print "benchmark\titerations\tns/op\top/s\n";

run_match('SimpleMatch/perl', qr/\A([a-z]+)-([0-9]+)\z/, 'value-1234', 1);

for my $size (32, 1024, 32 * 1024) {
    run_match("LinearMatch/bytes=$size/perl", qr/\Aa+\z/, 'a' x $size, 1);
}

for my $size (32, 1024, 32 * 1024) {
    my $input = ('a' x $size) . 'X';
    run_match("LinearNoMatch/bytes=" . length($input) . '/perl', qr/\Aa+\z/, $input, 0);
}

for my $size (8, 12, 16, 20) {
    my $input = ('a' x $size) . 'X';
    run_match("AdversarialNoMatch/a=$size/perl", qr/\A(a|aa)+\z/, $input, 0);
}

run_match('PerlFeatureBackreference/perl', qr/\A([a-z]+)-\1\z/, 'perl-perl', 1);
run_match('PerlFeatureLookbehind/perl', qr/(?<=user-)[a-z]+/, 'user-tkuchiki', 1);

my $simple_pattern = '\\A([a-z]+)-([0-9]+)\\z';
run_benchmark('CompileAndRelease/simple/perl', sub {
    $compiled_sink = qr/$simple_pattern/;
});

my $backreference_pattern = '\\A([a-z]+)-\\1\\z';
run_benchmark('CompileAndRelease/backreference/perl', sub {
    $compiled_sink = qr/$backreference_pattern/;
});

sub run_match {
    my ($name, $regex, $input, $want) = @_;
    run_benchmark($name, sub {
        my $matched = $input =~ $regex ? 1 : 0;
        die "$name returned $matched, want $want\n" if $matched != $want;
        $sink ^= $matched;
    });
}

sub run_benchmark {
    my ($name, $code) = @_;

    $code->() for 1 .. 100;
    my $iterations = 1;
    my $elapsed = 0;
    while (1) {
        my $start = clock_gettime(CLOCK_MONOTONIC);
        $code->() for 1 .. $iterations;
        $elapsed = clock_gettime(CLOCK_MONOTONIC) - $start;
        last if $elapsed >= $minimum_seconds;
        $iterations *= 2;
    }

    my $ns_per_op = $elapsed * 1_000_000_000 / $iterations;
    my $ops_per_second = $iterations / $elapsed;
    printf "%s\t%d\t%.1f\t%.1f\n", $name, $iterations, $ns_per_op, $ops_per_second;
}

# Keep benchmark results observable to Perl without polluting normal output.
exit(($sink && 0) + ($compiled_sink ? 0 : 0));
