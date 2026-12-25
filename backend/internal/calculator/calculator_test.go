package calculator

import (
	"strings"
	"testing"
)

func places(n int) *int { return &n }

func TestEvaluate(t *testing.T) {
	tests := []struct {
		expr string
		opts Options
		want string
	}{
		{"2+3*4", Options{}, "14"},
		{"2+3*4", Options{DecimalPlaces: places(2)}, "14.00"},
		{"(2+3)*4", Options{}, "20"},
		{"10-4-3", Options{}, "3"},
		{"2^3^2", Options{}, "512"},
		{"(2^3)^2", Options{}, "64"},
		{"-2^2", Options{}, "-4"},
		{"(-2)^2", Options{}, "4"},
		{"(-2)^3", Options{}, "-8"},
		{"2^-1", Options{}, "0.5"},
		{"2^-2^2", Options{}, "0.0625"},
		{"(2/3)^-2", Options{}, "2.25"},
		{"(-2/3)^-3", Options{}, "-3.375"},
		{"--2", Options{}, "2"},
		{"2--3", Options{}, "5"},
		{"0.1+0.2", Options{}, "0.3"},
		{"0.1*3", Options{}, "0.3"},
		{"1/3*3", Options{}, "1"},
		{"1/3", Options{}, "0.3333333333333333333333333333333333"},
		{"2/3", Options{}, "0.6666666666666666666666666666666667"},
		{"-2/3", Options{}, "-0.6666666666666666666666666666666667"},
		{"1/4", Options{}, "0.25"},
		{"7/2", Options{}, "3.5"},
		{"50%200", Options{}, "100"},
		{"10%50", Options{}, "5"},
		{"10%50*2", Options{}, "10"},
		{"200*10%100", Options{}, "2000"},
		{"5%0", Options{}, "0"},
		{"12.5%8", Options{}, "1"},
		{"sqrt(16)", Options{}, "4"},
		{"sqrt(2.25)", Options{}, "1.5"},
		{"sqrt(9/4)", Options{}, "1.5"},
		{"sqrt(0)", Options{}, "0"},
		{"sqrt(-0)", Options{}, "0"},
		{"sqrt(2)", Options{}, "1.414213562373095048801688724209698"},
		{"sqrt(3)", Options{}, "1.732050807568877293527446341505872"},
		{"sqrt(2)^2", Options{}, "2"},
		{"sqrt(2)*sqrt(2)", Options{}, "2"},
		{"sqrt(2*10^-80)", Options{}, "1.414213562373095048801688724209698E-40"},
		{"sqrt(2)", Options{DecimalPlaces: places(4)}, "1.4142"},
		{"2^0.5", Options{}, "1.4142135623731"},
		{"2^0.5", Options{DecimalPlaces: places(4)}, "1.4142"},
		{"2^0.5", Options{DecimalPlaces: places(20)}, "1.41421356237310000000"},
		{"4^0.5", Options{}, "2"},
		{"8^(1/3)", Options{}, "2"},
		{"-8^(1/3)", Options{}, "-2"},
		{"0^0.5", Options{}, "0"},
		{"1^0.5", Options{}, "1"},
		{"10^20.5", Options{}, "3.16227766016838E+20"},
		{"10^20.5", Options{DecimalPlaces: places(2)}, "316227766016838000000.00"},
		{"10^(400^0.5)", Options{}, "1E+20"},
		{"2^0.5*0", Options{}, "0"},
		{"2^0.5*0", Options{DecimalPlaces: places(3)}, "0.000"},
		{"1^100000", Options{}, "1"},
		{"(-1)^100001", Options{}, "-1"},
		{"(-1)^100000", Options{}, "1"},
		{"0^100000", Options{}, "0"},
		{"2^10000", Options{}, "1.995063116880758384883742162683585E+3010"},
		{"2^200", Options{}, "1.606938044258990275541962092341163E+60"},
		{"2^-200", Options{}, "6.223015277861141707144064053780124E-61"},
		{"1234567890123456789012345678901234", Options{}, "1234567890123456789012345678901234"},
		{"99999999999999999999999999999999999", Options{}, "1E+35"},
		{"10^33", Options{}, "1000000000000000000000000000000000"},
		{"10^34", Options{}, "1E+34"},
		{"0.000001", Options{}, "0.000001"},
		{"0.0000001", Options{}, "1E-7"},
		{"-0.0000012", Options{}, "-0.0000012"},
		{"-0.00000012", Options{}, "-1.2E-7"},
		{"0.1234567890123456789012345678901234567", Options{}, "0.1234567890123456789012345678901235"},
		{"-0", Options{}, "0"},
		{"-0", Options{DecimalPlaces: places(2)}, "0.00"},
		{"-0.001", Options{DecimalPlaces: places(2)}, "0.00"},
		{"0.001", Options{DecimalPlaces: places(0)}, "0"},
		{"1/3", Options{DecimalPlaces: places(20)}, "0.33333333333333333333"},
		{"2/3", Options{DecimalPlaces: places(0)}, "1"},
		{"123456789", Options{DecimalPlaces: places(0)}, "123456789"},
		{"10^40", Options{DecimalPlaces: places(1)}, "10000000000000000000000000000000000000000.0"},
		{"1.005", Options{DecimalPlaces: places(2)}, "1.00"},
		{"1.005", Options{Rounding: HalfUp, DecimalPlaces: places(2)}, "1.01"},
	}
	c := New(DefaultLimits)
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			got, err := c.Evaluate(tt.expr, tt.opts)
			if err != nil {
				t.Fatalf("Evaluate(%q) error: %v", tt.expr, err)
			}
			if got != tt.want {
				t.Errorf("Evaluate(%q) = %q, want %q", tt.expr, got, tt.want)
			}
		})
	}
}

