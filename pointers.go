package main

import "fmt"

func update(i *int) {
	*i = 200

}

func main() {

	p := 10

	update(&p)
	fmt.Println(p)
	fmt.Println(&p)

}
