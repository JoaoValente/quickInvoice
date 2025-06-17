package services

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQService struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
	Queue   amqp.Queue
}

func NewRabbitMQService(queueName string) (*RabbitMQService, error) {
	url := "amqp://guest:guest@localhost:5672/" //os.Getenv("RABBITMQ_URL")

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	q, err := ch.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return nil, err
	}
	return &RabbitMQService{Conn: conn, Channel: ch, Queue: q}, nil
}

func (r *RabbitMQService) Publish(body []byte) error {
	return r.Channel.Publish(
		"",           // exchange
		r.Queue.Name, // routing key
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
}

func (r *RabbitMQService) Close() {
	r.Channel.Close()
	r.Conn.Close()
}
