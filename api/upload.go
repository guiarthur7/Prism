package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const uploadDir = "../web/public/assets/uploads/"
const maxUploadSize = 100 << 20 // 100 MB

var allowedExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	".mp4": true, ".webm": true, ".mov": true,
}

func saveUploadedFile(r *http.Request, field string) (string, error) {
	file, header, err := r.FormFile(field)
	if err == http.ErrMissingFile {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("erreur lecture fichier")
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExts[ext] {
		return "", fmt.Errorf("format non autorisé (JPG, PNG, GIF, WEBP, MP4, WEBM, MOV uniquement)")
	}
	if header.Size > maxUploadSize {
		return "", fmt.Errorf("fichier trop volumineux (max 100 Mo)")
	}

	b := make([]byte, 12)
	rand.Read(b)
	filename := hex.EncodeToString(b) + ext

	dst, err := os.Create(uploadDir + filename)
	if err != nil {
		return "", fmt.Errorf("erreur création fichier")
	}
	defer dst.Close()

	if _, err = io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("erreur écriture fichier")
	}
	return "/assets/uploads/" + filename, nil
}
