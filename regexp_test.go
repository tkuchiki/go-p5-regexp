package p5regexp

import (
	"errors"
	"reflect"
	"sync"
	"testing"
)

func newTestEngine(t *testing.T) *Engine {
	t.Helper()
	engine, err := NewEngine()
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	t.Cleanup(func() {
		if err := engine.Close(); err != nil {
			t.Errorf("Engine.Close: %v", err)
		}
	})
	return engine
}

func compileTestRegexp(t *testing.T, engine *Engine, expr string) *Regexp {
	t.Helper()
	re, err := engine.Compile(expr)
	if err != nil {
		t.Fatalf("Compile(%q): %v", expr, err)
	}
	t.Cleanup(func() {
		if err := re.Close(); err != nil {
			t.Errorf("Regexp.Close: %v", err)
		}
	})
	return re
}

func TestLookbehindBackreferenceAndCaptures(t *testing.T) {
	re := compileTestRegexp(t, newTestEngine(t), `(?<=prefix-)([a-z]+)-\1`)
	const input = "prefix-go-go"

	matched, err := re.MatchString(input)
	if err != nil {
		t.Fatalf("MatchString: %v", err)
	}
	if !matched {
		t.Fatal("MatchString returned false")
	}

	if got, want := re.String(), `(?<=prefix-)([a-z]+)-\1`; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}

	index, err := re.FindStringSubmatchIndex(input)
	if err != nil {
		t.Fatalf("FindStringSubmatchIndex: %v", err)
	}
	if want := []int{7, 12, 7, 9}; !reflect.DeepEqual(index, want) {
		t.Fatalf("FindStringSubmatchIndex = %v, want %v", index, want)
	}

	submatch, err := re.FindStringSubmatch(input)
	if err != nil {
		t.Fatalf("FindStringSubmatch: %v", err)
	}
	if want := []string{"go-go", "go"}; !reflect.DeepEqual(submatch, want) {
		t.Fatalf("FindStringSubmatch = %q, want %q", submatch, want)
	}
}

func TestFindAll(t *testing.T) {
	re := compileTestRegexp(t, newTestEngine(t), `([a-z]+)(\d+)?`)
	const input = "ab12 cd ef34"

	indexes, err := re.FindAllStringSubmatchIndex(input, -1)
	if err != nil {
		t.Fatalf("FindAllStringSubmatchIndex: %v", err)
	}
	wantIndexes := [][]int{
		{0, 4, 0, 2, 2, 4},
		{5, 7, 5, 7, -1, -1},
		{8, 12, 8, 10, 10, 12},
	}
	if !reflect.DeepEqual(indexes, wantIndexes) {
		t.Fatalf("FindAllStringSubmatchIndex = %v, want %v", indexes, wantIndexes)
	}

	submatches, err := re.FindAllStringSubmatch(input, -1)
	if err != nil {
		t.Fatalf("FindAllStringSubmatch: %v", err)
	}
	wantSubmatches := [][]string{
		{"ab12", "ab", "12"},
		{"cd", "cd", ""},
		{"ef34", "ef", "34"},
	}
	if !reflect.DeepEqual(submatches, wantSubmatches) {
		t.Fatalf("FindAllStringSubmatch = %q, want %q", submatches, wantSubmatches)
	}

	matches, err := re.FindAllString(input, 2)
	if err != nil {
		t.Fatalf("FindAllString: %v", err)
	}
	if want := []string{"ab12", "cd"}; !reflect.DeepEqual(matches, want) {
		t.Fatalf("FindAllString(n=2) = %q, want %q", matches, want)
	}

	noMatches, err := re.FindAllString(input, 0)
	if err != nil {
		t.Fatalf("FindAllString(n=0): %v", err)
	}
	if noMatches != nil {
		t.Fatalf("FindAllString(n=0) = %q, want nil", noMatches)
	}
}

