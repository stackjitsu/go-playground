package main

import (
	"errors"
	"fmt"
)

func divide(a, b int) (int, error) {

	if b == 0 {
		return 0, errors.New("no none zero values")
	}

	return a / b, nil
}

func main() {

	a, b := 10, 3
	results, err := divide(a, b)
	if err != nil {
		fmt.Println("err msg! ", err)
		return
	}

	fmt.Println("results are: ", results)
	newa := float64(a)
	newb := float64(b)

	results2 := newa / newb
	fmt.Println("results float are: ", results2)
}
