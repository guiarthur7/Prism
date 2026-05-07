package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	_ "github.com/glebarez/go-sqlite"
	"github.com/joho/godotenv"
)

var DB *sql.DB
var sessions = make(map[string]string)
var sessionUsers = make(map[string]string)

type statsData struct {
	NbUser int `json:"nbUser"`
	NbPost int `json:"nbPost"`
	NbLike int `json:"nbLike"`
}

type statsDataProfil struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := os.Getenv("BASE_URL")
		if origin == "" {
			origin = "http://localhost:8080"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	var data statsData
	DB.QueryRow("SELECT COUNT(*) FROM Users").Scan(&data.NbUser)
	DB.QueryRow("SELECT COUNT(*) FROM Post").Scan(&data.NbPost)
	DB.QueryRow("SELECT COUNT(*) FROM Like").Scan(&data.NbLike)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func configHandler(w http.ResponseWriter, r *http.Request) {
	siteKey := os.Getenv("HCAPTCHA_SITE_KEY")
	if siteKey == "" {
		siteKey = "10000000-ffff-ffff-ffff-000000000001"
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"hcaptchaSiteKey": siteKey})
}

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "../database.db")
	if err != nil {
		log.Fatal(err)
	}

	creerTableUsers := `CREATE TABLE Users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email VARCHAR(255) NOT NULL,
		username VARCHAR(255) NOT NULL,
		password VARCHAR(255) NOT NULL,
		pdp VARCHAR(255)
	);`
	_, err = DB.Exec(creerTableUsers)
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		log.Fatal(err)
	}

	creerTablePost := `CREATE TABLE Post (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
    	titre VARCHAR(255),
    	contenu TEXT,
    	auteurId INTEGER NOT NULL,
    	datePublication DATETIME,
    	nbLikes INTEGER DEFAULT 0,
    	FOREIGN KEY (auteurId) REFERENCES Users(id)
	);`
	_, err = DB.Exec(creerTablePost)
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		log.Fatal(err)
	}

	creerTableLike := `CREATE TABLE Like (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		userId INTEGER NOT NULL,
		postId INTEGER NOT NULL,
		dateAjout DATETIME,
		FOREIGN KEY (userId) REFERENCES Users(id),
		FOREIGN KEY (postId) REFERENCES Post(id)
	);`
	_, err = DB.Exec(creerTableLike)
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		log.Fatal(err)
	}

	creerTableCommentaire := `CREATE TABLE Commentaire (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		contenu VARCHAR(255) NOT NULL,
		auteurId INTEGER NOT NULL,
		postId INTEGER NOT NULL,
		datePublication DATETIME,
		FOREIGN KEY (auteurId) REFERENCES Users(id),
		FOREIGN KEY (postId) REFERENCES Post(id)
	);`
	_, err = DB.Exec(creerTableCommentaire)
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		log.Fatal(err)
	}

	creerTableResetTokens := `CREATE TABLE PasswordResetTokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		userId INTEGER NOT NULL,
		token VARCHAR(64) NOT NULL UNIQUE,
		expiresAt DATETIME NOT NULL,
		usedAt DATETIME,
		FOREIGN KEY (userId) REFERENCES Users(id)
	);`
	_, err = DB.Exec(creerTableResetTokens)
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		log.Fatal(err)
	}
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

func main() {
	godotenv.Load("../.env")
	InitDB()

	http.HandleFunc("/register", RegisterHandler)
	http.HandleFunc("/login", LoginHandler)
	http.HandleFunc("/logout", LogoutHandler)
	http.HandleFunc("/home", HomeHandler)
	http.HandleFunc("/forgot-password", ForgotPasswordHandler)
	http.HandleFunc("/reset-password", ResetPasswordHandler)
	http.HandleFunc("/api/delete-profil", DeleteProfilHandler)
	http.HandleFunc("/api/stats", statsHandler)
	http.HandleFunc("/api/profil", statsProfilHandler)
	http.HandleFunc("/api/config", configHandler)

	fmt.Println("API démarrée sur http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", cors(http.DefaultServeMux)))
}
