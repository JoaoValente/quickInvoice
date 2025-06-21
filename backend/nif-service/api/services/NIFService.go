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

func NewNIFService(collection *mongo.Collection) *NIFService {
	return &NIFService{Collection: collection}
}

// Add this method
func (s *NIFService) ValidateNIF(nif models.NIFEntry) (bool, error) {
	// Example: check if NIF has 9 digits
	if len(nif.NIF) == 9 {
		return true, nil
	}
	return false, nil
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
