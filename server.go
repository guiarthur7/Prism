package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"

	_ "github.com/glebarez/go-sqlite"
	"github.com/joho/godotenv"
)

var DB *sql.DB
var sessions = make(map[string]string)
var sessionUsers = make(map[string]string)

type PageData struct {
	NbUser int
	NbLike int
	NbPost int
}

func InitDB() {
	var err error
	dbstring := "./database.db"

	DB, err = sql.Open("sqlite", dbstring)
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

func renderPage(w http.ResponseWriter, page string) {
	tmpl, err := template.ParseFiles("public/"+page, "templates/footer.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("public/index.html", "templates/footer.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}

	data := PageData{
		NbUser: 0,
		NbLike: 0,
		NbPost: 0,
	}

	err = DB.QueryRow("SELECT COUNT(*) FROM Users").Scan(&data.NbUser)
	if err != nil {
		return
	}

	err = DB.QueryRow("SELECT COUNT(*) FROM Post").Scan(&data.NbPost)
	if err != nil {
		return
	}

	err = DB.QueryRow("SELECT COUNT(*) FROM Like").Scan(&data.NbLike)
	if err != nil {
		return
	}

	tmpl.Execute(w, data)
}

func main() {
	godotenv.Load()
	InitDB()

	http.Handle("/assets/", http.FileServer(http.Dir("public")))

	http.HandleFunc("/", IndexHandler)

	http.HandleFunc("/login.html", func(w http.ResponseWriter, r *http.Request) {
		renderPage(w, "login.html")
	})
	http.HandleFunc("/register.html", func(w http.ResponseWriter, r *http.Request) {
		renderPage(w, "register.html")
	})
	http.HandleFunc("/about.html", func(w http.ResponseWriter, r *http.Request) {
		renderPage(w, "about.html")
	})
	http.HandleFunc("/forum.html", func(w http.ResponseWriter, r *http.Request) {
		renderPage(w, "forum.html")
	})
	http.HandleFunc("/cgu.html", func(w http.ResponseWriter, r *http.Request) {
		renderPage(w, "cgu.html")
	})

	http.HandleFunc("/register", RegisterHandler)
	http.HandleFunc("/login", LoginHandler)
	http.HandleFunc("/forum", ForumHandler)
	http.HandleFunc("/home", HomeHandler)

	http.HandleFunc("/forgot-password.html", ForgotPasswordPageHandler)
	http.HandleFunc("/forgot-password", ForgotPasswordHandler)
	http.HandleFunc("/reset-password.html", ResetPasswordPageHandler)
	http.HandleFunc("/reset-password", ResetPasswordHandler)

	fmt.Println("Serveur démarré sur http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
