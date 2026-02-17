package broker

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type HandlerFunc func(msg amqp.Delivery) error

func StartConsumer(handler HandlerFunc) {

	// Connect to RabbitMQ
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	// Create channel
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}
	defer ch.Close()

	// Declare queue
	q, err := ch.QueueDeclare(
		"mail_dispatch_queue",
		true,  // durable
		false, // auto delete
		false, // exclusive
		false, // no wait
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	// Fair dispatch 
	err = ch.Qos(
		1,   
		0,
		false,
	)
	if err != nil {
		log.Fatalf("Failed to set QoS: %v", err)
	}

	// Consume messages
	msgs, err := ch.Consume(
		q.Name,
		"",
		false, // manual ACK
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	log.Println("Waiting for messages...")

	// Process messages
	for msg := range msgs {

		err := handler(msg)

		if err != nil {
			log.Printf("Handler error: %v", err)

			// NACK and requeue
			msg.Nack(false, true)
			continue
		}

		msg.Ack(false)
		log.Println("Message acknowledged")
	}
}
