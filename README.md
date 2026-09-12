# roman-numeral-cli

A small Go command line converter for integers and Roman numerals. It accepts values from 1 to 3999 and rejects non-canonical Roman forms such as `IIII` or `IC`.

## Quick start

Run it directly from the module:

```sh
go run . 1987 --to roman
# MCMLXXXVII
```

Convert back to an integer:

```sh
go run . MCMLXXXVII --to int
# 1987
```

If you want the binary on your path, install it with Go:

```sh
go install github.com/ikingos18/roman-numeral-cli@latest
roman 42 --to roman
# XLII
```

## How it works

The converter uses a fixed value table from 1000 down to 1. For integer input it repeatedly appends the largest matching symbol. For Roman input it parses the same table, then converts the result back to a numeral and compares the strings. That round trip catches most invalid and non-canonical spellings.

## Options

| Argument | Meaning |
| --- | --- |
| `<value>` | One integer or one Roman numeral. |
| `--to roman` | Treat the value as an integer and print a Roman numeral. |
| `--to int` | Treat the value as a Roman numeral and print an integer. |
| `--to auto` | Infer the direction from the value; this is the default. |
| `-h`, `--help` | Print usage text. |

The order of the value and `--to` flag does not matter. `roman 1987 --to roman` and `roman --to roman 1987` are equivalent.

## Examples

```text
$ roman 4 --to roman
IV

$ roman 3999 --to roman
MMMCMXCIX

$ roman MCMXC --to int
1990

$ roman IIII --to int
error: invalid Roman numeral
```

Lowercase Roman input is accepted and normalized. Spaces and punctuation are not accepted.

## Validation rules

- Integers must be between 1 and 3999.
- Roman numerals must use standard subtractive forms.
- Empty input, unknown flags, and extra positional values return an error.
- Invalid input exits with status 1 and prints the error to stderr.

## Project layout

```text
main.go        command line parsing and output
roman.go       conversion and validation logic
roman_test.go  table tests and CLI checks
go.mod         module metadata
```

## Development and tests

```sh
go test ./...
go vet ./...
gofmt -l .
```

The code uses only the Go standard library.

## Limitations and license

The converter intentionally covers the classic 1 to 3999 range. Larger values and overbars are outside scope. See `LICENSE` for the MIT terms.
