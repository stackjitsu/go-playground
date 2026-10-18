package main

type MathFunc func(int, int) int

func main() {

	var funcs [2]MathFunc
	funcs[0] = func(a, b int) int { return a + b }
	funcs[1] = func(a, b int) int { return a * b }

}

// type -- used for creating aliases
// go is weird
