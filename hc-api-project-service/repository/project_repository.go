package repository

import (
	"hc-commons/project_model"

	"gorm.io/gorm"
)

// ProjectRepository defines the abstraction for project persistence
// (Supports Liskov Substitution Principle)
type ProjectRepository interface {
	SaveProject(project *project_model.Project) error
}

// GormProjectRepository is a concrete implementation using GORM
// (Can be substituted for the interface)
type GormProjectRepository struct{}

func NewGormProjectRepository() ProjectRepository {
	return &GormProjectRepository{}
}

func (r *GormProjectRepository) SaveProject(project *project_model.Project) error {
	// Import config here to avoid circular dependency
	importConfig()
	return configInstance.DB.Create(project).Error
}

// --- Dependency injection for config ---
var configInstance *gormConfig

type gormConfig struct {
	DB *gorm.DB
}

func importConfig() {
	if configInstance == nil {
		// Use reflection or a setter in main.go to inject the actual config.DB
		panic("config.DB not injected into repository")
	}
}

func InjectConfig(db any) {
	if gormDB, ok := db.(*gorm.DB); ok {
		configInstance = &gormConfig{DB: gormDB}
	} else {
		panic("Injected DB is not of type *gorm.DB")
	}
}
