package p5regexp

import (
	"fmt"

	"github.com/tkuchiki/go-p5-regexp/internal/p5runtime"
)

// Regexp is a Perl 5 regular expression compiled in an Engine.
type Regexp struct {
	engine *Engine
	id     uint64
	expr   string
	closed bool // guarded by engine.mu
}

// String returns the source expression supplied to Compile.
func (re *Regexp) String() string {
	if re == nil {
		return "<nil>"
	}
	return re.expr
}

// Close releases the compiled pattern in its Engine. It is idempotent.
func (re *Regexp) Close() error {
	if re == nil || re.engine == nil {
		return nil
	}
	e := re.engine
	e.mu.Lock()
	defer e.mu.Unlock()
	if re.closed {
		return nil
	}
	if e.closed {
		re.closed = true
		return nil
	}
	if err := p5runtime.Free(re.id); err != nil {
		return fmt.Errorf("p5regexp: release pattern: %w", err)
	}
	delete(e.handles, re.id)
	re.closed = true
	return nil
}

// Match reports whether b contains a match.
func (re *Regexp) Match(b []byte) (bool, error) {
	return re.match(b)
}

// MatchString reports whether s contains a match.
func (re *Regexp) MatchString(s string) (bool, error) {
	return re.matchString(s)
}

// Find returns the leftmost match in b, or nil if there is no match.
func (re *Regexp) Find(b []byte) ([]byte, error) {
	index, err := re.FindIndex(b)
	if err != nil || index == nil {
		return nil, err
	}
	return b[index[0]:index[1]], nil
}

// FindString returns the leftmost match in s, or an empty string if there is
// no match. Use FindStringIndex to distinguish no match from an empty match.
func (re *Regexp) FindString(s string) (string, error) {
	index, err := re.FindStringIndex(s)
	if err != nil || index == nil {
		return "", err
	}
	return s[index[0]:index[1]], nil
}

// FindIndex returns the byte indexes of the leftmost match in b.
func (re *Regexp) FindIndex(b []byte) ([]int, error) {
	rows, err := re.findAllSubmatchIndex(b, 1)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return append([]int(nil), rows[0][:2]...), nil
}

// FindStringIndex returns the byte indexes of the leftmost match in s.
func (re *Regexp) FindStringIndex(s string) ([]int, error) {
	return re.FindIndex([]byte(s))
}

// FindSubmatch returns the leftmost match and its submatches. An unmatched
// optional group is represented by nil.
func (re *Regexp) FindSubmatch(b []byte) ([][]byte, error) {
	index, err := re.FindSubmatchIndex(b)
	if err != nil || index == nil {
		return nil, err
	}
	return byteSubmatches(b, index), nil
}

// FindStringSubmatch returns the leftmost match and its submatches. An
// unmatched optional group is represented by the empty string.
func (re *Regexp) FindStringSubmatch(s string) ([]string, error) {
	index, err := re.FindStringSubmatchIndex(s)
	if err != nil || index == nil {
		return nil, err
	}
	return stringSubmatches(s, index), nil
}

