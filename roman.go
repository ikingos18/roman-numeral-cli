package main

import (
	"errors"
	"strings"
)

var (
	ErrOutOfRange   = errors.New("number must be between 1 and 3999")
	ErrInvalidRoman = errors.New("invalid Roman numeral")
)

type romanValue struct {
	value  int
	symbol string
}

var romanTable = []romanValue{
	{1000, "M"},
	{900, "CM"},
	{500, "D"},
	{400, "CD"},
	{100, "C"},
	{90, "XC"},
	{50, "L"},
	{40, "XL"},
	{10, "X"},
	{9, "IX"},
	{5, "V"},
	{4, "IV"},
	{1, "I"},
}

func IntToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", ErrOutOfRange
	}

	var b strings.Builder
	for _, item := range romanTable {
		for n >= item.value {
			b.WriteString(item.symbol)
			n -= item.value
		}
	}
	return b.String(), nil
}

func RomanToInt(input string) (int, error) {
	value := strings.ToUpper(strings.TrimSpace(input))
	if value == "" {
		return 0, ErrInvalidRoman
	}

	total := 0
	remaining := value
	for _, item := range romanTable {
		for strings.HasPrefix(remaining, item.symbol) {
			total += item.value
			remaining = remaining[len(item.symbol):]
		}
	}
	if remaining != "" {
		return 0, ErrInvalidRoman
	}

	canonical, err := IntToRoman(total)
	if err != nil || canonical != value {
		return 0, ErrInvalidRoman
	}
	return total, nil
}
