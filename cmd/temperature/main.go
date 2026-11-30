package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: temperature <celsius>")
		fmt.Fprintln(os.Stderr, "example: temperature 37")
		os.Exit(1)
	}

	input := os.Args[1]

	c, err := strconv.ParseFloat(input, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%q is not a valid temperature; please enter a number, e.g. 37 or -4.5\n", input)
		os.Exit(1)
	}

	f := c*9/5 + 32
	fmt.Printf("%.2f\n", f)
}
