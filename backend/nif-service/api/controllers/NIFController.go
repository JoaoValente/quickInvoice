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
	if nif == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "NIF is required"})
		return
	}
	valid, err := ctrl.Service.ValidateNIF(nif)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"nif": nif, "valid": valid})
}

func (ctrl *NIFController) AddNIFList(c *gin.Context) {
	var nifs []services.NIFEntry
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
