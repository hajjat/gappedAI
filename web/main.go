package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	webDir := os.Getenv("WEB_DIR")
	if webDir == "" {
		webDir = "."
	}

	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	log.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
