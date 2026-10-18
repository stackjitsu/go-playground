package main

import "fmt"

func main() {

	var loggedin bool = true
	var isstaff bool = false
	var haspermission bool = false

	if loggedin == true && (isstaff || haspermission) {
		fmt.Println("approved")

	} else {
		fmt.Println("denied")
	}

}
