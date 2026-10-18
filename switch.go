package main

import "fmt"

func main() {

	arr_weekdays := []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
	for i := 0; i < len(arr_weekdays); i++ {
		fmt.Println("this are the days of the week: \n", arr_weekdays[i])
	}
}
