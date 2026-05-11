package main

import (
	"database/sql"
	"log"
	"os"
	"strings"
)

var DB *sql.DB
var sessions = make(map[string]string)
var sessionUsers = make(map[string]string)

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
		nbComments INTEGER DEFAULT 0,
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

	DB.Exec(`ALTER TABLE Post ADD COLUMN nbLikes INTEGER DEFAULT 0`)
	DB.Exec(`ALTER TABLE Post ADD COLUMN nbComments INTEGER DEFAULT 0`)
	DB.Exec(`ALTER TABLE Post ADD COLUMN nbVues INTEGER DEFAULT 0`)
	DB.Exec(`ALTER TABLE Post ADD COLUMN media VARCHAR(255)`)

	if err := os.MkdirAll("../web/public/assets/uploads", 0755); err != nil {
		log.Println("Avertissement : impossible de créer le dossier uploads :", err)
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
