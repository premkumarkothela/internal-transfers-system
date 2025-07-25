package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ .env file not loaded, relying on system env")
	}
}

func GetRabbitURL() string {
	return os.Getenv("RABBITMQ_URL") // ex: amqp://guest:guest@localhost:5672/
}
