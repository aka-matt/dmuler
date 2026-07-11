package analyzer

import (
    "regexp"

    "dmuler/internal/models"
)

type NamingChecker struct{}

func (c *NamingChecker) Name() string { return "naming" }

func (c *NamingChecker) Check(project models.Project) []models.Finding {
    var findings []models.Finding

    // Flow naming pattern: should be snake_case or camelCase
    flowPattern := regexp.MustCompile(`^[a-z][a-z0-9_]*$|^[a-z][a-zA-Z0-9]*$`)

    for _, file := range project.Files {
        for _, flow := range file.Flows {
            if flow.Name == "" {
                continue
            }
            if !flowPattern.MatchString(flow.Name) {
                findings = append(findings, models.Finding{
                    Severity: models.SeverityWarning,
                    Category: models.CategoryMaintainability,
                    Message:  "Flow name '" + flow.Name + "' does not follow naming conventions (use snake_case or camelCase)",
                    File:     file.Path,
                    Line:     flow.StartLine,
                })
            }
        }
    }
    return findings
}