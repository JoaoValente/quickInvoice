package services

import (
	"context"
	"time"

	"backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type InvoiceService struct {
	Collection *mongo.Collection
}

func (s *InvoiceService) GetAllInvoices() ([]models.Invoice, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := s.Collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var invoices []models.Invoice
	if err := cursor.All(ctx, &invoices); err != nil {
		return nil, err
	}
	return invoices, nil
}

func (s *InvoiceService) AddInvoice(item models.Invoice) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.Collection.InsertOne(ctx, item)
	return err
}

import (
    "context"
    "time"

    "backend/models"

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

// ...existing InvoiceService struct and methods...

func (s *InvoiceService) GetInvoiceByID(id string) (*models.Invoice, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    objID, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        return nil, err
    }

    var invoice models.Invoice
    err = s.Collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&invoice)
    if err != nil {
        return nil, err
    }
    return &invoice, nil
}

func (s *InvoiceService) DeleteInvoiceByID(id string) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    objID, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        return err
    }

    _, err = s.Collection.DeleteOne(ctx, bson.M{"_id": objID})
    return err
}

func (s *InvoiceService) UpdateInvoiceByID(id string, updatedInvoice models.Invoice) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    objID, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        return err
    }

    _, err = s.Collection.UpdateOne(
        ctx,
        bson.M{"_id": objID},
        bson.M{"$set": updatedInvoice},
    )
    return err
}

package services

import (
    "bytes"
    "io"
    "mime/multipart"
    "net/http"
)

type InvoiceService struct {
    // ... your fields (e.g., Mongo collection) ...
}

func (s *InvoiceService) UploadInvoice(file io.Reader, filename string) ([]byte, int, error) {
    // Send to AI microservice
    aiURL := "http://localhost:5000/ocr" // or use os.Getenv("AI_MICROSERVICE_URL")

    body := &bytes.Buffer{}
    writer := multipart.NewWriter(body)
    part, err := writer.CreateFormFile("file", filename)
    if err != nil {
        return nil, 0, err
    }
    _, err = io.Copy(part, file)
    if err != nil {
        return nil, 0, err
    }
    writer.Close()

    req, err := http.NewRequest("POST", aiURL, body)
    if err != nil {
        return nil, 0, err
    }
    req.Header.Set("Content-Type", writer.FormDataContentType())

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return nil, 0, err
    }
    defer resp.Body.Close()

    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, resp.StatusCode, err
    }

    return respBody, resp.StatusCode, nil
}
