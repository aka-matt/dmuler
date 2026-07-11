package analyzer

import (
	"regexp"
	"strings"

	"dmuler/internal/models"
)

type SensitiveInfoChecker struct{}

func (c *SensitiveInfoChecker) Name() string { return "sensitive" }

func (c *SensitiveInfoChecker) Check(project models.Project) []models.Finding {
	var findings []models.Finding

	sensitivePatterns := []string{
		`\bpassword\b`,
		`\bsecret\b`,
		`\bapi[_-]?key\b`,
		`\btoken\b`,
		`\bcredential\b`,
		`\bprivate[_-]?key\b`,
	}

	loggerPattern := regexp.MustCompile(`<logger[^>]*message="([^"]+)"`)

	for _, file := range project.Files {
		lines := strings.Split(file.Content, "\n")

		for i, line := range lines {
			if matches := loggerPattern.FindStringSubmatch(line); matches != nil {
				msg := strings.ToLower(matches[1])
				for _, pattern := range sensitivePatterns {
					if matched, _ := regexp.MatchString(pattern, msg); matched {
						findings = append(findings, models.Finding{
							Severity: models.SeverityError,
							Category: models.CategorySecurity,
							Message:  "Logger message may contain sensitive info: '" + matches[1] + "'",
							File:     file.Path,
							Line:     i + 1,
						})
						break
					}
				}
			}
		}
	}
	return findings
}