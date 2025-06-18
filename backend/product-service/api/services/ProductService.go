import (
	"encoding/json"
	"product-service/api/rabbitmq"
	// ...other imports
)

func (s *ProductService) AddProduct(product Product) error {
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