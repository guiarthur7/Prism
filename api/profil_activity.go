package main

import (
	"encoding/json"
	"net/http"
)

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
