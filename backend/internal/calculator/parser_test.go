package calculator

import (
	"errors"
	"strings"
	"testing"
)

func TestParseTree(t *testing.T) {
	tests := []struct {
		expr string
		want string
	}{
		{"2+3*4", "(2 + (3 * 4))"},
		{"2*3+4", "((2 * 3) + 4)"},
		{"1-2-3", "((1 - 2) - 3)"},
		{"8/4/2", "((8 / 4) / 2)"},
		{"2^3^2", "(2 ^ (3 ^ 2))"},
		{"-2^2", "(-(2 ^ 2))"},
		{"(-2)^2", "((-2) ^ 2)"},
		{"2^-1", "(2 ^ (-1))"},
		{"2^-2^2", "(2 ^ (-(2 ^ 2)))"},
		{"--2", "(-(-2))"},
		{"2*-3", "(2 * (-3))"},
		{"2--3", "(2 - (-3))"},
		{"-2*3", "((-2) * 3)"},
		{"50%200", "(50 % 200)"},
		{"10+50%200", "(10 + (50 % 200))"},
		{"2*3%4", "((2 * 3) % 4)"},
		{"(1+2)*3", "((1 + 2) * 3)"},
		{"sqrt(4)^2", "(sqrt(4) ^ 2)"},
		{"-sqrt(4)", "(-sqrt(4))"},
		{"SQRT(4)", "sqrt(4)"},
		{"sqrt(sqrt(16))", "sqrt(sqrt(16))"},
		{"2^sqrt(4)^2", "(2 ^ (sqrt(4) ^ 2))"},
		{" 1 +\t2\n", "(1 + 2)"},
		{".5", ".5"},
		{"0012.500", "0012.500"},
		{"((((1))))", "1"},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			node, err := Parse(tt.expr, DefaultLimits)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.expr, err)
			}
			if got := node.String(); got != tt.want {
				t.Errorf("Parse(%q) = %s, want %s", tt.expr, got, tt.want)
			}
		})
	}
}

func TestParseSyntaxErrors(t *testing.T) {
	tests := []struct {
		expr    string
		pos     int
		message string
	}{
		{"", 0, "expression is empty"},
		{"   ", 3, "expression is empty"},
		{"2+", 2, "unexpected end of expression"},
		{"2**3", 2, "unexpected '*'"},
		{"+2", 0, "unexpected '+'"},
		{"2+(+3)", 3, "unexpected '+'"},
		{"(2", 2, "missing ')' for '(' at position 0"},
		{"((2)", 4, "missing ')' for '(' at position 0"},
		{"2)", 1, "unexpected ')'"},
		{"()", 1, "empty parentheses"},
		{"2 3", 2, "unexpected number 3"},
		{"2(3)", 1, "unexpected '('"},
		{"(1)(2)", 3, "unexpected '('"},
		{"1.", 2, "expected a digit after the decimal point"},
		{".", 1, "expected a digit after the decimal point"},
		{"1.2.3", 3, "unexpected second decimal point"},
		{"1..2", 2, "expected a digit after the decimal point"},
		{"abc", 0, "unknown name \"abc\""},
		{"2+pi", 2, "unknown name \"pi\""},
		{"sqrt 4", 5, "expected '(' after sqrt"},
		{"sqrt", 4, "expected '(' after sqrt"},
		{"sqrt(", 5, "unexpected end of expression"},
		{"sqrt()", 5, "empty parentheses"},
		{"2^", 2, "unexpected end of expression"},
		{"2^^3", 2, "unexpected '^'"},
		{"$", 0, "unexpected character '$'"},
		{"2×3", 1, "unexpected character '×'"},
		{"1e5", 1, "unknown name \"e\""},
		{"1,000", 1, "unexpected character ','"},
		{"-", 1, "unexpected end of expression"},
		{"2+3)*4", 3, "unexpected ')'"},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			_, err := Parse(tt.expr, DefaultLimits)
			assertError(t, err, KindSyntax, tt.pos)
			var calcErr *Error
			errors.As(err, &calcErr)
			if calcErr.Message != tt.message {
				t.Errorf("message = %q, want %q", calcErr.Message, tt.message)
			}
		})
	}
}

func TestSyntaxErrorsComeBeforeMathErrors(t *testing.T) {
	tests := []struct {
		expr string
		pos  int
	}{
		{"1/0+", 4},
		{"0^0)", 3},
		{"sqrt(-1) 2", 9},
		{"2^100000 $", 9},
		{"1/0 + 1e", 7},
	}
	c := New(DefaultLimits)
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			_, err := c.Evaluate(tt.expr, Options{})
			assertError(t, err, KindSyntax, tt.pos)
		})
	}
}

func TestParseLimits(t *testing.T) {
	limits := Limits{MaxExpressionLength: 30, MaxDepth: 3, MaxNumberDigits: 5, MaxExponent: 100, MaxBits: 256}
	tests := []struct {
		name string
		expr string
		kind ErrorKind
		pos  int
	}{
		{"length at limit", strings.Repeat("1", 5) + strings.Repeat("+1", 12) + "+", KindSyntax, 30},
		{"length over limit", strings.Repeat("1+", 15) + "1", KindLimit, NoPosition},
		{"length counts characters not bytes", strings.Repeat("×", 31), KindLimit, NoPosition},
		{"number at limit", "12345+1.2345", 0, 0},
		{"number over limit", "1+123456", KindLimit, 2},
		{"fraction digits count", "1.23456", KindLimit, 0},
		{"nesting at limit", "(((1)))", 0, 0},
		{"nesting over limit", "((((1))))", KindLimit, 3},
		{"unary minus counts as nesting", "----1", KindLimit, 3},
		{"chained powers count as nesting", "2^2^2^2^2", KindLimit, 7},
		{"sqrt counts as nesting", "sqrt(sqrt(sqrt(sqrt(1))))", KindLimit, 19},
		{"siblings do not add up", "(1)+(2)+(3)+(4)", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.expr, limits)
			if tt.kind == 0 {
				if err != nil {
					t.Fatalf("Parse(%q) error: %v", tt.expr, err)
				}
				return
			}
			assertError(t, err, tt.kind, tt.pos)
		})
	}
}

func assertError(t *testing.T, err error, kind ErrorKind, pos int) {
	t.Helper()
	var calcErr *Error
	if !errors.As(err, &calcErr) {
		t.Fatalf("error = %v, want *Error of kind %s", err, kind)
	}
	if calcErr.Kind != kind || calcErr.Position != pos {
		t.Fatalf("error = %v (kind %s, position %d), want kind %s at position %d", err, calcErr.Kind, calcErr.Position, kind, pos)
	}
}
