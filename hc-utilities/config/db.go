package config

import (
	"fmt"
	"log"
	"os"

	commonModels "hc-commons/user_model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"))

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	} else {
		fmt.Print("db connected succesfully")

	}
	db.AutoMigrate(&commonModels.User{})
	DB = db
	log.Println("Connected to Postgres successfully.")

}
