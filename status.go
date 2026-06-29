package main

import (
	"fmt"
	"strconv"
	"net/http"
)

func statusHandler(w http.ResponseWriter, r *http.Request) {
	codeStr := r.URL.Query().Get("code")
	if codeStr == ""{
		http.Error(w, "code parameter is required", http.StatusBadRequest)
		return
	}
	code, err := strconv.Atoi(codeStr)
	if err != nil {
		http.Error(w, "Code must be a valid interger", http.StatusBadRequest)
		return
	}
	if code < 100 || code > 599 {
		http.Error(w, "code must be a valid HTTP status code (100-599)", http.StatusBadRequest)
		return
	}
	statusText := http.StatusText(code)
	if statusText == "" {
		statusText = "Unknown Status"
	}
	w.WriteHeader(code)

	fmt.Fprintf(w, "Responding with status %d %s", code, statusText)
} 