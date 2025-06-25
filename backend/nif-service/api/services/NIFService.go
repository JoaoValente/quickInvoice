package services

import (
	"context"
	"encoding/json"
	"log"
	"nifservice/api/models"
	"nifservice/api/rabbitmq"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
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

// --- ADDED: Consume NIF list from RabbitMQ ---

func (s *NIFService) ConsumeNIFList() {
	conn, ch, err := rabbitmq.ConnectRabbitMQ()
	if err != nil {
		log.Printf("Failed to connect to RabbitMQ: %v", err)
		return
	}
	defer conn.Close()
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"nif_list_queue", true, false, false, false, nil,
	)
	if err != nil {
		log.Printf("Failed to declare queue: %v", err)
		return
	}

	msgs, err := ch.Consume(
		q.Name, "", true, false, false, false, nil,
	)
	if err != nil {
		log.Printf("Failed to register consumer: %v", err)
		return
	}

	go func() {
		for d := range msgs {
			var nifs []models.NIFEntry
			if err := json.Unmarshal(d.Body, &nifs); err != nil {
				log.Printf("Error decoding NIF list: %v", err)
				continue
			}
			log.Printf("Received NIF list: %+v", nifs)
			_ = s.AddNIFList(nifs)
		}
	}()
}
