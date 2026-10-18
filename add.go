package main

import "fmt"

func add(x, y int) (sum int) {
	sum = (x + y)

	return
}

func sub(x, y int) (subtract int) {
	subtract = (x - y)

	return

}

func main() {
	var x, y int

	fmt.Print("Enter X: \n")
	fmt.Scanln(&x)
	fmt.Print("Enter y: \n")
	fmt.Scanln(&y)

	resultsAdd := add(x, y)
	fmt.Println("the sum is:", resultsAdd)
	resultSub := sub(x, y)
	fmt.Println("the sub is:", resultSub)

}
