package main

import (
	"fmt"
	"net/http"
)

func homehandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, "this is the home page")

}
func root(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, you've requested: %s\n", r.URL.Path)
}
func main() {

	http.HandleFunc("/home", homehandler)
	http.HandleFunc("/", root)

	http.ListenAndServe(":8080", nil)

}
