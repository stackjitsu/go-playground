package main

import (
	"fmt"
)

func appendSlice(a []int) []int {

	return append(a, 32)

}

func passbyPointer(b *[]int) {

	*b = append(*b, 45)

}

func main() {
	s1 := make([]int, 2, 2)

	s1[0], s1[1] = 22, 23

	fmt.Println(s1)

	fmt.Println(appendSlice(s1))
	passbyPointer(&s1)
	fmt.Println(s1)

}
