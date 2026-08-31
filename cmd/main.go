package main

import (
	"fmt"
	"rand_integer/internal"
)

func main() {
	fmt.Println("Enter an integer for the right boundary: ")

	n, err := internal.InputInt()

	if err != nil {
		panic(err)
	}

	randInput := internal.Rand(n)

	fmt.Printf("random integer on [0, %d) is %d", n, randInput)
}
