package services

import (
	"hc-commons/project_model"
	"time"

	"github.com/google/uuid"
)

type ProjectRepository interface {
	SaveProject(project *project_model.Project) error
}

type ProjectService struct {
	repo ProjectRepository
}

func NewProjectService(repo ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) HandleProjectCreateEvent(event project_model.ProjectCreateEvent) error {
	project := &project_model.Project{
		ID:          uuid.NewString(),
		Name:        event.Name,
		Description: event.Description,
		CreatedBy:   event.CreatedBy, // Add this field to the event struct if not present
		IsDeleted:   false,
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}
	return s.repo.SaveProject(project)
}
