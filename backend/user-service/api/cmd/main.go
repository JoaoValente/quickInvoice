package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(cors.Default())
	r.GET("/api/users", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "User service running"})
	})
	r.Run(":8083")
}
