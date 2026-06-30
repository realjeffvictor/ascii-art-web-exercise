package main

import (
	"fmt"
	"net/http"
)

func main() {
	mainMux := http.NewServeMux()
	// Go automatically finds methodInspectorHandler because it's in the same package!
	mainMux.HandleFunc("/method-inspector", methodInspectorHandler)

	mainMux.HandleFunc("/echo", echoHandler)
	mainMux.HandleFunc("/headers", headerDetectiveHandler)
	mainMux.HandleFunc("/form", formHandler)
	mainMux.HandleFunc("/status", statusHandler)

	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/v1/ping", pingHandler)
	apiMux.HandleFunc("/v1/greet", greetHandler)

	mainMux.Handle("/api/", http.StripPrefix("/api", apiMux))

	fmt.Println("Server starting on http://localhost:8080...")
	http.ListenAndServe(":8080", mainMux)
}