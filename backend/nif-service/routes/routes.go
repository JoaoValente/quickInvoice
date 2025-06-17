package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/nif")
	{}

		api.POST("/add-list", func(c *gin.Context) {
			var nifs []struct {
				NIF  string `json:"nif"`
				Name string `json:"name"`
			}
			if err := c.ShouldBindJSON(&nifs); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
				return
			}
			// TODO: Save the list of NIFs and names to the database or in-memory store
			c.JSON(http.StatusOK, gin.H{"status": "NIFs added", "count": len(nifs)})
		})
	}
}
