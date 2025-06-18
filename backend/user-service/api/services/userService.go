import (
	"encoding/json"
	"user-service/api/rabbitmq"
	// ...other imports
)

func (s *UserService) AddUser(user User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.Collection.InsertOne(ctx, user)
	if err != nil {
		return err
	}

	// Publish event to RabbitMQ
	conn, ch, err := rabbitmq.ConnectRabbitMQ()
	if err == nil {
		defer conn.Close()
		defer ch.Close()
		eventBody, _ := json.Marshal(user)
		_ = rabbitmq.PublishEvent(ch, "", "user.added", eventBody)
	}

	return nil
}