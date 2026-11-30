# go-basics

Small Go programs written while learning Go, one per chapter. Each program lives in its own folder under `cmd/`.

## Requirements

- Go 1.27 or newer

## Setup

```bash
git clone git@github.com:namansahu2606/go-basics.git
cd go-basics
```

To create the module from scratch instead:

```bash
mkdir go-basics && cd go-basics
go mod init github.com/namansahu2606/go-basics
mkdir -p cmd/profile cmd/temperature
```

## Programs

| Program | What it does | Run |
|---|---|---|
| `cmd/profile` | Prints a profile sentence and the type of each value | `go run ./cmd/profile` |
| `cmd/temperature` | Converts Celsius to Fahrenheit | `go run ./cmd/temperature 37` |
| `cmd/fizzbuzz` | Prints 1 to 100 with Fizz, Buzz and FizzBuzz | `go run ./cmd/fizzbuzz` |
| `cmd/safediv` | Safe division with errors, variadic `sum`, `stats` with named results, and `defer` | `go run ./cmd/safediv` |

## Check

```bash
go vet ./...
```
