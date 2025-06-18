import (
	"encoding/json"
	"invoice-service/api/rabbitmq"
	// ...other imports
)

func (s *InvoiceService) AddInvoice(item models.Invoice) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.Collection.InsertOne(ctx, item)
	if err != nil {
		return err
	}

	// Publish event to RabbitMQ
	conn, ch, err := rabbitmq.ConnectRabbitMQ()
	if err == nil {
		defer conn.Close()
		defer ch.Close()
		eventBody, _ := json.Marshal(item)
		_ = rabbitmq.PublishEvent(ch, "", "invoice.created", eventBody)
	}

	return nil
}

// func ConsumeEvents(ch *amqp.Channel, queue string, handler func([]byte)) error {
//     msgs, err := ch.Consume(
//         queue, "", true, false, false, false, nil,
//     )
//     if err != nil {
//         return err
//     }
//     go func() {
//         for d := range msgs {
//             handler(d.Body)
//         }
//     }()
//     return nil
// }