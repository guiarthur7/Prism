package main

import (
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	identifier := r.FormValue("identifier")
	password := r.FormValue("password")

	var dbPassword, username string
	err := DB.QueryRow(`SELECT password, username FROM Users WHERE username = ?`, identifier).Scan(&dbPassword, &username)
	if err != nil {
		err = DB.QueryRow(`SELECT password, username FROM Users WHERE email = ?`, identifier).Scan(&dbPassword, &username)
		if err != nil {
			http.Error(w, "Identifiants incorrects", http.StatusUnauthorized)
			return
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(password))
	if err != nil {
		http.Error(w, "Identifiants incorrects", http.StatusUnauthorized)
		return
	}

	sessionID := generateSessionID()
	sessions[username] = sessionID
	sessionUsers[sessionID] = username

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   3600 * 3,
		HttpOnly: true,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		sessionID := cookie.Value
		if username, exists := sessionUsers[sessionID]; exists {
			delete(sessions, username)
			delete(sessionUsers, sessionID)
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
