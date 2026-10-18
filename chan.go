package main

import (
	"fmt"
	"time"
)

func main() {

	ch := make(chan int, 10)

	go func() {

		for i := 0; i < 10; i++ {
			ch <- i
			//time.Sleep(time.Millisecond * 500)



		}
	}()

	results := <-ch

	fmt.Println(results)

}
