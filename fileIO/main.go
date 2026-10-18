package main

import (
	"fmt"
	"io"
	"os"
)

func main() {

	file, err := os.Create("file2.txt")

	if err != nil {
		fmt.Println("err msg", err)
		return

	}
	defer file.Close()

	file.WriteString("hello, world \n")
	file.WriteString("i am 23 \n")

	file2, err := os.Open("file2.txt")
	if err != nil {
		fmt.Println("err msg", err)

		return
	}
	defer file.Close()
	content, err := io.ReadAll(file2)
	if err != nil {
		fmt.Println("err msg", err)
		return
	}
	fmt.Println(string(content))
}
