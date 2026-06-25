package main 

import(
"fmt"
"net/http"
)

func main()  {
	http.HandleFunc("/hello", textFunc)
	http.HandleFunc("/", formPage)

	http.ListenAndServe(":8080", nil)
}

func textFunc(w http.ResponseWriter, r *http.Request)  {
	if r.Method != http.MethodPost{
		http.Error(w, "method is not allowed", 405)
		return
	}

     text := r.FormValue("text")


	fmt.Fprintf(w, "hi valentine: %s\n",text)
}
	

func formPage(w http.ResponseWriter, r *http.Request) {
	html := `
	<html>
	<body>
		<form action="/hello" method="POST">
			<input type="text" name="text" placeholder="Enter txex" />
			<button type="submit">Send</button>
		</form>
	</body>
	</html>`

	fmt.Fprintln(w, html)
}
