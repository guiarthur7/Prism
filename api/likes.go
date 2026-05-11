package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type likeResponse struct {
	Liked bool `json:"liked"`
	Count int  `json:"count"`
}

func GetLikeStatusHandler(w http.ResponseWriter, r *http.Request) {
	postId := r.URL.Query().Get("postId")
	if postId == "" {
		http.Error(w, "postId manquant", http.StatusBadRequest)
		return
	}
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM "Like" WHERE postId = ?`, postId).Scan(&count)
	liked := false
	if cookie, err := r.Cookie("session_id"); err == nil {
		if username, exists := sessionUsers[cookie.Value]; exists {
			var userId int
			if DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId) == nil {
				var existingId int
				if DB.QueryRow(`SELECT id FROM "Like" WHERE userId = ? AND postId = ?`, userId, postId).Scan(&existingId) == nil {
					liked = true
				}
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(likeResponse{Liked: liked, Count: count})
}

func ToggleLikeHandler(w http.ResponseWriter, r *http.Request) {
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
	postId := r.URL.Query().Get("postId")
	if postId == "" {
		http.Error(w, "postId manquant", http.StatusBadRequest)
		return
	}
	var userId int
	if err = DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId); err != nil {
		http.Error(w, "Utilisateur introuvable", http.StatusUnauthorized)
		return
	}
	var existingId int
	liked := false
	if err = DB.QueryRow(`SELECT id FROM "Like" WHERE userId = ? AND postId = ?`, userId, postId).Scan(&existingId); err == nil {
		DB.Exec(`DELETE FROM "Like" WHERE id = ?`, existingId)
	} else {
		date := time.Now().Format("2006-01-02 15:04:05")
		DB.Exec(`INSERT INTO "Like" (userId, postId, dateAjout) VALUES (?, ?, ?)`, userId, postId, date)
		liked = true
	}
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM "Like" WHERE postId = ?`, postId).Scan(&count)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(likeResponse{Liked: liked, Count: count})
}
