package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Go automatically finds methodInspectorHandler because it's in the same package!
	http.HandleFunc("/method-inspector", methodInspectorHandler)

	http.HandleFunc("/echo", echoHandler)
	http.HandleFunc("/headers", headerDetectiveHandler)
	http.HandleFunc("/form", formHandler)
	http.HandleFunc("/status", statusHandler)


	fmt.Println("Server starting on http://localhost:8080...")
	http.ListenAndServe(":8080", nil)
}
