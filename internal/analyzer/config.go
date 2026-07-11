package analyzer

import (
	"regexp"
	"strings"

	"dmuler/internal/models"
)

type ConfigChecker struct{}

func (c *ConfigChecker) Name() string { return "config" }

func (c *ConfigChecker) Check(project models.Project) []models.Finding {
	var findings []models.Finding

	for _, file := range project.Files {
		lines := strings.Split(file.Content, "\n")

		// Check HTTP Listener for timeout config
		httpListenerPattern := regexp.MustCompile(`<http:listener-config`)
		timeoutPattern := regexp.MustCompile(`<property key="socketTimeout".*value="\d+"`)
		for i, line := range lines {
			if httpListenerPattern.MatchString(line) {
				// Check next 20 lines for timeout
				hasTimeout := false
				for j := i; j < i+20 && j < len(lines); j++ {
					if timeoutPattern.MatchString(lines[j]) {
						hasTimeout = true
						break
					}
				}
				if !hasTimeout {
					findings = append(findings, models.Finding{
						Severity: models.SeverityWarning,
						Category: models.CategoryPerformance,
						Message:  "HTTP Listener config missing timeout configuration",
						File:     file.Path,
						Line:     i + 1,
					})
				}
			}
		}
	}
	return findings
}