package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/glebarez/go-sqlite"
	"github.com/joho/godotenv"
)

var DB *sql.DB
var sessions = make(map[string]string)
var sessionUsers = make(map[string]string)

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
