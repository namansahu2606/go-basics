package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/namansahu2606/go-basics/calc"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: calc <number> <+|-|x|/> <number>")
		fmt.Fprintln(os.Stderr, "example: calc 10 / 2")
		os.Exit(1)
	}

	result, err := run(os.Args[1], os.Args[2], os.Args[3])
	if err != nil {
		var ie *calc.InputError
		switch {
		case errors.Is(err, calc.ErrDivideByZero):
			fmt.Fprintln(os.Stderr, "cannot divide by zero")
		case errors.As(err, &ie):
			fmt.Fprintf(os.Stderr, "%q is not a number; please enter a value like 10 or 2.5\n", ie.Value)
		default:
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}

	fmt.Println(result)
}

func run(left, op, right string) (float64, error) {
	a, err := calc.ParseOperand(left)
	if err != nil {
		return 0, err
	}
	b, err := calc.ParseOperand(right)
	if err != nil {
		return 0, err
	}

	switch op {
	case "+":
		return calc.Add(a, b), nil
	case "-":
		return calc.Sub(a, b), nil
	case "x", "*":
		return calc.Mul(a, b), nil
	case "/":
		return calc.Divide(a, b)
	default:
		return 0, fmt.Errorf("unknown operator %q; use +, -, x or /", op)
	}
}
