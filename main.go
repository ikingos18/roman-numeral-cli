package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageText = `Usage:
  roman <value> [--to roman|int]
  roman --to roman 1987
  roman --to int MCMLXXXVII

Convert integers from 1 to 3999 to Roman numerals, or convert canonical Roman numerals back to integers. Without --to, the converter infers the direction from the input.`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("missing value")
	}

	input := ""
	to := "auto"
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			fmt.Fprintln(out, usageText)
			return nil
		case arg == "--to":
			if i+1 >= len(args) {
				return errors.New("--to needs a value")
			}
			to = strings.ToLower(args[i+1])
			i++
		case strings.HasPrefix(arg, "--to="):
			to = strings.ToLower(strings.TrimPrefix(arg, "--to="))
		case strings.HasPrefix(arg, "-"):
			return fmt.Errorf("unknown option %q", arg)
		default:
			if input != "" {
				return errors.New("provide exactly one value")
			}
			input = arg
		}
	}
	if input == "" {
		return errors.New("missing value")
	}

	if to == "auto" {
		if _, err := strconv.Atoi(input); err == nil {
			to = "roman"
		} else {
			to = "int"
		}
	}

	switch to {
	case "roman":
		n, err := strconv.Atoi(input)
		if err != nil {
			return fmt.Errorf("not an integer: %q", input)
		}
		text, err := IntToRoman(n)
		if err != nil {
			return err
		}
		fmt.Fprintln(out, text)
	case "int":
		n, err := RomanToInt(input)
		if err != nil {
			return err
		}
		fmt.Fprintln(out, n)
	default:
		return fmt.Errorf("unknown --to value %q", to)
	}
	return nil
}
