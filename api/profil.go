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

type userPostItem struct {
	Id         int    `json:"id"`
	Titre      string `json:"titre"`
	Date       string `json:"date"`
	NbLikes    int    `json:"nbLikes"`
	NbComments int    `json:"nbComments"`
	NbVues     int    `json:"nbVues"`
}

type userCommentItem struct {
	Id        int    `json:"id"`
	Contenu   string `json:"contenu"`
	Date      string `json:"date"`
	PostId    int    `json:"postId"`
	PostTitre string `json:"postTitre"`
}

type userLikeItem struct {
	Id         int    `json:"id"`
	Titre      string `json:"titre"`
	Username   string `json:"username"`
	Date       string `json:"date"`
	NbLikes    int    `json:"nbLikes"`
	NbComments int    `json:"nbComments"`
}

func getUserId(r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, false
	}
	username, exists := sessionUsers[cookie.Value]
	if !exists {
		return 0, false
	}
	var userId int
	if err = DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId); err != nil {
		return 0, false
	}
	return userId, true
}

func GetUserPostsHandler(w http.ResponseWriter, r *http.Request) {
	var userId int
	var ok bool

	username := r.URL.Query().Get("username")
	if username != "" {
		err := DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId)
		if err != nil {
			http.Error(w, "Utilisateur introuvable", http.StatusNotFound)
			return
		}
		ok = true
	} else {
		userId, ok = getUserId(r)
	}

	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}

	rows, err := DB.Query(`
		SELECT p.id, p.titre, p.datePublication,
			(SELECT COUNT(*) FROM "Like" l WHERE l.postId = p.id),
			(SELECT COUNT(*) FROM Commentaire c WHERE c.postId = p.id),
			COALESCE(p.nbVues, 0)
		FROM Post p
		WHERE p.auteurId = ?
		ORDER BY p.datePublication DESC`, userId)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	items := []userPostItem{}
	for rows.Next() {
		var p userPostItem
		if rows.Scan(&p.Id, &p.Titre, &p.Date, &p.NbLikes, &p.NbComments, &p.NbVues) == nil {
			items = append(items, p)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func GetUserCommentsHandler(w http.ResponseWriter, r *http.Request) {
	var userId int
	var ok bool

	username := r.URL.Query().Get("username")
	if username != "" {
		err := DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId)
		if err != nil {
			http.Error(w, "Utilisateur introuvable", http.StatusNotFound)
			return
		}
		ok = true
	} else {
		userId, ok = getUserId(r)
	}

	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}

	rows, err := DB.Query(`
		SELECT c.id, c.contenu, c.datePublication, c.postId, p.titre
		FROM Commentaire c
		JOIN Post p ON c.postId = p.id
		WHERE c.auteurId = ?
		ORDER BY c.datePublication DESC`, userId)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	items := []userCommentItem{}
	for rows.Next() {
		var c userCommentItem
		if rows.Scan(&c.Id, &c.Contenu, &c.Date, &c.PostId, &c.PostTitre) == nil {
			items = append(items, c)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func GetUserLikesHandler(w http.ResponseWriter, r *http.Request) {
	var userId int
	var ok bool

	username := r.URL.Query().Get("username")
	if username != "" {
		err := DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId)
		if err != nil {
			http.Error(w, "Utilisateur introuvable", http.StatusNotFound)
			return
		}
		ok = true
	} else {
		userId, ok = getUserId(r)
	}

	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}

	rows, err := DB.Query(`
		SELECT p.id, p.titre, u.username, p.datePublication,
			(SELECT COUNT(*) FROM "Like" l WHERE l.postId = p.id),
			(SELECT COUNT(*) FROM Commentaire c WHERE c.postId = p.id)
		FROM "Like" lk
		JOIN Post p ON lk.postId = p.id
		JOIN Users u ON p.auteurId = u.id
		WHERE lk.userId = ?
		ORDER BY lk.dateAjout DESC`, userId)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	items := []userLikeItem{}
	for rows.Next() {
		var l userLikeItem
		if rows.Scan(&l.Id, &l.Titre, &l.Username, &l.Date, &l.NbLikes, &l.NbComments) == nil {
			items = append(items, l)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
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

	var userId int
	if err = DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId); err != nil {
		http.Error(w, "Utilisateur introuvable", http.StatusNotFound)
		return
	}

	// Likes posés par l'utilisateur
	DB.Exec(`DELETE FROM "Like" WHERE userId = ?`, userId)
	// Commentaires écrits par l'utilisateur
	DB.Exec(`DELETE FROM Commentaire WHERE auteurId = ?`, userId)
	// Likes et commentaires sur ses posts
	DB.Exec(`DELETE FROM "Like" WHERE postId IN (SELECT id FROM Post WHERE auteurId = ?)`, userId)
	DB.Exec(`DELETE FROM Commentaire WHERE postId IN (SELECT id FROM Post WHERE auteurId = ?)`, userId)
	// Ses posts
	DB.Exec(`DELETE FROM Post WHERE auteurId = ?`, userId)

	_, err = DB.Exec("DELETE FROM Users WHERE id = ?", userId)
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
