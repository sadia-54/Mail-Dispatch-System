package publisher

import (
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func StartPublisher(appName string) {

	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"mail_dispatch_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	for i := 1; i <= 5; i++ {

		message := fmt.Sprintf(
			"%s - Mail Request #%d",
			appName,
			i,
		)

		err = ch.Publish(
			"",
			q.Name,
			false,
			false,
			amqp.Publishing{
				ContentType:  "text/plain",
				Body:         []byte(message),
				DeliveryMode: amqp.Persistent,
			},
		)

		if err != nil {
			log.Fatal(err)
		}

		log.Printf("[%s] Sent: %s", appName, message)

		time.Sleep(1500 * time.Millisecond)
	}

	log.Printf("[%s] Finished publishing", appName)
}
