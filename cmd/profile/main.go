package main

import "fmt"

const city = "Jaipur"

func main() {
	var name string = "Naman"
	age := 27
	height := 1.89

	fmt.Printf("My name is %s, I am %d years old, %.2f m tall, and I live in %s.\n",
		name, age, height, city)

	fmt.Printf("name: %T\n", name)
	fmt.Printf("age: %T\n", age)
	fmt.Printf("height: %T\n", height)
	fmt.Printf("city: %T\n", city)
}
