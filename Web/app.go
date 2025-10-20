package main

import (
	"log"
	"net/http"
	"os"
)

func app(w http.ResponseWriter, r *http.Request) {
	// Read the HTML file
	htmlContent, err := os.ReadFile("app.html")
	if err != nil {
		http.Error(w, "Could not read HTML file", http.StatusInternalServerError)
		log.Printf("Error reading app.html: %v", err)
		return
	}

	// Set the content type to HTML
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Write the HTML content
	w.Write(htmlContent)
}
func main() {
	router := http.NewServeMux()
	router.HandleFunc("/", app)

	log.Println("Starting server on port 2000...")
	err := http.ListenAndServe(":2000", router)
	if err != nil {
		panic(err)
	}

}
