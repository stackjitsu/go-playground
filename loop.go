package main

import "fmt"

func main() {

	var sum int

	for i := 1; i < 10; i++ {

		sum += i + (i * i)
		fmt.Println(sum)

	}
}
