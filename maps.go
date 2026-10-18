package main

import (
	"fmt"
)

func main() {

	countries := map[string]string{

		"ke": "kenya",
		"uk": "unitedKingdom",
		"SA": "southAfrica",
	}

	countries["N"] = "Nigeria"

	countries["uk"] = "something african"

	delete(countries, "ke")

	for i, country := range countries {
		fmt.Printf("The country at index %s is %s \n", i, country)

	}
}
