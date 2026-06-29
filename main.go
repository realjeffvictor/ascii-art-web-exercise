package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Go automatically finds methodInspectorHandler because it's in the same package!
	http.HandleFunc("/method-inspector", methodInspectorHandler)

	http.HandleFunc("/echo", echoHandler)
	
	fmt.Println("Server starting on http://localhost:8080...")
	http.ListenAndServe(":8080", nil)
}
