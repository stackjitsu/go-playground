package main

import "fmt"

func foo(s string) string {
	return s + "smile the world is beautiful"

}
func fizz(q string, fn func(string) string) string {

	return fn(q)

}

func main() {
	results := fizz("to me ", foo)
	fmt.Println(results)

}
