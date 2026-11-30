package main

import "fmt"

func main() {
	fmt.Println("Trap: the slice shares the array's memory")
	arr := [5]int{1, 2, 3, 4, 5}
	s := arr[1:3]
	s[0] = 99
	fmt.Println("array:", arr)
	fmt.Println("slice:", s)

	fmt.Println()
	fmt.Println("Fix: copy into a new slice first")
	arr2 := [5]int{1, 2, 3, 4, 5}
	c := make([]int, 2)
	copy(c, arr2[1:3])
	c[0] = 99
	fmt.Println("array:", arr2)
	fmt.Println("copy: ", c)
}
