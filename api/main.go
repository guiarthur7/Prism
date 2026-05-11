package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/glebarez/go-sqlite"
	"github.com/joho/godotenv"
)

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := os.Getenv("BASE_URL")
		if origin == "" {
			origin = "http://localhost:8080"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS, DELETE")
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
	http.HandleFunc("/create-post", CreatePostHandler)
	http.HandleFunc("/get-posts", getAllPostHandler)
	http.HandleFunc("/get-post", getPostByIdHandler)
	http.HandleFunc("/get-user", getUserByUsernameHandler)
	http.HandleFunc("/api/delete-post", DeletePostHandler)
	http.HandleFunc("/api/update-post", UpdatePostHandler)
	http.HandleFunc("/api/comments", GetCommentsHandler)
	http.HandleFunc("/api/comment", AddCommentHandler)
	http.HandleFunc("/api/like-status", GetLikeStatusHandler)
	http.HandleFunc("/api/toggle-like", ToggleLikeHandler)
	http.HandleFunc("/api/delete-profil", DeleteProfilHandler)
	http.HandleFunc("/api/update-profil", UpdateProfilHandler)
	http.HandleFunc("/api/upload-avatar", UploadAvatarHandler)
	http.HandleFunc("/api/reseau", ReseauHandler)
	http.HandleFunc("/api/stats", statsHandler)
	http.HandleFunc("/api/profil", statsProfilHandler)
	http.HandleFunc("/api/profil/posts", GetUserPostsHandler)
	http.HandleFunc("/api/profil/comments", GetUserCommentsHandler)
	http.HandleFunc("/api/profil/likes", GetUserLikesHandler)
	http.HandleFunc("/api/config", configHandler)

	fmt.Println("API démarrée sur http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", cors(http.DefaultServeMux)))
}
