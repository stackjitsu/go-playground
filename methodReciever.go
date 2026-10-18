package main

import "fmt"

type Rectangle struct {
	length int
	width  int
}

func (r Rectangle) area() int {

	return r.length * r.width

}

func main() {
	r := Rectangle{length: 2, width: 2}
	fmt.Println("the area of a rec is: ", r.area())
}
