package services

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type NIFEntry struct {
	NIF  string `json:"nif" bson:"nif"`
	Name string `json:"name" bson:"name"`
}

type NIFService struct {
	Collection *mongo.Collection
}

func NewNIFService(collection *mongo.Collection) *NIFService {
	return &NIFService{Collection: collection}
}

func (s *NIFService) ValidateNIF(nif string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, err := s.Collection.CountDocuments(ctx, bson.M{"nif": nif})
	return err == nil && count > 0
}

func (s *NIFService) AddNIFList(nifs []NIFEntry) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var docs []interface{}
	for _, entry := range nifs {
		docs = append(docs, entry)
	}
	_, err := s.Collection.InsertMany(ctx, docs)
	return err
}
