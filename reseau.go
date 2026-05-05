package main

import (
	"html/template"
	"net/http"
)

func ReseauHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("public/forum.html", "templates/footer.html", "templates/header.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, nil)
}