func TestFindAllZeroWidth(t *testing.T) {
	re := compileTestRegexp(t, newTestEngine(t), `a*`)
	indexes, err := re.FindAllStringIndex("bbb", -1)
	if err != nil {
		t.Fatalf("FindAllStringIndex: %v", err)
	}
	want := [][]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}}
	if !reflect.DeepEqual(indexes, want) {
		t.Fatalf("FindAllStringIndex = %v, want %v", indexes, want)
	}
}

func TestBinaryTransport(t *testing.T) {
	re := compileTestRegexp(t, newTestEngine(t), `a\x00["'/]b`)
	input := []byte{'a', 0, '"', 'b', ' ', 'a', 0, '/', 'b'}
	matches, err := re.FindAll(input, -1)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	want := [][]byte{{'a', 0, '"', 'b'}, {'a', 0, '/', 'b'}}
	if !reflect.DeepEqual(matches, want) {
		t.Fatalf("FindAll = %q, want %q", matches, want)
	}
}

func TestCompileErrors(t *testing.T) {
	engine := newTestEngine(t)
	for _, expr := range []string{`[`, `(?{ die "not allowed" })`} {
		_, err := engine.Compile(expr)
		if err == nil {
			t.Fatalf("Compile(%q) unexpectedly succeeded", expr)
		}
		var compileErr *CompileError
		if !errors.As(err, &compileErr) {
			t.Fatalf("Compile(%q) error = %T, want *CompileError: %v", expr, err, err)
		}
	}
}

func TestClose(t *testing.T) {
	engine := newTestEngine(t)
	re := compileTestRegexp(t, engine, `x`)
	if err := re.Close(); err != nil {
		t.Fatalf("Regexp.Close: %v", err)
	}
	if err := re.Close(); err != nil {
		t.Fatalf("second Regexp.Close: %v", err)
	}
	if _, err := re.MatchString("x"); !errors.Is(err, ErrClosed) {
		t.Fatalf("MatchString after close error = %v, want ErrClosed", err)
	}

	re2, err := engine.Compile(`y`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if err := engine.Close(); err != nil {
		t.Fatalf("Engine.Close: %v", err)
	}
	if err := engine.Close(); err != nil {
		t.Fatalf("second Engine.Close: %v", err)
	}
	if _, err := re2.MatchString("y"); !errors.Is(err, ErrClosed) {
		t.Fatalf("MatchString after Engine.Close error = %v, want ErrClosed", err)
	}
	if _, err := engine.Compile(`z`); !errors.Is(err, ErrClosed) {
		t.Fatalf("Compile after Engine.Close error = %v, want ErrClosed", err)
	}
}

func TestConcurrentMatch(t *testing.T) {
	re := compileTestRegexp(t, newTestEngine(t), `([a-z]+)-\1`)

	const goroutines = 8
	const iterations = 10
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range iterations {
				matched, err := re.MatchString("perl-perl")
				if err != nil {
					errs <- err
					return
				}
				if !matched {
					errs <- errors.New("expected match")
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent MatchString: %v", err)
	}
}

func TestMultipleEngineLifecycles(t *testing.T) {
	first := newTestEngine(t)
	second := newTestEngine(t)
	firstRE := compileTestRegexp(t, first, `a+`)
	secondRE := compileTestRegexp(t, second, `b+`)

	if err := first.Close(); err != nil {
		t.Fatalf("first.Close: %v", err)
	}
	if _, err := firstRE.MatchString("aaa"); !errors.Is(err, ErrClosed) {
		t.Fatalf("first regexp after close error = %v, want ErrClosed", err)
	}
	matched, err := secondRE.MatchString("bbb")
	if err != nil {
		t.Fatalf("second MatchString: %v", err)
	}
	if !matched {
		t.Fatal("closing first Engine invalidated second Engine")
	}
}

func TestMustCompile(t *testing.T) {
	re := MustCompile(`(?<=go)-perl`)
	t.Cleanup(func() { _ = re.Close() })
	matched, err := re.MatchString("go-perl")
	if err != nil {
		t.Fatalf("MatchString: %v", err)
	}
	if !matched {
		t.Fatal("MatchString returned false")
	}
}
