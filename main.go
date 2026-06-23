package main

import (
	"fmt"
	"net/http"
)

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "my name is valentine!")
	fmt.Fprintf(w,"sameone visited")
}

func family(w http.ResponseWriter, r *http.Request)  {
	fmt.Fprintf(w,"hello word! from oke-c web")
	
}

func main() {
	http.HandleFunc("/", homePage)
	http.HandleFunc("/home", family)


	http.ListenAndServe(":8080", nil)
}
