package services

import (
	"context"
	"encoding/json"
	"log"
	"product-service/api/models"
	"product-service/api/rabbitmq"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type ProductService struct {
	Collection *mongo.Collection
}

func (s *ProductService) AddProduct(product models.Product) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.Collection.InsertOne(ctx, product)
	if err != nil {
		return err
	}

	// Publish event to RabbitMQ
	conn, ch, err := rabbitmq.ConnectRabbitMQ()
	if err == nil {
		defer conn.Close()
		defer ch.Close()
		eventBody, _ := json.Marshal(product)
		_ = rabbitmq.PublishEvent(ch, "", "product.added", eventBody)
	}

	return nil
}

// --- ADDED: Consume Product list from RabbitMQ ---

func (s *ProductService) ConsumeProductList() {
	conn, ch, err := rabbitmq.ConnectRabbitMQ()
	if err != nil {
		log.Printf("Failed to connect to RabbitMQ: %v", err)
		return
	}
	defer conn.Close()
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"product_list_queue", true, false, false, false, nil,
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
			var products []models.Product
			if err := json.Unmarshal(d.Body, &products); err != nil {
				log.Printf("Error decoding product list: %v", err)
				continue
			}
			log.Printf("Received product list: %+v", products)
			// You can add logic to store products in DB if needed
		}
	}()
}
