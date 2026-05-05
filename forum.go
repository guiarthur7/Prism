package main

import (
	"html/template"
	"net/http"
)

type ForumData struct {
	IsLoggedIn bool
	Username   string
}

func ForumHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("public/forum.html", "templates/footer.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}

	data := ForumData{}
	cookie, err := r.Cookie("session_id")
	if err == nil {
		if username, ok := sessionUsers[cookie.Value]; ok {
			data.IsLoggedIn = true
			data.Username = username
		}
	}

	tmpl.Execute(w, data)
}
