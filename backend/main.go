package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"your-module-name/controllers"
	"your-module-name/routes"
)

func main() {
	r := mux.NewRouter()

	// Setup routes
	routes.SetupRoutes(r)

	// Start the server
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Could not start server: %s\n", err)
	}