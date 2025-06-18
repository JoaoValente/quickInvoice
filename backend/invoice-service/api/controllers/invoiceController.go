package controllers

import (
	"net/http"

	"invoice-service/api/models"
	"invoice-service/api/services"

	"github.com/gin-gonic/gin"
)

type InvoiceController struct {
	invoiceService services.InvoiceService
}

func NewController(is services.InvoiceService) *InvoiceController {
	return &InvoiceController{invoiceService: is}
}

func (c *InvoiceController) GetAllInvoices(ctx *gin.Context) {
	items, err := c.invoiceService.GetAllInvoices()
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
	c.invoiceService.AddInvoice(item)
	ctx.JSON(http.StatusCreated, item)
}

// Get invoice by ID
func (ic *InvoiceController) GetInvoiceByID(c *gin.Context) {
	id := c.Param("id")
	invoice, err := ic.invoiceService.GetInvoiceByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invoice not found"})
		return
	}
	c.JSON(http.StatusOK, invoice)
}

// Delete invoice by ID
func (ic *InvoiceController) DeleteInvoiceByID(c *gin.Context) {
	id := c.Param("id")
	err := ic.invoiceService.DeleteInvoiceByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete invoice"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Invoice deleted"})
}

// Update invoice by ID
func (ic *InvoiceController) UpdateInvoiceByID(c *gin.Context) {
	id := c.Param("id")
	var updatedInvoice models.Invoice
	if err := c.ShouldBindJSON(&updatedInvoice); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := ic.invoiceService.UpdateInvoiceByID(id, updatedInvoice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update invoice"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Invoice updated"})
}

func (ic *InvoiceController) UploadInvoice(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file is received"})
		return
	}
	defer file.Close()

	if len(header.Filename) < 5 || header.Filename[len(header.Filename)-5:] != ".HEIC" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only .HEIC files are allowed"})
		return
	}

	respBody, status, err := ic.invoiceService.UploadInvoice(file, header.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process invoice: " + err.Error()})
		return
	}

	c.Data(status, "application/json", respBody)
}
