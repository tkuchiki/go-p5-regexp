// Package p5runtime provides the private compiled-Perl transport used by
// go-p5-regexp. The generated engine is shared because the embedded Perl build
// supports one interpreter per wasm instance; callers are serialized by the
// generated module and regex handles remain independently owned by Engines.
package p5runtime

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	wasm2go "github.com/tkuchiki/go-p5-regexp/internal/p5runtime/wasm2go"
)

var state struct {
	once sync.Once
	h    uint64
	err  error
}

// Ready initializes the embedded Perl runtime.
func Ready() error {
	_, err := interpreterHandle()
	return err
}

func interpreterHandle() (uint64, error) {
	state.once.Do(func() {
		state.err = Init()
		if state.err != nil {
			return
		}
		state.h, state.err = PerlNew("")
		if state.err == nil && state.h == 0 {
			state.err = fmt.Errorf("perl_new returned zero")
		}
	})
	return state.h, state.err
}

// Compile returns a runtime-global opaque handle for a byte-oriented Perl
// regular expression.
func Compile(pattern string) (uint64, error) {
	h, err := interpreterHandle()
	if err != nil {
		return 0, err
	}
	buf := pbNewBuf()
	buf = pbAppendUint64(buf, 1, h)
	buf = pbAppendString(buf, 2, pattern)
	buf = pbAppendUint64(buf, 3, uint64(len(pattern)))
	resp, err := module().invoke(0, 4, buf, wasm2go.Inv_0_4)
	if err != nil {
		return 0, err
	}
	if err := pbExtractError(resp); err != nil {
		return 0, err
	}
	if msg := readScalarAtField(resp, 2, (*pbReader).readString); msg != "" {
		return 0, fmt.Errorf("%s", msg)
	}
	regexH := readScalarAtField(resp, 1, (*pbReader).readUint64)
	if regexH == 0 {
		return 0, fmt.Errorf("regex compilation returned zero")
	}
	return regexH, nil
}

// Exec searches subject at or after start and returns byte-offset pairs for
// the complete match followed by every capture. The boolean is false when no
// match exists.
func Exec(regexH uint64, subject string, start int) ([]int, bool, error) {
	h, err := interpreterHandle()
	if err != nil {
		return nil, false, err
	}
	if start < 0 || start > len(subject) {
		return nil, false, fmt.Errorf("start offset %d outside subject of length %d", start, len(subject))
	}
	buf := pbNewBuf()
	buf = pbAppendUint64(buf, 1, h)
	buf = pbAppendUint64(buf, 2, regexH)
	buf = pbAppendString(buf, 3, subject)
	buf = pbAppendUint64(buf, 4, uint64(len(subject)))
	buf = pbAppendUint64(buf, 5, uint64(start))
	resp, err := module().invoke(0, 5, buf, wasm2go.Inv_0_5)
	if err != nil {
		return nil, false, err
	}
	if err := pbExtractError(resp); err != nil {
		return nil, false, err
	}
	if msg := readScalarAtField(resp, 3, (*pbReader).readString); msg != "" {
		return nil, false, fmt.Errorf("%s", msg)
	}
	result := readScalarAtField(resp, 1, (*pbReader).readInt32)
	if result < 0 {
		return nil, false, fmt.Errorf("regex execution failed")
	}
	if result == 0 {
		return nil, false, nil
	}
	raw := readScalarAtField(resp, 2, (*pbReader).readString)
	parts := strings.Split(raw, ",")
	if len(parts) == 0 || len(parts)%2 != 0 {
		return nil, false, fmt.Errorf("malformed capture offsets %q", raw)
	}
	offsets := make([]int, len(parts))
	for i, part := range parts {
		value, err := strconv.Atoi(part)
		if err != nil {
			return nil, false, fmt.Errorf("malformed capture offset %q: %w", part, err)
		}
		offsets[i] = value
	}
	return offsets, true, nil
}

// Free releases a handle returned by Compile.
func Free(regexH uint64) error {
	h, err := interpreterHandle()
	if err != nil {
		return err
	}
	buf := pbNewBuf()
	buf = pbAppendUint64(buf, 1, h)
	buf = pbAppendUint64(buf, 2, regexH)
	resp, err := module().invoke(0, 6, buf, wasm2go.Inv_0_6)
	if err != nil {
		return err
	}
	return pbExtractError(resp)
}
