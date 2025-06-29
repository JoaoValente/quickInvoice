package main

import (
	"log"
	"net/http"
	"time"

	"invoice-service/api/controllers"
	"invoice-service/api/db"
	"invoice-service/api/routes"
	"invoice-service/api/services"

	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/cors"
)

func main() {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		AllowOriginFunc: func(origin string) bool {
			return origin == "http://localhost:4200"
		},
		MaxAge: 12 * time.Hour,
	}))

	client, ctx, cancel, err := db.ConnectMongo()
	if err != nil {
		log.Fatalf("MongoDB connection error: %v", err)
	}
	defer cancel()
	defer client.Disconnect(ctx)

	collection := client.Database("invoices").Collection("invoices")
	service := services.NewInvoiceService(collection)
	controller := controllers.NewInvoiceController(service)

	// Setup routes
	routes.SetupRoutes(r, controller)

	// Start the server
	log.Println("Starting server on :8081")
	if err := http.ListenAndServe(":8081", r); err != nil {
		log.Fatalf("Could not start server: %s\n", err)
	}
}
