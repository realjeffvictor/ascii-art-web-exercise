package main

import (
	"fmt"
	"net/http"
)

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not allowed", http.StatusMethodNotAllowed)
		return
	}
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/x-www-form-urlencoded" {
		http.Error(w, "Unsupported Media Type: Must send form data", http.StatusUnsupportedMediaType)
		return
	}
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Bad Request: Failed to parse form", http.StatusBadRequest)
		return
	}
	username := r.FormValue("username")
	if username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}
	language := r.FormValue("language")
	if language == "" {
		http.Error(w, "language is required", http.StatusBadRequest)
		return

	}
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "Hello %s, you are coding in %s!", username, language)
}