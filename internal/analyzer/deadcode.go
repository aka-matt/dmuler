package analyzer

import (
	"regexp"
	"strings"

	"dmuler/internal/models"
)

type DeadCodeChecker struct{}

func (c *DeadCodeChecker) Name() string { return "deadcode" }

func (c *DeadCodeChecker) Check(project models.Project) []models.Finding {
	var findings []models.Finding

	// Collect all flow references
	refPattern := regexp.MustCompile(`<flow-ref name="([^"]+)"`)
	referencedFlows := make(map[string]bool)

	for _, file := range project.Files {
		matches := refPattern.FindAllStringSubmatch(file.Content, -1)
		for _, m := range matches {
			referencedFlows[m[1]] = true
		}
	}

	// Check for unreferenced flows
	for _, file := range project.Files {
		lines := strings.Split(file.Content, "\n")
		flowPattern := regexp.MustCompile(`<flow name="([^"]+)"`)
		subflowPattern := regexp.MustCompile(`<sub-flow name="([^"]+)"`)

		for i, line := range lines {
			if matches := flowPattern.FindStringSubmatch(line); matches != nil {
				flowName := matches[1]
				if !referencedFlows[flowName] {
					findings = append(findings, models.Finding{
						Severity: models.SeverityWarning,
						Category: models.CategoryMaintainability,
						Message:  "Flow '" + flowName + "' is never referenced (possible dead code)",
						File:     file.Path,
						Line:     i + 1,
					})
				}
			}
			if matches := subflowPattern.FindStringSubmatch(line); matches != nil {
				flowName := matches[1]
				if !referencedFlows[flowName] {
					findings = append(findings, models.Finding{
						Severity: models.SeverityWarning,
						Category: models.CategoryMaintainability,
						Message:  "Sub-flow '" + flowName + "' is never referenced (possible dead code)",
						File:     file.Path,
						Line:     i + 1,
					})
				}
			}
		}
	}
	return findings
}