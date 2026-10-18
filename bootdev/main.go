package main

import (
	"fmt"
	"net/http"
)

func main() {

	// Create a new ServeMux
	mux := http.NewServeMux()


func home (w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w, "homepg")
}






mux.HandleFunc("/", homehandler)




	// Create a new server
	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Start the server
	server.ListenAndServe()
}
