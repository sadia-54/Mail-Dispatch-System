package worker

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sadia-54/mail-dispatch-system/consumer/mailer"
)

func WorkerTwoHandler(msg amqp.Delivery) error {

	log.Printf("Worker2 processing: %s", msg.Body)

	time.Sleep(2 * time.Second)

	return mailer.SendMail(
		"test@example.com",
		"Mail Dispatch Event",
		string(msg.Body),
	)
}
