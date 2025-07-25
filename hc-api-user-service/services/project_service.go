package services

import (
	"context"
	"encoding/json"
	"hc-commons/project_model"

	"github.com/segmentio/kafka-go"
)

// ProjectService defines the interface for project-related operations
// (Dependency Inversion Principle)
type ProjectService interface {
	CreateProject(event project_model.ProjectCreateEvent) error
}

// kafkaProjectService is a concrete implementation using Kafka
// (Single Responsibility Principle)
type kafkaProjectService struct {
	writer *kafka.Writer
}

// NewKafkaProjectService constructs a new ProjectService
func NewKafkaProjectService(writer *kafka.Writer) ProjectService {
	return &kafkaProjectService{writer: writer}
}

// CreateProject produces a project creation event to Kafka
type projectCreateEventAlias = project_model.ProjectCreateEvent

func (s *kafkaProjectService) CreateProject(event projectCreateEventAlias) error {
	msg, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return s.writer.WriteMessages(context.Background(), kafka.Message{Value: msg})
}
