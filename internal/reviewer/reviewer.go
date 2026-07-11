package reviewer

import (
	"dmuler/internal/analyzer"
	"dmuler/internal/models"
	"dmuler/internal/parser"
)

func ReviewProject(projectPath string) ([]models.Finding, error) {
	files, err := parser.ScanDirectory(projectPath)
	if err != nil {
		return nil, err
	}

	project := models.Project{
		RootPath: projectPath,
		Files:    files,
	}

	checkers := []analyzer.Checker{
		&analyzer.NamingChecker{},
		&analyzer.ConfigChecker{},
		&analyzer.DeadCodeChecker{},
		&analyzer.ErrorHandlerChecker{},
		&analyzer.SensitiveInfoChecker{},
		&analyzer.PropertiesChecker{},
		&analyzer.DataWeaveComplexityChecker{},
	}

	var allFindings []models.Finding
	for _, checker := range checkers {
		findings := checker.Check(project)
		allFindings = append(allFindings, findings...)
	}

	return allFindings, nil
}
