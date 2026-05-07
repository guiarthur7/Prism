package main

import (
	"fmt"
	"net/http"
	"time"
)

type postStats struct {
	Titre   string
	Contenu string
	IdUser  int
	Date    time.Time
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("--- REQUÊTE REÇUE ---")
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Erreur lors de l'analyse du formulaire", http.StatusBadRequest)
		return
	}

	var data postStats
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}

	sessionID := cookie.Value
	username, exists := sessionUsers[sessionID]
	if !exists {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}

	var userId int
	err = DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId)
	if err != nil {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}

	data.Titre = r.FormValue("title")
	data.Contenu = r.FormValue("content")
	data.IdUser = userId
	data.Date = time.Now()

	_, err = DB.Exec("INSERT INTO Post (titre, contenu, auteurId, datePublication) VALUES (?, ?, ?, ?)",
		data.Titre, data.Contenu, data.IdUser, data.Date)

	if err != nil {
		fmt.Println("ERREUR SQL DÉTAILLÉE :", err)
		http.Error(w, fmt.Sprintf("Erreur lors de la sauvegarde: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
