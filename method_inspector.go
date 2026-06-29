package main

import (
	"fmt"
	"net/http"
)

// This function now lives happily in its own file!
func methodInspectorHandler(w http.ResponseWriter, r *http.Request) {
	methodName := r.Method
	fmt.Fprintf(w, "You made a %s request.", methodName)
}
