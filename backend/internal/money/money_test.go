package money

import (
	"math/big"
	"testing"
)

func TestParseQuantityValid(t *testing.T) {
	cases := map[string]string{
		"1250.500":        "1250.500",
		"0":               "0.000",
		"12":              "12.000",
		"0.001":           "0.001",
		"99999999999.999": "99999999999.999",
	}
	for in, want := range cases {
		q, err := ParseQuantity(in)
		if err != nil {
			t.Fatalf("parse %q: %v", in, err)
		}
		if got := FormatQuantity(q); got != want {
			t.Errorf("format %q = %q, want %q", in, got, want)
		}
	}
}

func TestParseQuantityRejectsBadValues(t *testing.T) {
	for _, in := range []string{"", "-1", "1.1234", "1e3", "abc", "123456789012.000"} {
		if _, err := ParseQuantity(in); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}

func TestRateToMinorHalfUp(t *testing.T) {
	q, err := ParseQuantity("0.001")
	if err != nil {
		t.Fatal(err)
	}
	// 0.001 * 500 minor units = 0.5 minor -> 1 (half away from zero)
	got, err := RateToMinor(q, 500)
	if err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
	got, err = RateToMinor(new(big.Rat).Neg(q), 500)
	if err != nil {
		t.Fatal(err)
	}
	if got != -1 {
		t.Fatalf("negative got %d, want -1", got)
	}
}

func TestRateToMinorExact(t *testing.T) {
	q, err := ParseQuantity("1250.500")
	if err != nil {
		t.Fatal(err)
	}
	got, err := RateToMinor(q, 45000) // KES 450 per tonne => KES 562,725.00
	if err != nil {
		t.Fatal(err)
	}
	if got != 56272500 {
		t.Fatalf("got %d, want 56272500", got)
	}
}

func TestAddMinorOverflow(t *testing.T) {
	if _, err := AddMinor(9223372036854775807, 1); err == nil {
		t.Fatal("expected overflow error")
	}
	got, err := AddMinor(100, 50)
	if err != nil || got != 150 {
		t.Fatalf("got %d, err %v", got, err)
	}
}
