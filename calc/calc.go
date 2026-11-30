package calc

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

var ErrDivideByZero = errors.New("cannot divide by zero")

type InputError struct {
	Value string
}

func (e *InputError) Error() string {
	return fmt.Sprintf("invalid number %q", e.Value)
}

func ParseOperand(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, &InputError{Value: s}
	}
	return v, nil
}

func Add(a, b float64) float64 {
	return round2(a + b)
}

func Sub(a, b float64) float64 {
	return round2(a - b)
}

func Mul(a, b float64) float64 {
	return round2(a * b)
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("calc.Divide(%v, %v): %w", a, b, ErrDivideByZero)
	}
	return round2(a / b), nil
}

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}
