package p5regexp

import (
	"fmt"
	"sync"

	"github.com/tkuchiki/go-p5-regexp/internal/p5runtime"
)

// Engine owns a set of compiled Perl patterns. Calls made through one Engine
// are safe for concurrent use. The private embedded runtime serializes entry
// into its single Perl interpreter across all Engines.
type Engine struct {
	mu      sync.Mutex
	handles map[uint64]struct{}
	closed  bool
}

// NewEngine initializes the embedded runtime and returns an independent
// lifecycle scope for compiled regular expressions.
func NewEngine() (*Engine, error) {
	if err := p5runtime.Ready(); err != nil {
		return nil, fmt.Errorf("p5regexp: initialize embedded Perl runtime: %w", err)
	}
	return &Engine{handles: make(map[uint64]struct{})}, nil
}

// Compile compiles expr with Perl 5. The caller should close the returned
// Regexp when it is no longer needed.
func (e *Engine) Compile(expr string) (*Regexp, error) {
	if e == nil {
		return nil, ErrClosed
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, ErrClosed
	}
	h, err := p5runtime.Compile(expr)
	if err != nil {
		return nil, &CompileError{Expression: expr, Message: err.Error()}
	}
	e.handles[h] = struct{}{}
	return &Regexp{engine: e, id: h, expr: expr}, nil
}

// Close releases every compiled pattern owned by this Engine. It is safe to
// call Close more than once. Every Regexp compiled by this Engine becomes
// invalid. The process-wide embedded runtime remains available to other
// Engines.
func (e *Engine) Close() error {
	if e == nil {
		return nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	var firstErr error
	for h := range e.handles {
		if err := p5runtime.Free(h); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(e.handles, h)
	}
	if firstErr != nil {
		return fmt.Errorf("p5regexp: release compiled patterns: %w", firstErr)
	}
	return nil
}

var defaultEngineState struct {
	once   sync.Once
	engine *Engine
	err    error
}

func getDefaultEngine() (*Engine, error) {
	defaultEngineState.once.Do(func() {
		defaultEngineState.engine, defaultEngineState.err = NewEngine()
	})
	return defaultEngineState.engine, defaultEngineState.err
}

// Compile compiles expr using a lazily initialized process-wide Engine.
func Compile(expr string) (*Regexp, error) {
	engine, err := getDefaultEngine()
	if err != nil {
		return nil, err
	}
	return engine.Compile(expr)
}

// MustCompile is like Compile but panics when expr cannot be compiled.
func MustCompile(expr string) *Regexp {
	re, err := Compile(expr)
	if err != nil {
		panic(err)
	}
	return re
}