// FindSubmatchIndex returns byte index pairs for the leftmost match and all
// of its submatches. An unmatched group is represented by -1, -1.
func (re *Regexp) FindSubmatchIndex(b []byte) ([]int, error) {
	rows, err := re.findAllSubmatchIndex(b, 1)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

// FindStringSubmatchIndex is the string form of FindSubmatchIndex.
func (re *Regexp) FindStringSubmatchIndex(s string) ([]int, error) {
	return re.FindSubmatchIndex([]byte(s))
}

// FindAll returns up to n non-overlapping matches in b. A negative n means
// all matches; n == 0 returns no matches.
func (re *Regexp) FindAll(b []byte, n int) ([][]byte, error) {
	rows, err := re.findAllSubmatchIndex(b, n)
	if err != nil || rows == nil {
		return nil, err
	}
	result := make([][]byte, len(rows))
	for i, row := range rows {
		result[i] = b[row[0]:row[1]]
	}
	return result, nil
}

// FindAllString is the string form of FindAll.
func (re *Regexp) FindAllString(s string, n int) ([]string, error) {
	rows, err := re.findAllSubmatchIndex([]byte(s), n)
	if err != nil || rows == nil {
		return nil, err
	}
	result := make([]string, len(rows))
	for i, row := range rows {
		result[i] = s[row[0]:row[1]]
	}
	return result, nil
}

// FindAllIndex returns byte index pairs for up to n non-overlapping matches.
func (re *Regexp) FindAllIndex(b []byte, n int) ([][]int, error) {
	rows, err := re.findAllSubmatchIndex(b, n)
	if err != nil || rows == nil {
		return nil, err
	}
	result := make([][]int, len(rows))
	for i, row := range rows {
		result[i] = append([]int(nil), row[:2]...)
	}
	return result, nil
}

// FindAllStringIndex is the string form of FindAllIndex.
func (re *Regexp) FindAllStringIndex(s string, n int) ([][]int, error) {
	return re.FindAllIndex([]byte(s), n)
}

// FindAllSubmatch returns up to n non-overlapping matches and their
// submatches. An unmatched optional group is represented by nil.
func (re *Regexp) FindAllSubmatch(b []byte, n int) ([][][]byte, error) {
	rows, err := re.findAllSubmatchIndex(b, n)
	if err != nil || rows == nil {
		return nil, err
	}
	result := make([][][]byte, len(rows))
	for i, row := range rows {
		result[i] = byteSubmatches(b, row)
	}
	return result, nil
}

// FindAllStringSubmatch is the string form of FindAllSubmatch.
func (re *Regexp) FindAllStringSubmatch(s string, n int) ([][]string, error) {
	rows, err := re.findAllSubmatchIndex([]byte(s), n)
	if err != nil || rows == nil {
		return nil, err
	}
	result := make([][]string, len(rows))
	for i, row := range rows {
		result[i] = stringSubmatches(s, row)
	}
	return result, nil
}

// FindAllSubmatchIndex returns byte index pairs for up to n non-overlapping
// matches and all of their submatches.
func (re *Regexp) FindAllSubmatchIndex(b []byte, n int) ([][]int, error) {
	return re.findAllSubmatchIndex(b, n)
}

// FindAllStringSubmatchIndex is the string form of FindAllSubmatchIndex.
func (re *Regexp) FindAllStringSubmatchIndex(s string, n int) ([][]int, error) {
	return re.findAllSubmatchIndex([]byte(s), n)
}

func (re *Regexp) match(input []byte) (bool, error) {
	return re.matchString(string(input))
}

func (re *Regexp) matchString(input string) (bool, error) {
	if re == nil || re.engine == nil {
		return false, ErrClosed
	}
	e := re.engine
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || re.closed {
		return false, ErrClosed
	}
	_, matched, err := p5runtime.Exec(re.id, input, 0)
	if err != nil {
		return false, &RuntimeError{Operation: "match", Message: err.Error()}
	}
	return matched, nil
}

func (re *Regexp) findAllSubmatchIndex(input []byte, n int) ([][]int, error) {
	if re == nil || re.engine == nil {
		return nil, ErrClosed
	}
	e := re.engine
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || re.closed {
		return nil, ErrClosed
	}
	if n == 0 {
		return nil, nil
	}
	subject := string(input)
	rows := make([][]int, 0)
	start := 0
	for n < 0 || len(rows) < n {
		offsets, matched, err := p5runtime.Exec(re.id, subject, start)
		if err != nil {
			return nil, &RuntimeError{Operation: "match", Message: err.Error()}
		}
		if !matched {
			break
		}
		if len(offsets) < 2 {
			return nil, fmt.Errorf("p5regexp: malformed match offsets %v", offsets)
		}
		rows = append(rows, offsets)
		matchStart, matchEnd := offsets[0], offsets[1]
		if matchEnd < matchStart || matchStart < start || matchEnd > len(subject) {
			return nil, fmt.Errorf("p5regexp: invalid match offsets %v", offsets[:2])
		}
		if matchEnd > matchStart {
			start = matchEnd
			continue
		}
		if matchEnd == len(subject) {
			break
		}
		start = matchEnd + 1
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return rows, nil
}

func byteSubmatches(input []byte, index []int) [][]byte {
	result := make([][]byte, len(index)/2)
	for i := range result {
		start, end := index[2*i], index[2*i+1]
		if start >= 0 {
			result[i] = input[start:end]
		}
	}
	return result
}

func stringSubmatches(input string, index []int) []string {
	result := make([]string, len(index)/2)
	for i := range result {
		start, end := index[2*i], index[2*i+1]
		if start >= 0 {
			result[i] = input[start:end]
		}
	}
	return result
}
