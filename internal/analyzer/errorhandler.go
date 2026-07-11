package analyzer

import (
	"regexp"
	"strings"

	"dmuler/internal/models"
)

type ErrorHandlerChecker struct{}

func (c *ErrorHandlerChecker) Name() string { return "errorhandler" }

func (c *ErrorHandlerChecker) Check(project models.Project) []models.Finding {
	var findings []models.Finding

	for _, file := range project.Files {
		lines := strings.Split(file.Content, "\n")

		flowStart := -1
		flowName := ""
		flowEnd := -1

		flowPattern := regexp.MustCompile(`<flow name="([^"]+)"`)
		errorHandlerPattern := regexp.MustCompile(`<error-handler`)

		for i, line := range lines {
			if matches := flowPattern.FindStringSubmatch(line); matches != nil {
				// If we were tracking a flow, check if it had error handler
				if flowStart >= 0 && flowEnd < 0 {
					// Flow ended before we found another flow
				}
				flowStart = i
				flowName = matches[1]
				flowEnd = -1
			}

			if flowStart >= 0 && flowEnd < 0 {
				if errorHandlerPattern.MatchString(line) {
					flowEnd = i
				}
				// Check if this is a new flow (meaning previous flow had no error handler)
				if i > flowStart && flowPattern.MatchString(line) && !errorHandlerPattern.MatchString(line) {
					newFlowMatches := flowPattern.FindStringSubmatch(line)
					findings = append(findings, models.Finding{
						Severity: models.SeverityError,
						Category: models.CategoryArchitecture,
						Message:  "Flow '" + flowName + "' is missing error handler",
						File:     file.Path,
						Line:     flowStart + 1,
					})
					flowStart = i
					flowEnd = -1 // Reset flowEnd when transitioning to a new flow
					if newFlowMatches != nil {
						flowName = newFlowMatches[1]
					}
				}
			}
		}

		// Check last flow in file
		if flowStart >= 0 && flowEnd < 0 {
			findings = append(findings, models.Finding{
				Severity: models.SeverityError,
				Category: models.CategoryArchitecture,
				Message:  "Flow '" + flowName + "' is missing error handler",
				File:     file.Path,
				Line:     flowStart + 1,
			})
		}
	}
	return findings
}