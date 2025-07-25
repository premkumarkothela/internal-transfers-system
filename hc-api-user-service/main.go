package main

import (
	"hc-api-user-service/routes"
	"hc-utilities/config"
	redisutils "hc-utilities/redis"
	"log"

	"hc-api-user-service/controllers"
	utils "hc-utilities/errorUtil"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	config.InitDB()
	// Init Redis (from shared utility)
	redisutils.InitRateLimitRedis()
	//redisutils.InitOtpRedis
	utils.LoadMessagesToCache(config.DB)

	// Initialize Kafka producer for project creation
	controllers.InitKafkaProducer()
	r := gin.Default()
	//  Add CORS middleware

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
	// Register routes
	routes.RegisterUserRoutes(r)

	r.Run(":8000")
}
