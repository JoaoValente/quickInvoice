package main

import (
	"log"
	"os"

	"nifservice/api/controllers"
	"nifservice/api/db"
	"nifservice/api/routes"
	"nifservice/api/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	client, ctx, cancel, err := db.ConnectMongo()
	if err != nil {
		log.Fatalf("MongoDB connection error: %v", err)
	}
	defer cancel()
	defer client.Disconnect(ctx)

	collection := client.Database("nifs").Collection("nifs")
	service := services.NewNIFService(collection)
	service.ConsumeNIFList() // Start consuming NIF lists from RabbitMQ

	controller := controllers.NewNIFController(service)

	r := gin.Default()
	r.Use(cors.Default())
	routes.SetupRoutes(r, controller)
	port := os.Getenv("PORT")
	r.Run(":" + port)
}