func TestRoundingTies(t *testing.T) {
	tests := []struct {
		expr     string
		places   *int
		halfEven string
		halfUp   string
	}{
		{"0.5", places(0), "0", "1"},
		{"1.5", places(0), "2", "2"},
		{"2.5", places(0), "2", "3"},
		{"3.5", places(0), "4", "4"},
		{"-0.5", places(0), "0", "-1"},
		{"-2.5", places(0), "-2", "-3"},
		{"-3.5", places(0), "-4", "-4"},
		{"0.125", places(2), "0.12", "0.13"},
		{"0.135", places(2), "0.14", "0.14"},
		{"-0.125", places(2), "-0.12", "-0.13"},
		{"1/8", places(2), "0.12", "0.13"},
		{"5/2", places(0), "2", "3"},
		{"1/200", places(2), "0.00", "0.01"},
		{"2.675", places(2), "2.68", "2.68"},
		{"2.665", places(2), "2.66", "2.67"},
		{"0.12500000000000000000001", places(2), "0.13", "0.13"},
		{"0.12499999999999999999999", places(2), "0.12", "0.12"},
		{"25", places(0), "25", "25"},
		{"12345678901234567890123456789012345", nil, "1.234567890123456789012345678901234E+34", "1.234567890123456789012345678901235E+34"},
		{"12345678901234567890123456789012335", nil, "1.234567890123456789012345678901234E+34", "1.234567890123456789012345678901234E+34"},
		{"0.12345678901234567890123456789012345", nil, "0.1234567890123456789012345678901234", "0.1234567890123456789012345678901235"},
		{"-0.12345678901234567890123456789012345", nil, "-0.1234567890123456789012345678901234", "-0.1234567890123456789012345678901235"},
		{"2^-1", places(0), "0", "1"},
		{"0.5^0.5^0", places(0), "0", "1"},
		{"2.5^1.0", places(0), "2", "3"},
	}
	c := New(DefaultLimits)
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			for _, mode := range []struct {
				rounding RoundingMode
				want     string
			}{{HalfEven, tt.halfEven}, {HalfUp, tt.halfUp}} {
				got, err := c.Evaluate(tt.expr, Options{Rounding: mode.rounding, DecimalPlaces: tt.places})
				if err != nil {
					t.Fatalf("Evaluate(%q, %s) error: %v", tt.expr, mode.rounding, err)
				}
				if got != mode.want {
					t.Errorf("Evaluate(%q, %s) = %q, want %q", tt.expr, mode.rounding, got, mode.want)
				}
			}
		})
	}
}

