package main

import (
	"encoding/json"
	"net/http"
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
