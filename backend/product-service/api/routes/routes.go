package routes

import (
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/products")
	{
		api.GET("/:id", func(c *gin.Context) {
			// TODO: Get product by ID
			c.JSON(200, gin.H{"product": c.Param("id")})
		})
		api.PUT("/:id", func(c *gin.Context) {
			// TODO: Update product by ID
			c.JSON(200, gin.H{"message": "Product updated"})
		})
		api.DELETE("/:id", func(c *gin.Context) {
			// TODO: Delete product by ID
			c.JSON(200, gin.H{"message": "Product deleted"})
		})
		api.GET("/", func(c *gin.Context) {
			// TODO: Fetch all products
			c.JSON(200, gin.H{"products": []string{}})
		})
		api.POST("/", func(c *gin.Context) {
			// TODO: Add a new product
			c.JSON(201, gin.H{"message": "Product created"})
		})
	}
}
