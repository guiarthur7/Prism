package main

import (
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"strings"
	"unicode"
)

func checkMDP(password string) bool {
	return len(password) >= 12
}

type statsData struct {
	NbUser int `json:"nbUser"`
	NbPost int `json:"nbPost"`
	NbLike int `json:"nbLike"`
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	var data statsData
	DB.QueryRow("SELECT COUNT(*) FROM Users").Scan(&data.NbUser)
	DB.QueryRow("SELECT COUNT(*) FROM Post").Scan(&data.NbPost)
	DB.QueryRow(`SELECT COUNT(*) FROM "Like"`).Scan(&data.NbLike)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func checkDifficulte(password string) bool {
	var hasLower, hasUpper, hasDigit, hasSpecial bool

	for _, char := range password {
		switch {
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= '0' && char <= '9':
			hasDigit = true
		case !unicode.IsLetter(char) && !unicode.IsDigit(char):
			hasSpecial = true
		}
	}
	count := 0
	if hasLower {
		count++
	}
	if hasUpper {
		count++
	}
	if hasDigit {
		count++
	}
	if hasSpecial {
		count++
	}
	return count >= 3
}

func checkInfo(password, email, username string) bool {
	passwordLower := strings.ToLower(password)
	emailParts := strings.Split(email, "@")
	if len(emailParts) > 0 {
		emailName := strings.ToLower(emailParts[0])
		if len(emailName) >= 3 && strings.Contains(passwordLower, emailName) {
			return false
		}
	}
	usernameLower := strings.ToLower(username)
	if len(usernameLower) >= 3 && strings.Contains(passwordLower, usernameLower) {
		return false
	}
	return true
}

func checkSuite(password string) bool {
	passwordLower := strings.ToLower(password)

	for i := 0; i <= len(password)-4; i++ {
		if chiffreSuite(password[i : i+4]) {
			return false
		}
	}

	clavierSuite := []string{"azerty", "qwerty", "qsdfg", "wxcv"}
	for _, suite := range clavierSuite {
		if strings.Contains(passwordLower, suite) {
			return false
		}
	}
	return true
}

func generateSessionID() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 32)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

func chiffreSuite(s string) bool {
	if len(s) < 4 {
		return false
	}

	croissant := true
	for i := 1; i < len(s); i++ {
		if s[i] != s[i-1]+1 {
			croissant = false
			break
		}
	}

	decroissant := true
	for i := 1; i < len(s); i++ {
		if s[i] != s[i-1]-1 {
			decroissant = false
			break
		}
	}
	return croissant || decroissant
}

func checkRepetition(password string) bool {
	count := 1
	for i := 1; i < len(password); i++ {
		if password[i] == password[i-1] {
			count++
			if count >= 4 {
				return false
			}
		} else {
			count = 1
		}
	}
	return true
}

func checkCommun(password string) bool {
	passwordLower := strings.ToLower(password)

	commun := []string{
		"Motdepasse", "password", "compte", "teste", "jeux", "mdp",
	}
	for _, mots := range commun {
		if strings.Contains(passwordLower, mots) {
			return false
		}
	}
	return true
}

func PasswordCNIL(password, email, username string) error {
	if !checkMDP(password) {
		return errors.New("le mot de passe doit contenir au moins 12 caractères")
	}
	if !checkDifficulte(password) {
		return errors.New("le mot de passe doit contenir au moins 3 types de caractères (majuscules, minuscules, chiffres, caractères spéciaux)")
	}
	if !checkInfo(password, email, username) {
		return errors.New("le mot de passe ne doit pas contenir votre nom d'utilisateur ou votre email")
	}
	if !checkSuite(password) {
		return errors.New("le mot de passe ne doit pas contenir de séquences simples (123456, azerty, etc.)")
	}
	if !checkRepetition(password) {
		return errors.New("le mot de passe ne doit pas contenir plus de 3 caractères identiques consécutifs")
	}
	if !checkCommun(password) {
		return errors.New("le mot de passe ne doit pas contenir de mots courants (password, admin, etc.)")
	}
	return nil
}
