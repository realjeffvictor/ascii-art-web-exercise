package main

import (
	"net/http"
	"fmt"
)

func headerDetectiveHandler(w http.ResponseWriter, r *http.Request) {
	Token := r.Header.Get("X-Custom-Token")
	if Token == "" {
		http.Error(w, "X-Custom-Token header is missing", http.StatusBadRequest)
		return
	}
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "Content-Type not provided"
	}
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "Token received: %s\nContent-Type: %s", Token, contentType)

}