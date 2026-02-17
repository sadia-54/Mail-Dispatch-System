package main

import (
	"flag"
	"log"

	"github.com/sadia-54/mail-dispatch-system/consumer/broker"
	"github.com/sadia-54/mail-dispatch-system/consumer/worker"
)

func main() {
	// Define a command line flag
	workerName := flag.String("worker", "one", "Which worker to start (one or two)")
	flag.Parse()

	if *workerName == "one" {
		log.Println("Starting Worker One...")
		broker.StartConsumer(worker.WorkerOneHandler)
	} else if *workerName == "two" {
		log.Println("Starting Worker Two...")
		broker.StartConsumer(worker.WorkerTwoHandler)
	} else {
		log.Fatalf("Unknown worker: %s. Please choose 'one' or 'two'.", *workerName)
	}
}
