package routes

import (
	"backend/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	invoiceController := controllers.InvoiceController{}

	api := r.Group("/api")
	{
		api.POST("/invoices/upload", invoiceController.UploadInvoice)    // Upload an invoice
		api.GET("/invoices", invoiceController.GetAllInvoices)           // Fetch all invoices
		api.POST("/invoices", invoiceController.AddInvoice)              // Add a new invoice (manual entry)
		api.PUT("/invoices/:id", invoiceController.UpdateInvoiceByID)    // Delete an invoice by ID
		api.DELETE("/invoices/:id", invoiceController.DeleteInvoiceByID) // Delete an invoice by ID
		api.GET("/invoices/:id", invoiceController.GetInvoiceByID)       // Fetch a single invoice by ID
	}
}
