package main
import "fmt"

func main() {
	http.HandleFunc("/method-inspector", methodInspectorHandler)

	fmt.Println("Sever starting on http://localhost:8080...")
	http.ListenAndServe(":8080", nil)
}