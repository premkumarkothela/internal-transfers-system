package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"hc-api-project-service/repository"
	"hc-api-project-service/services"
	"hc-commons/project_model"
	"hc-utilities/config"

	"github.com/segmentio/kafka-go"
)

func main() {
	// Initialize DB
	config.InitDB()
	// Auto-migrate Project struct
	config.DB.AutoMigrate(&project_model.Project{})

	repository.InjectConfig(config.DB)
	repo := repository.NewGormProjectRepository()
	service := services.NewProjectService(repo)

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		GroupID: "project-service-group",
		Topic:   "project.create",
	})
	defer reader.Close()

	fmt.Println("Project service consumer started. Listening for project.create events...")
	for {
		m, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Error reading message: %v", err)
			continue
		}
		var event project_model.ProjectCreateEvent
		if err := json.Unmarshal(m.Value, &event); err != nil {
			log.Printf("Error unmarshalling event: %v", err)
			continue
		}
		fmt.Printf("Received project creation event: %+v\n", event)
		if err := service.HandleProjectCreateEvent(event); err != nil {
			log.Printf("Error saving project to DB: %v", err)
		} else {
			fmt.Printf("Project saved to DB: %s\n", event.Name)
		}
	}
}