func TestEvaluateMathErrors(t *testing.T) {
	tests := []struct {
		expr string
		kind ErrorKind
		pos  int
	}{
		{"1/0", KindDivisionByZero, 1},
		{"1/(2-2)", KindDivisionByZero, 1},
		{"5+3/0", KindDivisionByZero, 3},
		{"0/0", KindDivisionByZero, 1},
		{"0^0", KindUndefined, 1},
		{"(1-1)^(2-2)", KindUndefined, 5},
		{"0^-1", KindDivisionByZero, 1},
		{"0^-0.5", KindDivisionByZero, 1},
		{"sqrt(-1)", KindUndefined, 0},
		{"2+sqrt(-4)", KindUndefined, 2},
		{"(-8)^(1/3)", KindUndefined, 4},
		{"(-2)^0.5", KindUndefined, 4},
		{"2^100000", KindOutOfRange, 1},
		{"2^-100000", KindOutOfRange, 1},
		{"2^(10^30)", KindOutOfRange, 1},
		{"2^-(2^63)", KindOutOfRange, 1},
		{"10^5000", KindOutOfRange, 2},
		{"2^16384", KindOutOfRange, 1},
		{"(10^400)^0.5", KindOutOfRange, 8},
		{"(10^-400)^0.5", KindOutOfRange, 9},
		{"10^400.5", KindOutOfRange, 2},
		{"0.5^10000.5", KindOutOfRange, 3},
		{"2^10000*2^10000", KindOutOfRange, 7},
		{"1/0 + 0^0", KindDivisionByZero, 1},
	}
	c := New(DefaultLimits)
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			_, err := c.Evaluate(tt.expr, Options{})
			assertError(t, err, tt.kind, tt.pos)
		})
	}
}

func TestEvaluateInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		opts Options
	}{
		{"negative places", Options{DecimalPlaces: places(-1)}},
		{"too many places", Options{DecimalPlaces: places(MaxDecimalPlaces + 1)}},
		{"unknown rounding", Options{Rounding: RoundingMode(7)}},
	}
	c := New(DefaultLimits)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := c.Evaluate("1+1", tt.opts)
			assertError(t, err, KindInvalidOption, NoPosition)
		})
	}
	if _, err := c.Evaluate("1", Options{DecimalPlaces: places(MaxDecimalPlaces)}); err != nil {
		t.Errorf("max decimal places rejected: %v", err)
	}
}

func TestParseRoundingMode(t *testing.T) {
	tests := []struct {
		in   string
		want RoundingMode
		ok   bool
	}{
		{"half-even", HalfEven, true},
		{"half-up", HalfUp, true},
		{"HALF-UP", HalfEven, false},
		{"", HalfEven, false},
		{"up", HalfEven, false},
	}
	for _, tt := range tests {
		got, ok := ParseRoundingMode(tt.in)
		if got != tt.want || ok != tt.ok {
			t.Errorf("ParseRoundingMode(%q) = %v, %v; want %v, %v", tt.in, got, ok, tt.want, tt.ok)
		}
		if ok && got.String() != tt.in {
			t.Errorf("%v.String() = %q, want %q", got, got.String(), tt.in)
		}
	}
	if RoundingMode(9).String() != "unknown" {
		t.Error("unknown rounding mode should print as unknown")
	}
}

func TestErrorStrings(t *testing.T) {
	tests := []struct {
		err  *Error
		want string
	}{
		{&Error{Kind: KindSyntax, Message: "bad", Position: 3}, "syntax error at position 3: bad"},
		{&Error{Kind: KindLimit, Message: "long", Position: NoPosition}, "limit error: long"},
		{&Error{Kind: KindInvalidOption, Message: "x", Position: NoPosition}, "invalid option error: x"},
		{&Error{Kind: KindDivisionByZero, Message: "x", Position: 1}, "division by zero error at position 1: x"},
		{&Error{Kind: KindUndefined, Message: "x", Position: 1}, "undefined error at position 1: x"},
		{&Error{Kind: KindOutOfRange, Message: "x", Position: 1}, "out of range error at position 1: x"},
		{&Error{Kind: ErrorKind(99), Message: "x", Position: NoPosition}, "unknown error: x"},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("Error() = %q, want %q", got, tt.want)
		}
	}
}

func TestEvaluateLongButValidExpression(t *testing.T) {
	expr := strings.Repeat("1+", 499) + "1"
	got, err := New(DefaultLimits).Evaluate(expr, Options{})
	if err != nil || got != "500" {
		t.Fatalf("Evaluate(1+...+1) = %q, %v; want 500", got, err)
	}
}
