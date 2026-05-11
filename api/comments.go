package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type commentData struct {
	Id       int    `json:"id"`
	Contenu  string `json:"contenu"`
	Username string `json:"username"`
	Pdp      string `json:"pdp"`
	Date     string `json:"date"`
}

func GetCommentsHandler(w http.ResponseWriter, r *http.Request) {
	postId := r.URL.Query().Get("postId")
	if postId == "" {
		http.Error(w, "postId manquant", http.StatusBadRequest)
		return
	}
	rows, err := DB.Query(`
		SELECT c.id, c.contenu, u.username, COALESCE(u.pdp,''), c.datePublication
		FROM Commentaire c
		JOIN Users u ON c.auteurId = u.id
		WHERE c.postId = ?
		ORDER BY c.datePublication ASC`, postId)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	comments := []commentData{}
	for rows.Next() {
		var c commentData
		if err := rows.Scan(&c.Id, &c.Contenu, &c.Username, &c.Pdp, &c.Date); err != nil {
			continue
		}
		comments = append(comments, c)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	username, exists := sessionUsers[cookie.Value]
	if !exists {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}
	var body struct {
		PostId  int    `json:"postId"`
		Contenu string `json:"contenu"`
	}
	if err = json.NewDecoder(r.Body).Decode(&body); err != nil || body.Contenu == "" || body.PostId == 0 {
		http.Error(w, "Corps invalide", http.StatusBadRequest)
		return
	}
	var userId int
	if err = DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId); err != nil {
		http.Error(w, "Utilisateur introuvable", http.StatusUnauthorized)
		return
	}
	date := time.Now().Format("2006-01-02 15:04:05")
	if _, err = DB.Exec("INSERT INTO Commentaire (contenu, auteurId, postId, datePublication) VALUES (?, ?, ?, ?)",
		body.Contenu, userId, body.PostId, date); err != nil {
		http.Error(w, "Erreur insertion", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
