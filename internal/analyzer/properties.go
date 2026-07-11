package analyzer

import (
	"regexp"
	"strings"

	"dmuler/internal/models"
)

type PropertiesChecker struct{}

func (c *PropertiesChecker) Name() string { return "properties" }

func (c *PropertiesChecker) Check(project models.Project) []models.Finding {
	var findings []models.Finding

	// Collect all defined properties from .properties files and XML
	propPattern := regexp.MustCompile(`\$\{([^}]+)\}`)
	allProps := make(map[string]bool)

	for _, file := range project.Files {
		if strings.HasSuffix(file.Path, ".properties") {
			for _, line := range strings.Split(file.Content, "\n") {
				if idx := strings.Index(line, "="); idx > 0 {
					key := strings.TrimSpace(line[:idx])
					allProps[key] = true
				}
			}
		}
	}

	// Check for property references in XML files
	for _, file := range project.Files {
		if strings.HasSuffix(file.Path, ".xml") {
			lines := strings.Split(file.Content, "\n")
			for i, line := range lines {
				matches := propPattern.FindAllStringSubmatch(line, -1)
				for _, m := range matches {
					propName := m[1]
					if !allProps[propName] {
						findings = append(findings, models.Finding{
							Severity: models.SeverityError,
							Category: models.CategoryMaintainability,
							Message:  "Property reference '${" + propName + "}' is not defined",
							File:     file.Path,
							Line:     i + 1,
						})
					}
				}
			}
		}
	}
	return findings
}