import (
	"encoding/json"
	"nif-service/api/rabbitmq"
	// ...other imports
)

func (s *NIFService) AddNIF(nif NIFEntry) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.Collection.InsertOne(ctx, nif)
	if err != nil {
		return err
	}

	// Publish event to RabbitMQ
	conn, ch, err := rabbitmq.ConnectRabbitMQ()
	if err == nil {
		defer conn.Close()
		defer ch.Close()
		eventBody, _ := json.Marshal(nif)
		_ = rabbitmq.PublishEvent(ch, "", "nif.added", eventBody)
	}

	return nil
}