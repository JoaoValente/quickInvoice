package controllers

import (
	"net/http"

	"backend/models"
	"backend/services"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	service services.Service
}

func NewController(service services.Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) GetItems(ctx *gin.Context) {
	items, err := c.service.FetchItems()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, items)

}

func (c *Controller) CreateItem(ctx *gin.Context) {
	var item models.Item
	if err := ctx.ShouldBindJSON(&item); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.service.AddItem(item)
	ctx.JSON(http.StatusCreated, item)
}
