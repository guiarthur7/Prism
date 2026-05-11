package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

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
	var media string
	DB.QueryRow("SELECT COALESCE(media,'') FROM Post WHERE id = ?", id).Scan(&media)

	DB.Exec(`DELETE FROM "Like" WHERE postId = ?`, id)
	DB.Exec("DELETE FROM Commentaire WHERE postId = ?", id)
	if _, err = DB.Exec("DELETE FROM Post WHERE id = ?", id); err != nil {
		http.Error(w, "Erreur suppression", http.StatusInternalServerError)
		return
	}
	if media != "" {
		os.Remove("../web/public" + media)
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
