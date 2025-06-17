package controllers

import (
	"net/http"

	"nifservice/api/services"

	"github.com/gin-gonic/gin"
)

type NIFController struct {
	Service *services.NIFService
}

func NewNIFController(service *services.NIFService) *NIFController {
	return &NIFController{Service: service}
}

func (ctrl *NIFController) ValidateNIF(c *gin.Context) {
	nif := c.Query("nif")
	valid := ctrl.Service.ValidateNIF(nif)
	c.JSON(http.StatusOK, gin.H{"nif": nif, "valid": valid})
}

func (ctrl *NIFController) AddNIFList(c *gin.Context) {
	var nifs []services.NIFEntry
	if err := c.ShouldBindJSON(&nifs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	ctrl.Service.AddNIFList(nifs)
	c.JSON(http.StatusOK, gin.H{"status": "NIFs added", "count": len(nifs)})
}
