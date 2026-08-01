package p5regexp

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

const benchmarkSimplePattern = `\A([a-z]+)-([0-9]+)\z`

func BenchmarkSimpleMatch(b *testing.B) {
	benchmarkComparableEngines(b, benchmarkSimplePattern, "value-1234", true)
}

// BenchmarkLinearMatch measures total library cost as a successful input
// grows. RE2 guarantees linear-time matching; go-p5-regexp uses Perl's
// backtracking engine and crosses a typed bridge into the embedded runtime.
func BenchmarkLinearMatch(b *testing.B) {
	for _, size := range []int{32, 1024, 32 * 1024} {
		input := strings.Repeat("a", size)
		b.Run(fmt.Sprintf("bytes=%d", size), func(b *testing.B) {
			benchmarkComparableEngines(b, `\Aa+\z`, input, true)
		})
	}
}

// BenchmarkLinearNoMatch measures a benign failure after scanning the input.
func BenchmarkLinearNoMatch(b *testing.B) {
	for _, size := range []int{32, 1024, 32 * 1024} {
		input := strings.Repeat("a", size) + "X"
		b.Run(fmt.Sprintf("bytes=%d", len(input)), func(b *testing.B) {
			benchmarkComparableEngines(b, `\Aa+\z`, input, false)
		})
	}
}

// BenchmarkAdversarialNoMatch contrasts RE2's linear-time execution with a
// pattern that can require extensive backtracking in Perl. Sizes are kept
// deliberately small so the benchmark remains safe to run in CI.
func BenchmarkAdversarialNoMatch(b *testing.B) {
	for _, size := range []int{8, 12, 16, 20} {
		input := strings.Repeat("a", size) + "X"
		b.Run(fmt.Sprintf("a=%d", size), func(b *testing.B) {
			benchmarkComparableEngines(b, `\A(a|aa)+\z`, input, false)
		})
	}
}

func BenchmarkPerlFeatureBackreference(b *testing.B) {
	benchmarkP5Regexp(b, `\A([a-z]+)-\1\z`, "perl-perl", true)
}

func BenchmarkPerlFeatureLookbehind(b *testing.B) {
	benchmarkP5Regexp(b, `(?<=user-)[a-z]+`, "user-tkuchiki", true)
}

func BenchmarkCompileAndRelease(b *testing.B) {
	b.Run("simple", func(b *testing.B) {
		b.Run("stdlib", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				re, err := regexp.Compile(benchmarkSimplePattern)
				if err != nil || re == nil {
					b.Fatalf("regexp.Compile: %v", err)
				}
			}
		})
		b.Run("go-p5-regexp", func(b *testing.B) {
			benchmarkP5CompileAndRelease(b, benchmarkSimplePattern)
		})
	})

	b.Run("backreference", func(b *testing.B) {
		benchmarkP5CompileAndRelease(b, `\A([a-z]+)-\1\z`)
	})
}

func benchmarkComparableEngines(b *testing.B, pattern, input string, want bool) {
	b.Helper()
	b.Run("stdlib", func(b *testing.B) {
		re := regexp.MustCompile(pattern)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			if got := re.MatchString(input); got != want {
				b.Fatalf("MatchString = %v, want %v", got, want)
			}
		}
	})
	b.Run("go-p5-regexp", func(b *testing.B) {
		benchmarkP5Regexp(b, pattern, input, want)
	})
}

func benchmarkP5Regexp(b *testing.B, pattern, input string, want bool) {
	b.Helper()
	b.StopTimer()
	engine, err := NewEngine()
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = engine.Close() })
	re, err := engine.Compile(pattern)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = re.Close() })
	b.ReportAllocs()
	b.StartTimer()
	for b.Loop() {
		matched, err := re.MatchString(input)
		if err != nil {
			b.Fatal(err)
		}
		if matched != want {
			b.Fatalf("MatchString = %v, want %v", matched, want)
		}
	}
}

func benchmarkP5CompileAndRelease(b *testing.B, pattern string) {
	b.Helper()
	b.StopTimer()
	engine, err := NewEngine()
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = engine.Close() })
	b.ReportAllocs()
	b.StartTimer()
	for b.Loop() {
		re, err := engine.Compile(pattern)
		if err != nil {
			b.Fatal(err)
		}
		if err := re.Close(); err != nil {
			b.Fatal(err)
		}
	}
}
