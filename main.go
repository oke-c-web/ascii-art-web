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
package main

import (
	"fmt"
	"net/http"
)

func main()  {
	http.HandleFunc("/", homePage)
	http.HandleFunc("/hello", homeHello)

	http.ListenAndServe(":8080", nil)
}

func homePage(w http.ResponseWriter, r *http.Request)  {
	fmt.Fprintf(w, "hi gift!")
	fmt.Println("someone visited")
	http.Error(w, "msg",404)
}

func homeHello(d http.ResponseWriter, b *http.Request)  {
	fmt.Fprintf(d, "hello,world!")
}

