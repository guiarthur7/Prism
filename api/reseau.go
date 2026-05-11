package main

import (
	"encoding/json"
	"net/http"
)

type userCard struct {
	Username  string `json:"username"`
	Pdp       string `json:"pdp"`
	NbPost    int    `json:"nbPost"`
	NbComment int    `json:"nbComment"`
	NbLike    int    `json:"nbLike"`
}

func ReseauHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := DB.Query("SELECT id, username, pdp FROM Users ORDER BY username ASC")
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []userCard{}
	for rows.Next() {
		var u userCard
		var id int
		var pdp *string
		if err := rows.Scan(&id, &u.Username, &pdp); err != nil {
			continue
		}
		if pdp != nil {
			u.Pdp = *pdp
		}
		DB.QueryRow("SELECT COUNT(*) FROM Post WHERE auteurId = ?", id).Scan(&u.NbPost)
		DB.QueryRow("SELECT COUNT(*) FROM Commentaire WHERE auteurId = ?", id).Scan(&u.NbComment)
		DB.QueryRow(`SELECT COUNT(*) FROM "Like" WHERE userId = ?`, id).Scan(&u.NbLike)
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func getUserByUsernameHandler(w http.ResponseWriter, r *http.Request) {
	var u userCard
	var id int
	u.Username = r.URL.Query().Get("username")
	if u.Username == "" {
		http.Error(w, "username manquant", http.StatusBadRequest)
		return
	}

	var pdp *string
	err := DB.QueryRow("SELECT pdp, id FROM Users WHERE username = ? ", u.Username).Scan(&pdp, &id)
	if err != nil {
		http.Error(w, "Utilisateur non trouvé", http.StatusNotFound)
		return
	}
	if pdp != nil {
		u.Pdp = *pdp
	}
	DB.QueryRow("SELECT COUNT(*) FROM Post WHERE auteurId = ?", id).Scan(&u.NbPost)
	DB.QueryRow("SELECT COUNT(*) FROM Commentaire WHERE auteurId = ?", id).Scan(&u.NbComment)
	DB.QueryRow(`SELECT COUNT(*) FROM "Like" WHERE userId = ?`, id).Scan(&u.NbLike)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

func getPostByHandler(w http.ResponseWriter, r *http.Request) {

}
