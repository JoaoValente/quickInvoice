package controllers

import (
	"net/http"

	"backend/models"
	"backend/services"

	"github.com/gin-gonic/gin"
)

type InvoiceController struct {
	service services.InvoiceService
}

func NewController(service services.InvoiceService) *InvoiceController {
	return &InvoiceController{service: service}
}

func (c *InvoiceController) GetAllInvoices(ctx *gin.Context) {
	items, err := c.service.GetAllInvoices()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, items)

}

func (c *InvoiceController) AddInvoice(ctx *gin.Context) {
	var item models.Invoice
	if err := ctx.ShouldBindJSON(&item); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.service.AddInvoice(item)
	ctx.JSON(http.StatusCreated, item)
}
