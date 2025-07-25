package main

import (
	//"hc-email-worker/config"
	"hc-email-worker/email"
	"hc-utilities/mq"
	"log"

	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(" Error loading .env file")
	}
}
func main() {
	// ✅ This initializes the RabbitMQ singleton safely
	mq.GetRabbitMQInstance() // No need to assign to err

	// ✅ Create subscriber and start listening
	subscriber := mq.NewEventSubscriber()
	err := subscriber.Subscribe("otp_queue", email.SendOtpEmail)
	// ⬇️ Consume queue and send OTP via email
	if err != nil {
		log.Fatalf(" Failed to subscribe to queue: %v", err)
	}

	log.Println(" Email Worker started and listening to queue...")

	select {} // Block forever
}
