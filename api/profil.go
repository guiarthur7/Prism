package main

import (
	"encoding/json"
	"net/http"
)

type statsDataProfil struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

func DeleteProfilHandler(w http.ResponseWriter, r *http.Request) {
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

	_, err = DB.Exec("DELETE FROM Users WHERE username = ?", username)
	if err != nil {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}
	delete(sessionUsers, sessionID)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Profil supprimé avec succès"))
}

func statsProfilHandler(w http.ResponseWriter, r *http.Request) {
	var data statsDataProfil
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

	err = DB.QueryRow("SELECT email FROM Users WHERE username = ?", username).Scan(&data.Email)
	if err != nil {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}
	data.Username = username

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
