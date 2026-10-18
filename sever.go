package main

import (
	"fmt"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "welcome to my home page")

}
func contact(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "contact us on contactsupport@gmail.com")
}
func help(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, "help")
}

func main() {

	http.HandleFunc("/", home)
	http.HandleFunc("/contact", contact)
	http.HandleFunc("/help", help)
	http.ListenAndServe(":8080", nil)

}
