package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/mux", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello mux")
	})

	r.HandleFunc("/books/{title}/page/{page}", func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		title := vars["title"]
		page := vars["page"]
		fmt.Fprintf(w, "The %s page is %s", title, page)
	})

	http.ListenAndServe(":8080", r)
}
