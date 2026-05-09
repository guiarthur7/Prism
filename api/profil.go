package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type statsDataProfil struct {
	Username  string `json:"username"`
	Email     string `json:"email"`
	Pdp       string `json:"pdp"`
	NbPost    int    `json:"nbPost"`
	NbComment int    `json:"nbComment"`
	NbLike    int    `json:"nbLike"`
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

	var userId int
	var pdp *string
	err = DB.QueryRow("SELECT id, email, pdp FROM Users WHERE username = ?", username).Scan(&userId, &data.Email, &pdp)
	if err != nil {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}
	data.Username = username
	if pdp != nil {
		data.Pdp = *pdp
	}

	DB.QueryRow("SELECT COUNT(*) FROM Post WHERE auteurId = ?", userId).Scan(&data.NbPost)
	DB.QueryRow("SELECT COUNT(*) FROM Commentaire WHERE auteurId = ?", userId).Scan(&data.NbComment)
	DB.QueryRow(`SELECT COUNT(*) FROM "Like" WHERE userId = ?`, userId).Scan(&data.NbLike)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func UpdateProfilHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}

	sessionID := cookie.Value
	currentUsername, exists := sessionUsers[sessionID]
	if !exists {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}

	newUsername := strings.TrimSpace(r.FormValue("username"))
	newEmail := strings.TrimSpace(r.FormValue("email"))

	if newUsername == "" || newEmail == "" {
		http.Error(w, "Champs requis manquants", http.StatusBadRequest)
		return
	}

	if newUsername != currentUsername {
		var count int
		DB.QueryRow("SELECT COUNT(*) FROM Users WHERE username = ?", newUsername).Scan(&count)
		if count > 0 {
			http.Error(w, "Ce pseudo est déjà utilisé", http.StatusConflict)
			return
		}
	}

	var currentEmail string
	DB.QueryRow("SELECT email FROM Users WHERE username = ?", currentUsername).Scan(&currentEmail)
	if newEmail != currentEmail {
		var count int
		DB.QueryRow("SELECT COUNT(*) FROM Users WHERE email = ?", newEmail).Scan(&count)
		if count > 0 {
			http.Error(w, "Cette adresse e-mail est déjà utilisée", http.StatusConflict)
			return
		}
	}

	_, err = DB.Exec("UPDATE Users SET username = ?, email = ? WHERE username = ?", newUsername, newEmail, currentUsername)
	if err != nil {
		http.Error(w, "Erreur lors de la mise à jour", http.StatusInternalServerError)
		return
	}

	if newUsername != currentUsername {
		sessionUsers[sessionID] = newUsername
		delete(sessions, currentUsername)
		sessions[newUsername] = sessionID
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"username": newUsername, "email": newEmail})
}

func UploadAvatarHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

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

	r.ParseMultipartForm(5 << 20)
	file, header, err := r.FormFile("avatar")
	if err != nil {
		http.Error(w, "Fichier invalide", http.StatusBadRequest)
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	ext := ".jpg"
	if contentType == "image/png" {
		ext = ".png"
	} else if contentType != "image/jpeg" {
		http.Error(w, "Format non supporté (PNG/JPG uniquement)", http.StatusBadRequest)
		return
	}

	avatarDir := "../web/public/assets/images/avatars"
	os.MkdirAll(avatarDir, 0755)

	filename := username + ext
	filePath := filepath.Join(avatarDir, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	avatarURL := "/assets/images/avatars/" + filename
	DB.Exec("UPDATE Users SET pdp = ? WHERE username = ?", avatarURL, username)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"pdp": avatarURL})
}

func DeleteProfilHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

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
		http.Error(w, "Erreur lors de la suppression", http.StatusInternalServerError)
		return
	}

	delete(sessionUsers, sessionID)
	delete(sessions, username)

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		MaxAge: -1,
		Path:   "/",
	})

	w.WriteHeader(http.StatusOK)
}
