package controllers

import (
	"net/http"

	"hc-api-user-service/services"
	"hc-commons/project_model"

	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"
)

var projectService services.ProjectService

func InitKafkaProducer() {
	writer := &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092"),
		Topic:    "project.create",
		Balancer: &kafka.LeastBytes{},
	}
	projectService = services.NewKafkaProjectService(writer)
}

func CreateProject(c *gin.Context) {
	var event project_model.ProjectCreateEvent
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := projectService.CreateProject(event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send to Kafka"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "Project creation requested"})
}
