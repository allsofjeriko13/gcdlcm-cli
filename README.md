# gcdlcm-cli

Greatest common divisor and least common multiple for a list of integers.

```
go run . 12 18 24
```

```
gcd: 6
lcm: 72
```

## How it works

The GCD fold runs Euclid's algorithm on absolute values, so `go run . -24 36`
reports `12` rather than `-12`. The LCM fold divides by the running GCD before
multiplying, which keeps the intermediate product small, and it returns an
error instead of wrapping when the result would not fit in an `int64`.

A zero anywhere in the list makes the LCM zero; an all-zero list reports a GCD
of zero.

## Options

| flag | default | meaning |
| --- | --- | --- |
| `-json` | off | print one JSON object instead of two plain lines |

Flags come before the integers, which is how Go's `flag` package reads them.

## Examples

```
$ go run . -json 12 18 24
{"gcd":6,"lcm":72}

$ go run . 7 13
gcd: 1
lcm: 91

$ go run . 0 5
gcd: 5
lcm: 0

$ go run . 12 18 24 36
gcd: 6
lcm: 216
```

A non-numeric argument stops the run before any output:

```
$ go run . 12 x
gcdlcm: invalid integer "x"
```

## Project layout

```
main.go         flag parsing, argument conversion, output
gcdlcm.go       GCD, LCM, overflow-checked multiply, list fold
gcdlcm_test.go  table tests for the math and the CLI
```

## Development and tests

```
git clone https://github.com/allsofjeriko13/gcdlcm-cli
cd gcdlcm-cli
go vet ./...
go test ./...
gofmt -l .
```

`gofmt -l .` prints nothing when the tree is formatted.

## Limitations

- Input values must fit in `int64`; the parser rejects anything larger.
- The LCM is checked for overflow, the GCD is not, since it never grows.
- The whole list is held in memory; there is no streaming mode.
- No prime factorisation, so this is not a factoring tool.

## License

MIT. See `LICENSE`.
