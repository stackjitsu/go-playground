package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	intslices := []int{1, 3, 45, 53}
	for _, n := range intslices {

		wg.Add(1)
		go func(num int) {
			defer wg.Done()
			fmt.Println(num)

		}(n)

	}

	wg.Wait()
}
