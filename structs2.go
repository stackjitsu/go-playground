package main

import (
	"fmt"
	"unsafe"
)

type our struct {
	a int
	b string
	d int
}

func main() {

	fmt.Println(unsafe.Sizeof(our{}))

}
