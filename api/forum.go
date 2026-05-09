package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type postStats struct {
	Titre   string
	Contenu string
	IdUser  int
	Date    string
}

type postCard struct {
	Titre      string `json:"titre"`
	Contenu    string `json:"content"`
	Username   string `json:"username"`
	Date       string `json:"date"`
	NbLikes    int    `json:"nbLikes"`
	NbComments int    `json:"nbComments"`
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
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

	date := time.Now().Format("2006-01-02 15:04:05")

	var userId int
	err = DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId)
	if err != nil {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}

	data.Titre = r.FormValue("title")
	data.Contenu = r.FormValue("content")
	data.IdUser = userId
	data.Date = date

	_, err = DB.Exec("INSERT INTO Post (titre, contenu, auteurId, datePublication) VALUES (?, ?, ?, ?)",
		data.Titre, data.Contenu, data.IdUser, data.Date)

	if err != nil {
		fmt.Println("ERREUR SQL DÉTAILLÉE :", err)
		http.Error(w, "Erreur lors de la sauvegarde", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func getAllPostHandler(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT p.titre, p.contenu, u.username, p.datePublication,
			(SELECT COUNT(*) FROM "Like" l WHERE l.postId = p.id),
			(SELECT COUNT(*) FROM Commentaire c WHERE c.postId = p.id)
		FROM Post p
		JOIN Users u ON p.auteurId = u.id
		ORDER BY p.datePublication DESC`

	rows, err := DB.Query(query)
	if err != nil {
		fmt.Println("Erreur Query:", err)
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := []postCard{}
	for rows.Next() {
		var p postCard

		if err := rows.Scan(&p.Titre, &p.Contenu, &p.Username, &p.Date, &p.NbLikes, &p.NbComments); err != nil {
			fmt.Println("Erreur Scan:", err)
			continue
		}

		posts = append(posts, p)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}
