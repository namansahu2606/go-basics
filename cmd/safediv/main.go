package main

import (
	"errors"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func stats(nums ...int) (min, max int) {
	if len(nums) == 0 {
		return
	}
	min, max = nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return
}

func printDivide(a, b float64) {
	result, err := divide(a, b)
	if err != nil {
		fmt.Printf("divide(%g, %g): error: %v\n", a, b, err)
		return
	}
	fmt.Printf("divide(%g, %g) = %.2f\n", a, b, result)
}

func main() {
	defer fmt.Println("done")

	printDivide(10, 4)
	printDivide(7, 0)

	fmt.Println("sum(1, 2, 3) =", sum(1, 2, 3))
	s := []int{10, 20, 30, 40}
	fmt.Println("sum(s...) =", sum(s...), "for s =", s)

	lo, hi := stats(4, -2, 9, 1)
	fmt.Printf("stats(4, -2, 9, 1): min=%d max=%d\n", lo, hi)
	lo, hi = stats(s...)
	fmt.Printf("stats(s...): min=%d max=%d\n", lo, hi)
}
