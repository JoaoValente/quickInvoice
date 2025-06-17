package routes

import (
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/users")
	{
		api.GET("/", func(c *gin.Context) {
			// TODO: Fetch all users
			c.JSON(200, gin.H{"users": []string{}})
		})
		api.POST("/", func(c *gin.Context) {
			// TODO: Add a new user
			c.JSON(201, gin.H{"message": "User created"})
		})
		api.GET("/:id", func(c *gin.Context) {
			// TODO: Get user by ID
			c.JSON(200, gin.H{"user": c.Param("id")})
		})
		api.PUT("/:id", func(c *gin.Context) {
			// TODO: Update user by ID
			c.JSON(200, gin.H{"message": "User updated"})
		})
		api.DELETE("/:id", func(c *gin.Context) {
			// TODO: Delete user by ID
			c.JSON(200, gin.H{"message": "User deleted"})
		})
	}
}
