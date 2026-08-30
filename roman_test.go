package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestIntToRoman(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{1, "I"},
		{4, "IV"},
		{9, "IX"},
		{40, "XL"},
		{1987, "MCMLXXXVII"},
		{3999, "MMMCMXCIX"},
	}

	for _, tc := range cases {
		got, err := IntToRoman(tc.n)
		if err != nil {
			t.Fatalf("IntToRoman(%d): %v", tc.n, err)
		}
		if got != tc.want {
			t.Errorf("IntToRoman(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

func TestIntToRomanRange(t *testing.T) {
	for _, n := range []int{-1, 0, 4000} {
		if _, err := IntToRoman(n); err == nil {
			t.Errorf("IntToRoman(%d) expected an error", n)
		}
	}
}

func TestRomanToInt(t *testing.T) {
	cases := []struct {
		input string
		want  int
	}{
		{"I", 1},
		{"iv", 4},
		{"MCMLXXXVII", 1987},
		{"MMMCMXCIX", 3999},
	}

	for _, tc := range cases {
		got, err := RomanToInt(tc.input)
		if err != nil {
			t.Fatalf("RomanToInt(%q): %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("RomanToInt(%q) = %d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestRomanToIntRejectsNonCanonical(t *testing.T) {
	for _, input := range []string{"", "IIII", "IC", "VX", "MMMM", "ABC", "M C"} {
		if _, err := RomanToInt(input); err == nil {
			t.Errorf("RomanToInt(%q) expected an error", input)
		}
	}
}

func TestRun(t *testing.T) {
	var out bytes.Buffer

	if err := run([]string{"1987", "--to", "roman"}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "MCMLXXXVII" {
		t.Fatalf("got %q", out.String())
	}

	out.Reset()
	if err := run([]string{"--to", "int", "MCMLXXXVII"}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "1987" {
		t.Fatalf("got %q", out.String())
	}
}
