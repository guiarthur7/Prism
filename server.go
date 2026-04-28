package main

import (
	"net/http"
)

func main() {
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("public/assets"))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "public/index.html")
	})
	http.HandleFunc("/about.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "public/about.html")
	})

	http.ListenAndServe(":8080", nil)
}
