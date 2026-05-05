package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"
	"golang.org/x/crypto/bcrypt"
)

const (
	smtpHost    = "smtp.office365.com"
	smtpPort    = "587"
	smtpSender  = "prism@dyskolos.fr"
	tokenExpiry = time.Hour
)

type ForgotPasswordData struct {
	Sent    bool
	Error   string
	SiteKey string
}

type ResetPasswordData struct {
	Token   string
	Error   string
	Success bool
}

func generateResetToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type hCaptchaResp struct {
	Success bool `json:"success"`
}

func verifyCaptcha(response string) bool {
	secret := os.Getenv("HCAPTCHA_SECRET")
	if secret == "" {
		secret = "0x0000000000000000000000000000000000000000"
	}
	resp, err := http.PostForm("https://api.hcaptcha.com/siteverify", url.Values{
		"secret":   {secret},
		"response": {response},
	})
	if err != nil {
		log.Printf("Erreur vérification captcha: %v", err)
		return false
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result hCaptchaResp
	json.Unmarshal(body, &result)
	return result.Success
}

type loginAuth struct{ username, password string }

func (a *loginAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch string(fromServer) {
	case "Username:":
		return []byte(a.username), nil
	case "Password:":
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("challenge SMTP inattendu: %s", fromServer)
	}
}

func buildEmailHTML(username, resetLink string) string {
	logoURL := "https://cdn.dyskolos.fr/raw/QscL8w.png"
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="fr">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0"></head>
<body style="margin:0;padding:0;background-color:#0D1117;font-family:'Helvetica Neue',Arial,sans-serif;">
<table width="100%%" cellpadding="0" cellspacing="0" style="background-color:#0D1117;padding:48px 20px;">
  <tr><td align="center">
    <table width="480" cellpadding="0" cellspacing="0" style="max-width:480px;width:100%%;background-color:#161C2D;border-radius:20px;border:1px solid #252C40;">

      <tr><td align="center" style="padding:36px 40px 28px;">
        <img src="%s" alt="Prism" width="52" height="52" style="display:block;margin:0 auto 10px;">
        <p style="margin:0;font-size:40px;font-weight:normal;color:#ffffff;letter-spacing:-1px;line-height:1;">Prism<span style="color:#5380FF;">.</span></p>
        <table width="100%%" cellpadding="0" cellspacing="0" style="margin-top:14px;">
          <tr><td style="padding-bottom:6px;"><div style="height:3px;border-radius:2px;background-color:#5380FF;width:52%%;"></div></td></tr>
          <tr><td style="padding-bottom:6px;"><div style="height:3px;border-radius:2px;background-color:#8B5CF6;width:68%%;"></div></td></tr>
          <tr><td><div style="height:3px;border-radius:2px;background-color:#22D3EE;width:84%%;"></div></td></tr>
        </table>
      </td></tr>

      <tr><td style="padding:0 40px 36px;">
        <p style="margin:0 0 6px;font-size:11px;font-weight:600;letter-spacing:0.14em;text-transform:uppercase;color:#8491AF;">Réinitialisation du mot de passe</p>
        <p style="margin:0 0 16px;font-size:15px;color:#E2E8F0;line-height:1.6;">Bonjour <strong>%s</strong>,</p>
        <p style="margin:0 0 28px;font-size:14px;color:#8491AF;line-height:1.7;">Vous avez demandé la réinitialisation de votre mot de passe sur Prism. Cliquez sur le bouton ci-dessous pour en définir un nouveau.</p>

        <table cellpadding="0" cellspacing="0" style="margin-bottom:28px;">
          <tr><td align="center" style="background-color:#5380FF;border-radius:10px;">
            <a href="%s" style="display:inline-block;padding:14px 32px;color:#ffffff;font-size:14px;font-weight:600;letter-spacing:0.08em;text-decoration:none;">Réinitialiser mon mot de passe</a>
          </td></tr>
        </table>

        <p style="margin:0 0 8px;font-size:13px;color:#8491AF;line-height:1.6;">Ce lien est valable <span style="color:#E2E8F0;font-weight:600;">1 heure</span> et ne peut être utilisé qu'une seule fois.</p>
        <p style="margin:0;font-size:12px;color:#4A5568;line-height:1.6;">Si vous n'avez pas effectué cette demande, ignorez cet email.</p>
      </td></tr>

      <tr><td style="padding:20px 40px;border-top:1px solid #252C40;">
        <p style="margin:0;font-size:12px;color:#4A5568;text-align:center;">Prism. — Made with ♥ by the Prism team.</p>
      </td></tr>

    </table>
  </td></tr>
</table>
</body></html>`, logoURL, username, resetLink)
}

func sendResetEmail(to, username, token string) error {
	password := os.Getenv("SMTP_PASSWORD")
	if password == "" {
		return fmt.Errorf("SMTP_PASSWORD non défini dans les variables d'environnement")
	}
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	resetLink := fmt.Sprintf("%s/reset-password.html?token=%s", baseURL, token)
	htmlBody := buildEmailHTML(username, resetLink)

	subject := base64.StdEncoding.EncodeToString([]byte("Réinitialisation de votre mot de passe - Prism."))
	msg := []byte("From: Prism. <prism@dyskolos.fr>\r\n" +
		"To: " + to + "\r\n" +
		"Subject: =?UTF-8?B?" + subject + "?=\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=UTF-8\r\n" +
		"\r\n" +
		htmlBody)

	auth := &loginAuth{username: smtpSender, password: password}
	return smtp.SendMail(smtpHost+":"+smtpPort, auth, smtpSender, []string{to}, msg)
}

func ForgotPasswordPageHandler(w http.ResponseWriter, r *http.Request) {
	siteKey := os.Getenv("HCAPTCHA_SITE_KEY")
	if siteKey == "" {
		siteKey = "10000000-ffff-ffff-ffff-000000000001"
	}
	data := ForgotPasswordData{
		Sent:    r.URL.Query().Get("sent") == "true",
		Error:   r.URL.Query().Get("error"),
		SiteKey: siteKey,
	}
	tmpl, err := template.ParseFiles("public/forgot-password.html", "templates/footer.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func ForgotPasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/forgot-password.html", http.StatusSeeOther)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	captchaResponse := r.FormValue("h-captcha-response")

	if !verifyCaptcha(captchaResponse) {
		http.Redirect(w, r, "/forgot-password.html?error=captcha", http.StatusSeeOther)
		return
	}

	var userID int
	var username string
	err := DB.QueryRow("SELECT id, username FROM Users WHERE email = ?", email).Scan(&userID, &username)
	if err != nil {
		http.Redirect(w, r, "/forgot-password.html?sent=true", http.StatusSeeOther)
		return
	}

	token, err := generateResetToken()
	if err != nil {
		log.Printf("Erreur génération token: %v", err)
		http.Redirect(w, r, "/forgot-password.html?error=server", http.StatusSeeOther)
		return
	}

	expiresAt := time.Now().Add(tokenExpiry)
	_, err = DB.Exec(
		"INSERT INTO PasswordResetTokens (userId, token, expiresAt) VALUES (?, ?, ?)",
		userID, token, expiresAt,
	)
	if err != nil {
		log.Printf("Erreur insertion token DB: %v", err)
		http.Redirect(w, r, "/forgot-password.html?error=server", http.StatusSeeOther)
		return
	}

	if err := sendResetEmail(email, username, token); err != nil {
		log.Printf("Erreur envoi email: %v", err)
		http.Redirect(w, r, "/forgot-password.html?error=email", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/forgot-password.html?sent=true", http.StatusSeeOther)
}

func ResetPasswordPageHandler(w http.ResponseWriter, r *http.Request) {
	data := ResetPasswordData{
		Token:   r.URL.Query().Get("token"),
		Error:   r.URL.Query().Get("error"),
		Success: r.URL.Query().Get("success") == "true",
	}
	tmpl, err := template.ParseFiles("public/reset-password.html", "templates/footer.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func ResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/login.html", http.StatusSeeOther)
		return
	}

	token := r.FormValue("token")
	password := r.FormValue("password")
	confirm := r.FormValue("confirm")

	if password != confirm {
		http.Redirect(w, r, "/reset-password.html?token="+token+"&error=match", http.StatusSeeOther)
		return
	}

	var userID int
	var expiresAt time.Time
	var usedAt *time.Time
	err := DB.QueryRow(
		"SELECT userId, expiresAt, usedAt FROM PasswordResetTokens WHERE token = ?", token,
	).Scan(&userID, &expiresAt, &usedAt)
	if err != nil {
		http.Redirect(w, r, "/reset-password.html?token="+token+"&error=invalid", http.StatusSeeOther)
		return
	}
	if usedAt != nil {
		http.Redirect(w, r, "/reset-password.html?token="+token+"&error=used", http.StatusSeeOther)
		return
	}
	if time.Now().After(expiresAt) {
		http.Redirect(w, r, "/reset-password.html?token="+token+"&error=expired", http.StatusSeeOther)
		return
	}

	var username, email string
	err = DB.QueryRow("SELECT username, email FROM Users WHERE id = ?", userID).Scan(&username, &email)
	if err != nil {
		http.Redirect(w, r, "/reset-password.html?token="+token+"&error=server", http.StatusSeeOther)
		return
	}

	if err := PasswordCNIL(password, email, username); err != nil {
		http.Redirect(w, r, "/reset-password.html?token="+token+"&error=weak", http.StatusSeeOther)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Redirect(w, r, "/reset-password.html?token="+token+"&error=server", http.StatusSeeOther)
		return
	}

	_, err = DB.Exec("UPDATE Users SET password = ? WHERE id = ?", string(hash), userID)
	if err != nil {
		http.Redirect(w, r, "/reset-password.html?token="+token+"&error=server", http.StatusSeeOther)
		return
	}

	now := time.Now()
	DB.Exec("UPDATE PasswordResetTokens SET usedAt = ? WHERE token = ?", now, token)

	http.Redirect(w, r, "/reset-password.html?success=true", http.StatusSeeOther)
}
