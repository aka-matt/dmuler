package analyzer

import (
	"regexp"
	"strconv"
	"strings"

	"dmuler/internal/models"
)

type DataWeaveComplexityChecker struct{}

func (c *DataWeaveComplexityChecker) Name() string { return "dataweave" }

func (c *DataWeaveComplexityChecker) Check(project models.Project) []models.Finding {
	var findings []models.Finding

	dwPattern := regexp.MustCompile(`<ee:transform[^>]*>|</ee:transform>`)
	dwStart := -1
	dwLines := 0

	for _, file := range project.Files {
		lines := strings.Split(file.Content, "\n")

		for i, line := range lines {
			if dwPattern.MatchString(line) {
				if strings.Contains(line, "<ee:transform") {
					dwStart = i
					dwLines = 1
				} else {
					// closing tag
					if dwStart >= 0 && dwLines > 50 {
						findings = append(findings, models.Finding{
							Severity: models.SeverityWarning,
							Category: models.CategoryMaintainability,
							Message:  "DataWeave transform is " + strconv.Itoa(dwLines) + " lines (consider breaking it down)",
							File:     file.Path,
							Line:     dwStart + 1,
						})
					}
					dwStart = -1
					dwLines = 0
				}
			} else if dwStart >= 0 {
				dwLines++
			}
		}
	}
	return findings
}