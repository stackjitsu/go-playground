package main

import (
	"errors"
	"fmt"
	"math"
)

func sqRoot(number int) (float64, error) {

	if number == 0 {
		return 0, errors.New("no non zero and negative numbers")

	}

	return math.Sqrt(float64(number)), nil

}

func main() {

	results, error := sqRoot(9)

	if error != nil {
		fmt.Println("error msg", error)
		return
	}

	fmt.Printf("the sqroot of %v is  ", results)

}
