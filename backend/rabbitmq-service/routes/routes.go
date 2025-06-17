package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"rabbitmqservice/api/services"
)

func SetupRoutes(r *gin.Engine, rabbitService *services.RabbitMQService) {
	api := r.Group("/api/rabbitmq")
	{
		// Endpoint to publish a message to RabbitMQ
		api.POST("/publish", func(c *gin.Context) {
			var msg struct {
				Message string `json:"message"`
			}
			if err := c.ShouldBindJSON(&msg); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
				return
			}
			err := rabbitService.Publish([]byte(msg.Message))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to publish message"})
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "Message published"})
		})
	}
}
