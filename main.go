package main

import (
	"course-registration/handlers"
	"log"
	"net/http"
)

func main() {
	// Serve static files from the "static" directory
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	
	// Serve the index.html file on the root path
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Prevent serving the index page for missing specific routes
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "./static/index.html")
	})

	// API routes
	http.HandleFunc("/api/courses", handlers.GetCoursesHandler)
	http.HandleFunc("/api/register", handlers.RegisterHandler)
	http.HandleFunc("/api/registrations", handlers.GetRegistrationsHandler)

	port := ":8080"
	log.Printf("Server rapidly starting on http://localhost%s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server failed:", err)
	}
}
