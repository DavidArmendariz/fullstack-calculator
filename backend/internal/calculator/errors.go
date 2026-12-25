package calculator

import "fmt"

type ErrorKind int

const (
	KindSyntax ErrorKind = iota + 1
	KindLimit
	KindInvalidOption
	KindDivisionByZero
	KindUndefined
	KindOutOfRange
)

func (k ErrorKind) String() string {
	switch k {
	case KindSyntax:
		return "syntax"
	case KindLimit:
		return "limit"
	case KindInvalidOption:
		return "invalid option"
	case KindDivisionByZero:
		return "division by zero"
	case KindUndefined:
		return "undefined"
	case KindOutOfRange:
		return "out of range"
	default:
		return "unknown"
	}
}

const NoPosition = -1

type Error struct {
	Kind     ErrorKind
	Message  string
	Position int
}

func (e *Error) Error() string {
	if e.Position == NoPosition {
		return fmt.Sprintf("%s error: %s", e.Kind, e.Message)
	}
	return fmt.Sprintf("%s error at position %d: %s", e.Kind, e.Position, e.Message)
}

func newError(kind ErrorKind, pos int, format string, args ...any) *Error {
	return &Error{Kind: kind, Message: fmt.Sprintf(format, args...), Position: pos}
}
