package routes

import (
	"nifservice/api/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, nifController *controllers.NIFController) {
	api := r.Group("/api/nif")
	{
		api.GET("/validate", nifController.ValidateNIF)
		api.POST("/add-list", nifController.AddNIFList)
	}
}
