package main

import

func methodInspectorHandler(w http.ResponseWriter, r *http.Request) {
	methodName := r.method

	fmt.Fprintf(w, "You made a %s request", methodName)
}