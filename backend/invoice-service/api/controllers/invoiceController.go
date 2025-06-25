package controllers

import (
	"net/http"

	"invoice-service/api/models"
	"invoice-service/api/services"

	"github.com/gin-gonic/gin"
)

type InvoiceController struct {
	Service *services.InvoiceService
}

func NewInvoiceController(service *services.InvoiceService) *InvoiceController {
	return &InvoiceController{Service: service}
}

func (c *InvoiceController) GetAllInvoices(ctx *gin.Context) {
	items, err := c.Service.GetAllInvoices()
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
	c.Service.AddInvoice(item)
	ctx.JSON(http.StatusCreated, item)
}

// Get invoice by ID
func (ic *InvoiceController) GetInvoiceByID(c *gin.Context) {
	id := c.Param("id")
	invoice, err := ic.Service.GetInvoiceByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invoice not found"})
		return
	}
	c.JSON(http.StatusOK, invoice)
}

// Delete invoice by ID
func (ic *InvoiceController) DeleteInvoiceByID(c *gin.Context) {
	id := c.Param("id")
	err := ic.Service.DeleteInvoiceByID(id)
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

	err := ic.Service.UpdateInvoiceByID(id, updatedInvoice)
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

	respBody, status, err := ic.Service.UploadInvoice(file, header.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process invoice: " + err.Error()})
		return
	}

	c.Data(status, "application/json", respBody)
}

// --- ADDED: Endpoints to publish NIF and Product lists ---

func (ic *InvoiceController) PublishNIFList(c *gin.Context) {
	var nifs []models.NIFEntry
	if err := c.ShouldBindJSON(&nifs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ic.Service.PublishNIFList(nifs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "NIF list published"})
}

func (ic *InvoiceController) PublishProductList(c *gin.Context) {
	var products []models.Product
	if err := c.ShouldBindJSON(&products); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ic.Service.PublishProductList(products); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Product list published"})
}
