package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var baseTemplates *template.Template

func main() {
	var err error
	baseTemplates, err = template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Erreur chargement templates:", err)
	}

	http.HandleFunc("/", serveFile)
	fmt.Println("Serveur web démarré sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func serveFile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	filePath := filepath.Join("public", filepath.Clean(path))

	if !strings.HasSuffix(path, ".html") {
		http.ServeFile(w, r, filePath)
		return
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	t, err := template.Must(baseTemplates.Clone()).Parse(string(content))
	if err != nil {
		log.Println("Template error pour", path, ":", err)
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(w, nil); err != nil {
		log.Println("Execute error:", err)
	}
}
