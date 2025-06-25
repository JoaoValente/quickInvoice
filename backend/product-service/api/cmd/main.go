package main

import (
	"product-service/api/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// ...initialize MongoDB and ProductService as needed...
	var productService services.ProductService
	productService.ConsumeProductList() // Start consuming product lists from RabbitMQ

	r := gin.Default()
	r.Use(cors.Default())
	r.GET("/api/products", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Product service running"})
	})
	r.Run(":8082")
}
