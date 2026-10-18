package main

import (
	"fmt"
)

func main() {

	slice := []int{}
	for i := 1; i < 100; i++ {
		slice = append(slice, i)

	}
	fmt.Println(slice)

	for _, int := range slice {
		switch {
		case int%15 == 0:
			fmt.Println("fizzfizz")

		case int%5 == 0:
			fmt.Println("buzz")

		case int%3 == 0:
			fmt.Println("fizz")

		default:
			fmt.Println(int)

		}

	}

}
