package controllers

import (
	"net/http"

	"nifservice/api/models"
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
	nifStr := c.Query("nif")
	if nifStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "NIF is required"})
		return
	}
	nif := models.NIFEntry{NIF: nifStr}
	valid, err := ctrl.Service.ValidateNIF(nif)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"nif": nifStr, "valid": valid})
}

func (ctrl *NIFController) AddNIFList(c *gin.Context) {
	var nifs []models.NIFEntry
	if err := c.ShouldBindJSON(&nifs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	if err := ctrl.Service.AddNIFList(nifs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add NIFs"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "NIFs added", "count": len(nifs)})
}
