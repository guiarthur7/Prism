package main

import (
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Username string
	Password string
	Email    string
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	user := User{
		Username: r.FormValue("username"),
		Password: r.FormValue("password"),
		Email:    r.FormValue("email"),
	}

	var existingUsername string
	err := DB.QueryRow("SELECT username FROM Users WHERE username = ?", user.Username).Scan(&existingUsername)
	if err == nil {
		http.Error(w, "Ce nom d'utilisateur est déjà pris", http.StatusBadRequest)
		return
	}

	var existingEmail string
	err = DB.QueryRow("SELECT email FROM Users WHERE email = ?", user.Email).Scan(&existingEmail)
	if err == nil {
		http.Error(w, "Cet email est déjà pris", http.StatusBadRequest)
		return
	}

	if err := PasswordCNIL(user.Password, user.Email, user.Username); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Erreur lors du cryptage", http.StatusInternalServerError)
		return
	}

	_, err = DB.Exec(`INSERT INTO Users(email, username, password) VALUES (?, ?, ?)`, user.Email, user.Username, string(hashedPassword))
	if err != nil {
		http.Error(w, "Erreur lors de l'inscription", http.StatusInternalServerError)
		return
	}

	sessionID := generateSessionID()
	sessions[user.Username] = sessionID
	sessionUsers[sessionID] = user.Username

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   3600 * 24,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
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

	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"username": username})
}
