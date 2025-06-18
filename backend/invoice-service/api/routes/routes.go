package routes

import (
	"invoice-service/api/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	invoiceController := controllers.InvoiceController{}

	api := r.Group("/api/invoices")
	{
		api.POST("/upload", invoiceController.UploadInvoice)    // Upload an invoice
		api.PUT("/:id", invoiceController.UpdateInvoiceByID)    // Delete an invoice by ID
		api.DELETE("/:id", invoiceController.DeleteInvoiceByID) // Delete an invoice by ID
		api.GET("/:id", invoiceController.GetInvoiceByID)       // Fetch a single invoice by ID
		api.GET("/", invoiceController.GetAllInvoices)          // Fetch all invoices
		api.POST("/", invoiceController.AddInvoice)             // Add a new invoice (manual entry)
	}
}
