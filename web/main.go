package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	fmt.Println("Serveur web démarré sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
