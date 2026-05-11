package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const uploadDir = "../web/public/assets/uploads/"
const maxUploadSize = 100 << 20 // 100 MB

var allowedExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	".mp4": true, ".webm": true, ".mov": true,
}

func saveUploadedFile(r *http.Request, field string) (string, error) {
	file, header, err := r.FormFile(field)
	if err == http.ErrMissingFile {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("erreur lecture fichier")
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExts[ext] {
		return "", fmt.Errorf("format non autorisé (JPG, PNG, GIF, WEBP, MP4, WEBM, MOV uniquement)")
	}
	if header.Size > maxUploadSize {
		return "", fmt.Errorf("fichier trop volumineux (max 100 Mo)")
	}

	b := make([]byte, 12)
	rand.Read(b)
	filename := hex.EncodeToString(b) + ext

	dst, err := os.Create(uploadDir + filename)
	if err != nil {
		return "", fmt.Errorf("erreur création fichier")
	}
	defer dst.Close()

	if _, err = io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("erreur écriture fichier")
	}
	return "/assets/uploads/" + filename, nil
}

type commentData struct {
	Id       int    `json:"id"`
	Contenu  string `json:"contenu"`
	Username string `json:"username"`
	Pdp      string `json:"pdp"`
	Date     string `json:"date"`
}

type likeResponse struct {
	Liked bool `json:"liked"`
	Count int  `json:"count"`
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

type postStats struct {
	Titre   string
	Contenu string
	IdUser  int
	Date    string
	Media   string
}

type postCard struct {
	Id         int    `json:"id"`
	Titre      string `json:"titre"`
	Contenu    string `json:"content"`
	Username   string `json:"username"`
	Pdp        string `json:"pdp"`
	Date       string `json:"date"`
	NbLikes    int    `json:"nbLikes"`
	NbComments int    `json:"nbComments"`
	NbVues     int    `json:"nbVues"`
	Media      string `json:"media"`
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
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

	mediaPath, err := saveUploadedFile(r, "media")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	data.Media = mediaPath

	_, err = DB.Exec("INSERT INTO Post (titre, contenu, auteurId, datePublication, media) VALUES (?, ?, ?, ?, ?)",
		data.Titre, data.Contenu, data.IdUser, data.Date, data.Media)

	if err != nil {
		fmt.Println("ERREUR SQL DÉTAILLÉE :", err)
		http.Error(w, "Erreur lors de la sauvegarde", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func getAllPostHandler(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT p.id, p.titre, p.contenu, u.username, COALESCE(u.pdp,''), p.datePublication,
			(SELECT COUNT(*) FROM "Like" l WHERE l.postId = p.id),
			(SELECT COUNT(*) FROM Commentaire c WHERE c.postId = p.id),
			COALESCE(p.nbVues, 0),
			COALESCE(p.media,'')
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
		if err := rows.Scan(&p.Id, &p.Titre, &p.Contenu, &p.Username, &p.Pdp, &p.Date, &p.NbLikes, &p.NbComments, &p.NbVues, &p.Media); err != nil {
			fmt.Println("Erreur Scan:", err)
			continue
		}
		posts = append(posts, p)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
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
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id manquant", http.StatusBadRequest)
		return
	}
	var userId int
	if err = DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId); err != nil {
		http.Error(w, "Utilisateur introuvable", http.StatusUnauthorized)
		return
	}
	var auteurId int
	if err = DB.QueryRow("SELECT auteurId FROM Post WHERE id = ?", id).Scan(&auteurId); err != nil {
		http.Error(w, "Post introuvable", http.StatusNotFound)
		return
	}
	if auteurId != userId {
		http.Error(w, "Non autorisé", http.StatusForbidden)
		return
	}
	DB.Exec(`DELETE FROM "Like" WHERE postId = ?`, id)
	DB.Exec("DELETE FROM Commentaire WHERE postId = ?", id)
	if _, err = DB.Exec("DELETE FROM Post WHERE id = ?", id); err != nil {
		http.Error(w, "Erreur suppression", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func UpdatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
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
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id manquant", http.StatusBadRequest)
		return
	}
	var userId int
	if err = DB.QueryRow("SELECT id FROM Users WHERE username = ?", username).Scan(&userId); err != nil {
		http.Error(w, "Utilisateur introuvable", http.StatusUnauthorized)
		return
	}
	var auteurId int
	if err = DB.QueryRow("SELECT auteurId FROM Post WHERE id = ?", id).Scan(&auteurId); err != nil {
		http.Error(w, "Post introuvable", http.StatusNotFound)
		return
	}
	if auteurId != userId {
		http.Error(w, "Non autorisé", http.StatusForbidden)
		return
	}
	if err = r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "Erreur formulaire", http.StatusBadRequest)
		return
	}
	titre := r.FormValue("titre")
	contenu := r.FormValue("contenu")
	if titre == "" {
		http.Error(w, "Titre manquant", http.StatusBadRequest)
		return
	}
	mediaPath, err := saveUploadedFile(r, "media")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if mediaPath != "" {
		_, err = DB.Exec("UPDATE Post SET titre = ?, contenu = ?, media = ? WHERE id = ?", titre, contenu, mediaPath, id)
	} else {
		_, err = DB.Exec("UPDATE Post SET titre = ?, contenu = ? WHERE id = ?", titre, contenu, id)
	}
	if err != nil {
		http.Error(w, "Erreur mise à jour", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func getPostByIdHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id manquant", http.StatusBadRequest)
		return
	}

	_, err := DB.Exec(`UPDATE Post SET nbVues = COALESCE(nbVues, 0) + 1 WHERE id = ?`, id)
	if err != nil {
		fmt.Println("Erreur update vues:", err)
	}

	query := `
		SELECT p.id, p.titre, p.contenu, u.username, COALESCE(u.pdp,''), p.datePublication,
			(SELECT COUNT(*) FROM "Like" l WHERE l.postId = p.id),
			(SELECT COUNT(*) FROM Commentaire c WHERE c.postId = p.id),
			COALESCE(p.nbVues, 0),
			COALESCE(p.media,'')
		FROM Post p
		JOIN Users u ON p.auteurId = u.id
		WHERE p.id = ?`

	var p postCard
	err = DB.QueryRow(query, id).Scan(&p.Id, &p.Titre, &p.Contenu, &p.Username, &p.Pdp, &p.Date, &p.NbLikes, &p.NbComments, &p.NbVues, &p.Media)
	if err != nil {
		http.Error(w, "Post introuvable", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}
