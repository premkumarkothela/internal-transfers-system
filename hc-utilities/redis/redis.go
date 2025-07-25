package redisutils

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

var Client *redis.Client
var Ctx = context.Background()

func InitRateLimitRedis() {

	Client = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // use env in future
		DB:       0,
	})
	ctx := context.Background()
	if _, err := Client.Ping(ctx).Result(); err != nil {
		log.Fatalf(" Redis connection failed: %v", err)
	}

	log.Println(" Redis rate limiter connected")
}
