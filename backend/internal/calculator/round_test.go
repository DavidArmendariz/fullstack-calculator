package calculator

import (
	"math/big"
	"testing"
)

func TestRoundToPlaces(t *testing.T) {
	tests := []struct {
		value  string
		places int
		mode   RoundingMode
		want   string
	}{
		{"1234.5", 0, HalfEven, "1234"},
		{"1234.5", 0, HalfUp, "1235"},
		{"1235.5", 0, HalfEven, "1236"},
		{"1250", -2, HalfEven, "12"},
		{"1350", -2, HalfEven, "14"},
		{"1250", -2, HalfUp, "13"},
		{"1251", -2, HalfEven, "13"},
		{"-1250", -2, HalfUp, "-13"},
		{"-1249", -2, HalfUp, "-12"},
		{"1/3", 3, HalfUp, "333"},
		{"2/3", 3, HalfEven, "667"},
		{"-2/3", 3, HalfEven, "-667"},
		{"0", 5, HalfUp, "0"},
		{"1/2", 0, HalfEven, "0"},
		{"-1/2", 0, HalfUp, "-1"},
	}
	for _, tt := range tests {
		r, _ := new(big.Rat).SetString(tt.value)
		got := roundToPlaces(r, tt.places, tt.mode).String()
		if got != tt.want {
			t.Errorf("roundToPlaces(%s, %d, %s) = %s, want %s", tt.value, tt.places, tt.mode, got, tt.want)
		}
	}
}

func TestFloorLog10(t *testing.T) {
	tests := []struct {
		value string
		want  int
	}{
		{"1", 0},
		{"9.999", 0},
		{"10", 1},
		{"99", 1},
		{"100", 2},
		{"0.1", -1},
		{"0.0999", -2},
		{"-1000", 3},
		{"1/3", -1},
		{"1/1024", -4},
		{"1024", 3},
	}
	for _, tt := range tests {
		r, _ := new(big.Rat).SetString(tt.value)
		if got := floorLog10(r); got != tt.want {
			t.Errorf("floorLog10(%s) = %d, want %d", tt.value, got, tt.want)
		}
	}
}

func TestDecimalFormatting(t *testing.T) {
	tests := []struct {
		coef   int64
		scale  int
		plain  string
		auto34 string
	}{
		{0, 0, "0", "0"},
		{5, 0, "5", "5"},
		{-5, 1, "-0.5", "-0.5"},
		{5, 3, "0.005", "0.005"},
		{12, -3, "12000", "12000"},
		{-1, 7, "-0.0000001", "-1E-7"},
		{123, 8, "0.00000123", "0.00000123"},
		{123, 9, "0.000000123", "1.23E-7"},
		{1, -34, "1" + "0000000000000000000000000000000000", "1E+34"},
		{-25, -40, "-25" + "0000000000000000000000000000000000000000", "-2.5E+41"},
	}
	for _, tt := range tests {
		d := decimal{coef: big.NewInt(tt.coef), scale: tt.scale}
		if got := d.plain(); got != tt.plain {
			t.Errorf("plain(%d, %d) = %q, want %q", tt.coef, tt.scale, got, tt.plain)
		}
		if got := d.auto(exactSignificantDigits); got != tt.auto34 {
			t.Errorf("auto(%d, %d) = %q, want %q", tt.coef, tt.scale, got, tt.auto34)
		}
	}
}

func TestTrimmed(t *testing.T) {
	tests := []struct {
		coef      int64
		scale     int
		wantCoef  int64
		wantScale int
	}{
		{1200, 4, 12, 2},
		{1200, 0, 12, -2},
		{0, 5, 0, 0},
		{7, 2, 7, 2},
		{-50, 2, -5, 1},
	}
	for _, tt := range tests {
		got := decimal{coef: big.NewInt(tt.coef), scale: tt.scale}.trimmed()
		if got.coef.Int64() != tt.wantCoef || got.scale != tt.wantScale {
			t.Errorf("trimmed(%d, %d) = (%s, %d), want (%d, %d)", tt.coef, tt.scale, got.coef, got.scale, tt.wantCoef, tt.wantScale)
		}
	}
}
