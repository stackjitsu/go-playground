package main

import "fmt"

func swap(a, b string) (string, string) {
	temp := a
	a = b
	b = temp
	return a, b

}

func main() {

	fmt.Println(swap("hello", "world"))

}
