package analyzer

import "dmuler/internal/models"

type Checker interface {
    Check(project models.Project) []models.Finding
    Name() string
}