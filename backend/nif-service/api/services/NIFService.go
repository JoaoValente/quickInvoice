package services

import (
	"context"
	"nifservice/api/models"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	// ...other imports
)

type NIFService struct {
	Collection *mongo.Collection
}

// Add this method
func (s *NIFService) ValidateNIF(nif models.NIFEntry) bool {
	// Implement your validation logic here
	return len(nif.NIF) == 9 // Example: check if NIF has 9 digits
}

// Add this method
func (s *NIFService) AddNIFList(nifs []models.NIFEntry) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var docs []interface{}
	for _, entry := range nifs {
		docs = append(docs, entry)
	}
	_, err := s.Collection.InsertMany(ctx, docs)
	return err
}
