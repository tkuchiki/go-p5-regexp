package p5regexp

import (
	"errors"
	"fmt"
	"strings"
)

// ErrClosed is returned when an operation uses a closed Engine or Regexp.
var ErrClosed = errors.New("p5regexp: resource is closed")

// CompileError reports a Perl-level regular expression compilation error.
type CompileError struct {
	Expression string
	Message    string
}

func (e *CompileError) Error() string {
	return fmt.Sprintf("p5regexp: compile %q: %s", e.Expression, cleanMessage(e.Message))
}

// RuntimeError reports a Perl-level error raised while executing an operation.
type RuntimeError struct {
	Operation string
	Message   string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("p5regexp: %s: %s", e.Operation, cleanMessage(e.Message))
}

func cleanMessage(message string) string {
	message = strings.TrimSpace(message)
	if message == "" {
		return "unknown Perl error"
	}
	return message
}
